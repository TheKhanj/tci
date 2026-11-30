package captcha

import (
	"context"
)

type CaptchaProvider func(ctx context.Context, captcha []byte) (string, error)

func DefaultCaptchaProvider() CaptchaProvider {
	return YADCaptchaProvider
}
