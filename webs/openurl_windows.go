//go:build windows

package webs

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32.NewProc("ShellExecuteW")
)

// openURL asks the Windows shell to open url with its registered handler
// (normally the default browser), following Syncthing's Windows approach.
//
// ShellExecuteW is used instead of "cmd /c start" or "rundll32" because it
// goes through the same shell association that a double click would use.
// It returns immediately: the browser is not waited for.
func openURL(url string) error {
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	target, err := syscall.UTF16PtrFromString(url)
	if err != nil {
		return err
	}

	ret, _, callErr := procShellExecuteW.Call(
		0, // hwnd: no owner window
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(target)),
		0, // parameters
		0, // working directory
		syscall.SW_SHOWNORMAL,
	)
	// ShellExecuteW reports success only with a value greater than 32.
	if ret <= 32 {
		return fmt.Errorf("ShellExecuteW failed (code %d): %v", ret, callErr)
	}
	return nil
}
