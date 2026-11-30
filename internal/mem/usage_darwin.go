//go:build darwin

package mem

import (
	"os/exec"
	"strconv"
	"strings"
)

// platformUsage replaces gopsutil's darwin figures. gopsutil computes
// Available = free + inactive, so the file cache (speculative and active
// file-backed pages) counts as used: a host that has read one large model
// file reports ~96% used while macOS itself reports ~97% free. On a
// unified-memory host that also fires vram_over_95pct, since the Apple GPU
// back-fills vram_used_mb from memory.used_mb.
func platformUsage(total uint64) (used, avail, cached uint64, ok bool) {
	out, err := exec.Command("/usr/bin/vm_stat").Output()
	if err != nil {
		return 0, 0, 0, false
	}
	return parseDarwinUsage(string(out), total)
}

// parseDarwinUsage reads `vm_stat` output and returns Activity Monitor's
// "Memory Used" = app memory (anonymous - purgeable) + wired + compressed.
// avail = total - used; cached = file-backed + purgeable (reclaimable).
// ok=false when a required counter is missing, so the caller keeps
// gopsutil's numbers rather than fabricating new ones.
func parseDarwinUsage(out string, total uint64) (used, avail, cached uint64, ok bool) {
	pageSize := uint64(0)
	pages := map[string]uint64{}
	for _, line := range strings.Split(out, "\n") {
		if i := strings.Index(line, "page size of "); i >= 0 {
			f := strings.Fields(line[i+len("page size of "):])
			if len(f) > 0 {
				pageSize, _ = strconv.ParseUint(f[0], 10, 64)
			}
			continue
		}
		key, val, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		n, err := strconv.ParseUint(strings.Trim(val, " ."), 10, 64)
		if err != nil {
			continue
		}
		pages[strings.TrimSpace(key)] = n
	}
	anon, okA := pages["Anonymous pages"]
	wired, okW := pages["Pages wired down"]
	compressed, okC := pages["Pages occupied by compressor"]
	if pageSize == 0 || total == 0 || !okA || !okW || !okC {
		return 0, 0, 0, false
	}
	purgeable := min(pages["Pages purgeable"], anon)
	used = min((anon-purgeable+wired+compressed)*pageSize, total)
	cached = (pages["File-backed pages"] + purgeable) * pageSize
	return used, total - used, cached, true
}
