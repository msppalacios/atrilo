package machine

import (
	"os"
	"strconv"
	"strings"
	"syscall"
)

func memory() int64 {
	var info syscall.Sysinfo_t
	if syscall.Sysinfo(&info) != nil {
		return 0
	}
	all := int64(uint64(info.Totalram) * uint64(info.Unit))
	// A container may be given less than the computer has.
	for _, file := range []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"} {
		b, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		if n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil && n > 0 && n < all {
			return n
		}
	}
	return all
}
