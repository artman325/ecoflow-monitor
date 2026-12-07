-- Parses the monitor's GET /raw response for EcoFlowHttp.ini.
-- Called by MeasureRaw: Parse() after a download, Unreachable() on a connection error.
-- Update() runs every second and greys the widget out when the data goes stale.
-- Keep this file ASCII-only: the arrows and other symbols live in the .ini.

local raw
local staleAfter
local reachable = false
local ok = false
local lastRecordTime = nil
local lastChange = nil
local stale = nil
local lastBalance = nil
local expanded = false
local hasRecord = false

local function set(name, value)
    SKIN:Bang('!SetVariable', name, tostring(value))
end

-- Returns the number for a data key such as "pd.wattsInSum", or nil.
local function num(s, key)
    local pattern = '"' .. (key:gsub('%.', '%%.')) .. '":(%-?[%d%.]+)'
    return tonumber(s:match(pattern))
end

-- Returns the numbers of a data array such as "bmsMaster.cellVol".
local function list(s, key)
    local body = s:match('"' .. (key:gsub('%.', '%%.')) .. '":%[(.-)%]')
    local out = {}
    if body then
        for v in body:gmatch('%-?[%d%.]+') do
            out[#out + 1] = tonumber(v)
        end
    end
    return out
end

local function fmt(...)
    return string.format(...)
end

local function showDetails()
    if expanded and hasRecord then
        SKIN:Bang('!ShowMeterGroup', 'Details')
        set('Toggle', '-')
    else
        SKIN:Bang('!HideMeterGroup', 'Details')
        set('Toggle', '+')
    end
end

local function parseDetails(s)
    local vol = num(s, 'bmsMaster.vol') or 0
    local amp = num(s, 'bmsMaster.amp') or 0
    set('DPack', fmt('%.2f V  %.2f A   SOH %d%%   %d cycles',
        vol / 1000, amp / 1000, num(s, 'bmsMaster.soh') or 0, num(s, 'bmsMaster.cycles') or 0))
    set('DCap', fmt('%d / %d mAh, design %d',
        num(s, 'bmsMaster.remainCap') or 0, num(s, 'bmsMaster.fullCap') or 0,
        num(s, 'bmsMaster.designCap') or 0))

    local cells = list(s, 'bmsMaster.cellVol')
    local minI, maxI = 1, 1
    for i, v in ipairs(cells) do
        if v < cells[minI] then minI = i end
        if v > cells[maxI] then maxI = i end
    end
    if #cells > 0 then
        set('DCellRange', fmt('%.3f-%.3f V   diff %d mV   low #%d   high #%d',
            cells[minI] / 1000, cells[maxI] / 1000,
            num(s, 'bmsMaster.maxVolDiff') or (cells[maxI] - cells[minI]), minI, maxI))
    else
        set('DCellRange', 'cells: no data')
    end
    -- Two rows of seven; the lowest cell is marked with "*".
    local rows = { ' 1-7  ', ' 8-14 ' }
    for i, v in ipairs(cells) do
        local r = i <= 7 and 1 or 2
        rows[r] = rows[r] .. fmt('%4d%s ', v, i == minI and '*' or ' ')
    end
    set('DCells1', rows[1])
    set('DCells2', rows[2])

    set('DTemp', fmt('battery %d-%d   inverter %d   dc in %d   mppt %d',
        num(s, 'bmsMaster.minCellTemp') or 0, num(s, 'bmsMaster.maxCellTemp') or 0,
        num(s, 'inv.outTemp') or 0, num(s, 'inv.dcInTemp') or 0, num(s, 'mppt.mpptTemp') or 0))

    local usb = 0
    for _, k in ipairs({ 'pd.usb1Watts', 'pd.usb2Watts', 'pd.qcUsb1Watts', 'pd.qcUsb2Watts',
                         'pd.typec1Watts', 'pd.typec2Watts' }) do
        usb = usb + (num(s, k) or 0)
    end
    set('DIn', fmt('grid %d V %d W   solar %d W',
        math.floor((num(s, 'inv.acInVol') or 0) / 1000 + 0.5), num(s, 'inv.inputWatts') or 0,
        num(s, 'mppt.inWatts') or 0))
    set('DOut', fmt('ac %d W   usb %d W   car %d W',
        num(s, 'inv.outputWatts') or 0, usb, num(s, 'pd.carWatts') or 0))
    set('DLimits', fmt('charge to %d%%   discharge to %d%%   ac charging %d W',
        num(s, 'ems.maxChargeSoc') or 0, num(s, 'ems.minDsgSoc') or 0,
        num(s, 'inv.cfgSlowChgWatts') or 0))
end

local function refreshStale(force)
    local now = os.time()
    local old = lastChange ~= nil and now - lastChange > staleAfter
    local newStale = (not reachable) or (not ok) or old
    if newStale == stale and not force then
        return
    end
    stale = newStale
    if stale then
        set('TextColor', '120,120,120,255')
        set('ArrowColor', '120,120,120,255')
    else
        set('TextColor', '230,230,230,255')
        local dir = tonumber(SKIN:GetVariable('Dir')) or 0
        if dir == 1 then
            set('ArrowColor', '90,200,110,255')
        elseif dir == 2 then
            set('ArrowColor', '240,160,60,255')
        else
            set('ArrowColor', '230,230,230,255')
        end
    end
    SKIN:Bang('!UpdateMeter', '*')
    SKIN:Bang('!Redraw')
end

local function showError(category, text)
    -- "loading" is already shown by the spinner.
    if category and category ~= 'loading' then
        set('ErrCat', category)
        set('ErrText', text or '')
        SKIN:Bang('!ShowMeter', 'MeterError')
    else
        SKIN:Bang('!HideMeter', 'MeterError')
    end
end

function Initialize()
    raw = SKIN:GetMeasure('MeasureRaw')
    staleAfter = tonumber(SKIN:GetVariable('StaleAfter')) or 420
end

function Parse()
    local s = raw:GetStringValue()
    reachable = true

    local okText = s:match('^%s*{"ok":(%a+)')
    if not okText then
        ok = false
        showError('response', 'unexpected response from the monitor')
        refreshStale(true)
        return
    end
    ok = okText == 'true'

    -- "error" is the last object in the response, so its text runs to the closing "}}".
    local category = s:match('"error":{"category":"(.-)"')
    local text = s:match('"error":{"category":".-","text":"(.*)"}}%s*$')
    if text then
        text = text:gsub('\\(.)', '%1')
    end
    showError(category, text)

    local recordTime = s:match('"record":{"time":"(.-)"')
    if recordTime then
        if recordTime ~= lastRecordTime then
            lastRecordTime = recordTime
            lastChange = os.time()
        end

        local inW = num(s, 'pd.wattsInSum') or 0
        local outW = num(s, 'pd.wattsOutSum') or 0
        local remain = num(s, 'pd.remainTime') or 0
        local chargeState = num(s, 'pd.sysChgDsgState') or 0

        set('Percent', num(s, 'ems.lcdShowSoc') or 0)
        set('BmsPercent', math.floor(num(s, 'bmsMaster.actSoc') or 0))
        set('InW', inW)
        set('OutW', outW)
        set('RemainH', math.floor(remain / 60))
        set('RemainM', remain % 60)
        set('Temp', num(s, 'bmsMaster.temp') or 0)
        -- "2026-12-07T01:04:22.123+02:00": HH:MM:SS in the monitor's time zone.
        set('Upd', recordTime:sub(12, 19))

        -- 1 = charging, 2 = discharging, 0 = idle or passthrough
        local dir = 0
        if chargeState == 2 then
            dir = 1
        elseif outW > inW then
            dir = 2
        end
        set('Dir', dir)

        -- balanceState flickers between polls, so it counts as on for a minute after the last non-zero value.
        local balance = num(s, 'bmsMaster.balanceState') or 0
        if balance ~= 0 then
            lastBalance = os.time()
        end
        local balOn = lastBalance ~= nil and os.time() - lastBalance < 60
        set('BalOn', balOn and 1 or 0)
        -- Same rule as the indicator; the raw state is shown for reference.
        set('DBalance', fmt('balancing %s (state %d)', balOn and 'on' or 'off', balance))

        parseDetails(s)
        hasRecord = true

        SKIN:Bang('!HideMeterGroup', 'Loading')
        SKIN:Bang('!ShowMeterGroup', 'Data')
    else
        SKIN:Bang('!ShowMeterGroup', 'Loading')
        SKIN:Bang('!HideMeterGroup', 'Data')
        hasRecord = false
    end
    showDetails()

    refreshStale(true)
end

function ToggleDetails()
    expanded = not expanded
    showDetails()
    SKIN:Bang('!UpdateMeter', '*')
    SKIN:Bang('!Redraw')
end

function Unreachable()
    reachable = false
    showError('monitor', 'no connection to ' .. SKIN:GetVariable('Url'))
    refreshStale(true)
end

function Update()
    refreshStale(false)
    return 0
end