package captcha

import (
	"context"
	"fmt"
	"runtime"
)

type CaptchaProvider func(ctx context.Context, captcha []byte) (string, error)

func DefaultCaptchaProvider() CaptchaProvider {
	switch runtime.GOOS {
	case "linux":
		return YADCaptchaProvider
	case "windows":
		return WindowsCaptchaProvider
	case "darwin":
		return MacOSCaptchaProvider
	default:
		return func(context.Context, []byte) (string, error) {
			return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
		}
	}
}
