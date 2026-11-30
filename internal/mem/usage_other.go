//go:build !darwin

package mem

// platformUsage keeps gopsutil's numbers on every platform but darwin.
func platformUsage(uint64) (used, avail, cached uint64, ok bool) { return 0, 0, 0, false }
