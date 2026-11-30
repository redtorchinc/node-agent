//go:build darwin

package mem

import "testing"

// A 128 GiB Apple Silicon host that has read a ~150 GB file: ~111 GiB of
// speculative file cache. gopsutil (free + inactive) puts it at ~96% used;
// Activity Monitor says ~7%.
const vmStatFileCacheHeavy = `Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                                    70955.
Pages active:                                 503306.
Pages inactive:                               280312.
Pages speculative:                           7286274.
Pages throttled:                                   0.
Pages wired down:                             179227.
Pages purgeable:                               14755.
"Translation faults":                   252105263646.
Pages copy-on-write:                     76054330402.
File-backed pages:                           7680767.
Anonymous pages:                              389125.
Pages stored in compressor:                   174156.
Pages occupied by compressor:                  14926.
Decompressions:                            619657715.
Pageins:                                   675406323.
Pageouts:                                       3188.
Swapins:                                     1880176.
`

const total128GiB = 137438953472

func TestParseDarwinUsageCountsFileCacheAsAvailable(t *testing.T) {
	used, avail, cached, ok := parseDarwinUsage(vmStatFileCacheHeavy, total128GiB)
	if !ok {
		t.Fatal("ok=false on a complete vm_stat")
	}
	// (anonymous - purgeable) + wired + compressor = 389125-14755+179227+14926 pages
	if want := uint64(568523) * 16384; used != want {
		t.Errorf("used = %d, want %d", used, want)
	}
	if avail != total128GiB-used {
		t.Errorf("avail = %d, want total-used = %d", avail, total128GiB-used)
	}
	if want := uint64(7680767+14755) * 16384; cached != want {
		t.Errorf("cached = %d, want %d", cached, want)
	}
	if pct := float64(used) / total128GiB * 100; pct > 10 {
		t.Errorf("used_pct = %.1f, want under 10 (file cache must not count as used)", pct)
	}
}

func TestParseDarwinUsageMissingCountersFallsBack(t *testing.T) {
	out := "Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages free: 10.\nPages wired down: 5.\n"
	if _, _, _, ok := parseDarwinUsage(out, total128GiB); ok {
		t.Error("ok=true without Anonymous/compressor counters; want fallback to gopsutil")
	}
	if _, _, _, ok := parseDarwinUsage(vmStatFileCacheHeavy, 0); ok {
		t.Error("ok=true with total=0")
	}
}

func TestParseDarwinUsageClampsToTotal(t *testing.T) {
	out := "(page size of 4096 bytes)\nAnonymous pages: 100.\nPages wired down: 100.\nPages occupied by compressor: 100.\n"
	used, avail, _, ok := parseDarwinUsage(out, 4096*10)
	if !ok || used != 4096*10 || avail != 0 {
		t.Errorf("got used=%d avail=%d ok=%v, want used=total, avail=0", used, avail, ok)
	}
}

func TestPlatformUsageLiveHost(t *testing.T) {
	used, avail, _, ok := platformUsage(total128GiB)
	if !ok {
		t.Skip("vm_stat unavailable")
	}
	if used == 0 || used+avail != total128GiB {
		t.Errorf("live vm_stat: used=%d avail=%d", used, avail)
	}
}
