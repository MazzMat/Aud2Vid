package media

import (
	"os/exec"
	"syscall"
)

// hideWindow evita che compaia una finestra nera del terminale.
func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
