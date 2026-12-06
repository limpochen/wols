//go:build !windows

package webs

import (
	"os/exec"
	"runtime"
	"syscall"
)

// openURL hands url to the platform's URL opener (open on macOS,
// xdg-open elsewhere) and does not wait for the browser to exit.
func openURL(url string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", url)
	} else {
		cmd = exec.Command("xdg-open", url)
	}
	// Put the launcher in its own process group so that Ctrl+C on wols,
	// or the controlling terminal going away, does not kill the browser.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd.Start()
}
