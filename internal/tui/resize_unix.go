//go:build aix || darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package tui

import (
	"os"
	"os/signal"
	"syscall"
)

func signalNotifyResize(signals chan<- os.Signal) {
	signal.Notify(signals, syscall.SIGWINCH)
}
