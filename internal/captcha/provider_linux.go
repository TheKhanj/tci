package captcha

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/thekhanj/tci/internal/captcha/wm"
)

var DefaultCaptchaProvider = YADCaptchaProvider

func YADCaptchaProvider(ctx context.Context, captcha []byte) (string, error) {
	f, err := os.CreateTemp("", "captcha-*.png")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())

	if _, err := f.Write(captcha); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}

	title := fmt.Sprintf("Captcha %s", filepath.Base(f.Name()))

	floating, err := wm.Detect().FloatOnOpen(title)
	if err != nil {
		floating = nil
	}

	cmd := exec.CommandContext(
		ctx,
		"yad",
		"--title="+title,
		"--image="+f.Name(),
		"--entry",
		"--entry-label=Enter CAPTCHA:",
		"--button=Cancel:1",
		"--button=Submit:0",
		"--width=400",
	)

	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", err
	}

	if floating != nil {
		select {
		case <-floating:
		default:
		}
	}

	return strings.TrimSpace(string(out)), nil
}
