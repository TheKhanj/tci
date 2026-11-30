package captcha

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func DefaultCaptchaProvider(ctx context.Context, captcha []byte) (string, error) {
	if _, err := exec.LookPath("dialog"); err == nil {
		return SwiftDialogProvider(ctx, captcha)
	}

	return OsascriptProvider(ctx, captcha)
}

func OsascriptProvider(ctx context.Context, captcha []byte) (string, error) {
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

func SwiftDialogProvider(ctx context.Context, captcha []byte) (string, error) {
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

	cmd := exec.CommandContext(
		ctx, "/usr/local/bin/dialog",
		"--title", "CAPTCHA",
		"--message", "Enter CAPTCHA:",
		"--image", image.Name(),
		"--textfield", "CAPTCHA",
		"--button1", "Submit",
		"--button2", "Cancel",
		"--json",
	)

	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 2 {
			return "", context.Canceled
		}
		return "", fmt.Errorf("CAPTCHA dialog: %w", err)
	}

	var result struct {
		CAPTCHA string `json:"CAPTCHA"`
	}

	if err := json.Unmarshal(out, &result); err != nil {
		return "", fmt.Errorf("parse CAPTCHA dialog response: %w", err)
	}

	return strings.TrimSpace(result.CAPTCHA), nil
}
