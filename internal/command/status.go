package command

import (
	"context"
	"fmt"
	"os"

	"github.com/thekhanj/tci/internal/app"
	"github.com/thekhanj/tci/internal/config"
	"github.com/thekhanj/tci/internal/output"
	"github.com/urfave/cli/v3"
)

func status(
	ctx context.Context,
	configPath string,
	outputOpts OutputOptions,
) error {
	cfg, err := config.ReadConfig(configPath)
	if err != nil {
		return err
	}

	panels, err := app.GetPanels(ctx, cfg)
	if err != nil {
		return err
	}

	switch output.OutputFormat(outputOpts.Format) {
	case output.OutputJson:
		return output.TableWriteJson(os.Stdout, panels)

	case output.OutputTsv:
		var columns output.Columns
		if len(panels) > 0 {
			columns = panels[0].Columns()
		}

		headers := outputOpts.Headers(columns.Headers)
		return output.TableWriteTsv(os.Stdout, headers, panels)

	default:
		return fmt.Errorf("unsupported output format: %q", outputOpts.Format)
	}
}

func StatusCommand() *cli.Command {
	var (
		configPath string
		output     OutputOptions
	)

	return &cli.Command{
		Name:  "status",
		Usage: "Display panel status",
		Flags: append(
			OutputFlags(&output),
			ConfigFlag(&configPath),
		),
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return status(ctx, configPath, output)
		},
	}
}
