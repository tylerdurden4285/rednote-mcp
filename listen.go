package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
)

// systemdListener returns the socket systemd handed to this process, or nil
// when the server was started by hand. With socket activation systemd holds
// the port and starts the server on the first request.
func systemdListener() (net.Listener, error) {
	if os.Getenv("LISTEN_PID") != strconv.Itoa(os.Getpid()) || os.Getenv("LISTEN_FDS") != "1" {
		return nil, nil
	}
	const firstPassedFD = 3
	l, err := net.FileListener(os.NewFile(firstPassedFD, "systemd-socket"))
	if err != nil {
		return nil, fmt.Errorf("use the socket from systemd: %w", err)
	}
	return l, nil
}
