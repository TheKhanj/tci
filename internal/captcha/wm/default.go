package wm

import (
	"os/exec"
)

func Detect() Wm {
	if err := exec.Command("pgrep", "-x", "i3").Run(); err == nil {
		return I3{}
	}

	return NoopWm{}
}
