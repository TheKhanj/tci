package wm

import "os"

func Detect() Wm {
	if os.Getenv("XDG_SESSION_TYPE") == "x11" &&
		os.Getenv("XDG_CURRENT_DESKTOP") == "i3" {
		return I3{}
	}

	return NoopWm{}
}
