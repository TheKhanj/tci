package captcha

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var DefaultCaptchaProvider = DarwinProvider

func DarwinProvider(ctx context.Context, captcha []byte) (string, error) {
	image, err := os.CreateTemp("", "captcha-*.png")
	if err != nil {
		return "", err
	}
	defer os.Remove(image.Name())

	if _, err := image.Write(captcha); err != nil {
		image.Close()
		return "", err
	}
	if err := image.Close(); err != nil {
		return "", err
	}

	escape := func(s string) string {
		s = strings.ReplaceAll(s, `\`, `\\`)
		return strings.ReplaceAll(s, `"`, `\"`)
	}

	script := fmt.Sprintf(`
set result to display dialog "Enter CAPTCHA:" ¬
	with title "CAPTCHA" ¬
	default answer "" ¬
	with icon (POSIX file "%s") ¬
	buttons {"Cancel", "Submit"} ¬
	default button "Submit"

return text returned of result
`, escape(image.Name()))

	cmd := exec.CommandContext(ctx, "osascript", "-e", script)

	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("CAPTCHA dialog: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}
