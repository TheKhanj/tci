package wm

import "os"

func Default() Wm {
	if os.Getenv("XDG_SESSION_TYPE") == "x11" &&
		os.Getenv("XDG_CURRENT_DESKTOP") == "i3" {
		return I3Wm{}
	}

	return DummyWm{}
}
