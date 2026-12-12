package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestNewHandler(t *testing.T) {
	var httpResp atomic.Pointer[[]byte]
	record := []byte(`{"time":"2026-12-06T20:42:52.834214444Z","online":true,"data":{"pd.wattsInSum":1}}`)
	successByteData, err := BuildRecord(json.RawMessage(record))
	if err != nil {
		t.Fatalf("BuildRecord: %v", err)
	}
	tests := []struct {
		name            string
		data            []byte
		method          string
		target          string
		wantCode        int
		wantContentType string // checked only for 200
	}{
		{
			name:            "raw",
			data:            successByteData,
			method:          "GET",
			target:          "/raw",
			wantCode:        http.StatusOK,
			wantContentType: "application/json",
		},
		{
			name:     "wrong-method",
			data:     successByteData,
			method:   "POST",
			target:   "/raw",
			wantCode: http.StatusMethodNotAllowed,
		},
		{
			name:     "unknown-path",
			data:     successByteData,
			method:   "GET",
			target:   "/other",
			wantCode: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			httpResp.Store(&tc.data)
			var buf bytes.Buffer
			h := NewHandler(&httpResp, &buf)

			req := httptest.NewRequest(tc.method, tc.target, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("code: got %d, want %d", rec.Code, tc.wantCode)
			}
			if rec.Code == http.StatusOK {
				if rec.Header().Get("Content-Type") != tc.wantContentType {
					t.Fatalf("Content-Type: got %s, want %s", rec.Header().Get("Content-Type"), tc.wantContentType)
				}
				if rec.Body.String() != string(tc.data) {
					t.Fatalf("body: got %s, want %s", rec.Body.String(), string(tc.data))
				}
			}
			if buf.Len() != 0 {
				t.Fatalf("errWriter = %q, want empty", buf.String())
			}
		})
	}
}

func TestNewHandlerServesLatest(t *testing.T) {
	var httpResp atomic.Pointer[[]byte]

	successByteData1 := []byte(`{"ok":true,"record":{"time":"2026-12-06T20:44:44.834214444Z","online":true,"data":{"pd.wattsInSum":0}}}`)
	successByteData2 := []byte(`{"ok":true,"record":{"time":"2026-12-06T20:55:55.834214444Z","online":false,"data":{"pd.wattsInSum":0}}}`)

	httpResp.Store(&successByteData1)
	var buf bytes.Buffer
	h := NewHandler(&httpResp, &buf)

	req := httptest.NewRequest("GET", "/raw", nil)
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, req)
	res1 := rec1.Body.String()

	httpResp.Store(&successByteData2)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req)
	res2 := rec2.Body.String()

	if res1 != string(successByteData1) {
		t.Fatalf("body: data1: got %s, want %s", res1, string(successByteData1))
	}
	if res2 != string(successByteData2) {
		t.Fatalf("body: data2: got %s, want %s", res2, string(successByteData2))
	}
	if buf.Len() != 0 {
		t.Fatalf("errWriter = %q, want empty", buf.String())
	}
}
