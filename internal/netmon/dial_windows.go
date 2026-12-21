//go:build windows

package netmon

import (
	"errors"
	"syscall"
)

const (
	wsaENetUnreach  syscall.Errno = 10051
	wsaEConnRefused syscall.Errno = 10061
	wsaEHostUnreach syscall.Errno = 10065
)

func isConnRefused(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, wsaEConnRefused)
}

func isNetUnreachable(err error) bool {
	return errors.Is(err, syscall.ENETUNREACH) || errors.Is(err, syscall.EHOSTUNREACH) ||
		errors.Is(err, wsaENetUnreach) || errors.Is(err, wsaEHostUnreach)
}
