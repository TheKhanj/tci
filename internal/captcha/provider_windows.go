package captcha

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"unicode/utf16"
)

var DefaultCaptchaProvider = WindowsProvider

func WindowsProvider(ctx context.Context, captcha []byte) (string, error) {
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

	script := fmt.Sprintf(`
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing

$form = New-Object System.Windows.Forms.Form
$form.Text = 'CAPTCHA'
$form.Width = 430
$form.Height = 300
$form.StartPosition = 'CenterScreen'
$form.FormBorderStyle = 'FixedDialog'
$form.MaximizeBox = $false
$form.MinimizeBox = $false
$form.TopMost = $true

$image = [System.Drawing.Image]::FromFile('%s')
$picture = New-Object System.Windows.Forms.PictureBox
$picture.Image = $image
$picture.SizeMode = 'Zoom'
$picture.SetBounds(10, 10, 390, 160)
$form.Controls.Add($picture)

$label = New-Object System.Windows.Forms.Label
$label.Text = 'Enter CAPTCHA:'
$label.SetBounds(10, 180, 390, 20)
$form.Controls.Add($label)

$input = New-Object System.Windows.Forms.TextBox
$input.SetBounds(10, 205, 390, 25)
$form.Controls.Add($input)

$submit = New-Object System.Windows.Forms.Button
$submit.Text = 'Submit'
$submit.DialogResult = [System.Windows.Forms.DialogResult]::OK
$submit.SetBounds(240, 240, 75, 25)
$form.Controls.Add($submit)

$cancel = New-Object System.Windows.Forms.Button
$cancel.Text = 'Cancel'
$cancel.DialogResult = [System.Windows.Forms.DialogResult]::Cancel
$cancel.SetBounds(325, 240, 75, 25)
$form.Controls.Add($cancel)

$form.AcceptButton = $submit
$form.CancelButton = $cancel

$result = $form.ShowDialog()
if ($result -eq [System.Windows.Forms.DialogResult]::OK) {
    [Console]::Write($input.Text)
} else {
    exit 1
}

$image.Dispose()
$form.Dispose()
`, strings.ReplaceAll(image.Name(), "'", "''"))

	encoded := utf16.Encode([]rune(script))
	data := make([]byte, len(encoded)*2)
	for i, v := range encoded {
		binary.LittleEndian.PutUint16(data[i*2:], v)
	}

	cmd := exec.CommandContext(
		ctx,
		"powershell.exe",
		"-NoProfile",
		"-NonInteractive",
		"-WindowStyle", "Hidden",
		"-STA",
		"-EncodedCommand", base64.StdEncoding.EncodeToString(data),
	)

	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("CAPTCHA dialog: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}
