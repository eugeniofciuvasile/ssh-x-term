//go:build !windows

package ssh

import (
	"strconv"
	"syscall"
)

func getOwnerGroup(sys any) (string, string) {
	if stat, ok := sys.(*syscall.Stat_t); ok {
		return strconv.Itoa(int(stat.Uid)), strconv.Itoa(int(stat.Gid))
	}
	return "-", "-"
}
