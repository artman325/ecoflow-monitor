//go:build !windows

package output

// Outside Windows there is no registry; these are no-ops.

func (snap *Snapshot) WriteRegistry() error {
	return nil
}
func ResetRegistry() error {
	return nil
}
