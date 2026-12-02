//go:build windows

package tui

import "os"

// Windows terminals do not expose SIGWINCH. The exec still starts with the
// current size; remote resizing is unavailable on this platform.
func signalNotifyResize(chan<- os.Signal) {}
