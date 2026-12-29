//go:build !windows

package ssh

import "syscall"

var transientSocketErrors = [...]error{
	syscall.ECONNRESET, syscall.ECONNABORTED, syscall.ECONNREFUSED, syscall.ETIMEDOUT,
	syscall.ENETDOWN, syscall.ENETRESET, syscall.ENETUNREACH, syscall.EHOSTUNREACH,
	syscall.EPIPE,
}
