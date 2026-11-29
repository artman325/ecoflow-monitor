package output

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows/registry"
)

// registryPath is the key under HKEY_CURRENT_USER that Rainmeter skins read.
const registryPath = `SOFTWARE\ecoflow-monitor`

// WriteRegistry writes the snapshot to the registry. Groups without new data
// are skipped, so the registry keeps the last known values.
func (snap *Snapshot) WriteRegistry() error {
	return writeRegistryValues(snapshotValues(snap))
}

// ResetRegistry writes zeros and empty error fields to the registry.
func ResetRegistry() error {
	return writeRegistryValues(resetValues())
}

func writeRegistryValues(values map[string]string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, registryPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	var errs error

	for name, data := range values {
		if err := key.SetStringValue(name, data); err != nil {
			errs = errors.Join(errs, fmt.Errorf("%s: %w", name, err))
		}
	}

	return errs
}
