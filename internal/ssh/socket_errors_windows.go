package ssh

import "golang.org/x/sys/windows"

// Winsock returns WSA errors. The Unix compatibility constants in syscall
// have different values on Windows.
var transientSocketErrors = [...]error{
	windows.WSAECONNRESET, windows.WSAECONNABORTED, windows.WSAECONNREFUSED,
	windows.WSAETIMEDOUT, windows.WSAENETDOWN, windows.WSAENETRESET,
	windows.WSAENETUNREACH, windows.WSAEHOSTUNREACH,
	windows.ERROR_NETNAME_DELETED, windows.ERROR_CONNECTION_REFUSED,
	windows.ERROR_NETWORK_UNREACHABLE, windows.ERROR_HOST_UNREACHABLE,
	windows.ERROR_CONNECTION_ABORTED, windows.ERROR_SEM_TIMEOUT,
}
