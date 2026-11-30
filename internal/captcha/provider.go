package captcha

import (
	"context"
)

type Provider func(ctx context.Context, captcha []byte) (string, error)
