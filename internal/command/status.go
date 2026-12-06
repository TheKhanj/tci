package command

import (
	"context"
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

	table := output.Convert(panels)
	return output.Writer.Write(
		os.Stdout,
		output.OutputFormat(outputOpts.OutputFormat),
		outputOpts.Headers(table),
		table,
		outputOpts.WriteOptions(),
	)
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
