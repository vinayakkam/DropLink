//go:build windows

package discovery

import "syscall"

// reuseAddr lets several DropLink processes on one machine (tests, two
// sidecars side by side) share the beacon port, as ListenMulticastUDP did.
func reuseAddr(_, _ string, c syscall.RawConn) error {
	var serr error
	if err := c.Control(func(fd uintptr) {
		serr = syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
	}); err != nil {
		return err
	}
	return serr
}
