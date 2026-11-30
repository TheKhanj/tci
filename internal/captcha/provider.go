package captcha

import (
	"context"
	"fmt"
	"runtime"
)

type Provider func(ctx context.Context, captcha []byte) (string, error)

func DefaultCaptchaProvider() Provider {
	switch runtime.GOOS {
	case "linux":
		return YADCaptchaProvider
	case "windows":
		return WindowsProvider
	case "darwin":
		return DarwinProvider
	default:
		return func(context.Context, []byte) (string, error) {
			return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
		}
	}
}
