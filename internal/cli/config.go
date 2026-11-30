package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/thekhanj/tci"
	"github.com/thekhanj/tci/internal/config"
	"github.com/urfave/cli/v3"
)

func ConfigFlag(path *string) cli.Flag {
	return &cli.StringFlag{
		Name:        "config",
		Aliases:     []string{"c"},
		Usage:       "Path to configuration file",
		Value:       config.DefaultConfigPath(),
		Destination: path,
	}
}

var ConfigCmd *cli.Command = &cli.Command{
	Name: "config",
	Commands: []*cli.Command{
		{
			Name: "schema",
			Action: func(ctx context.Context, cmd *cli.Command) error {
				var buf bytes.Buffer
				if err := json.Indent(&buf, tci.ConfigSchema, "", "  "); err != nil {
					return err
				}

				_, err := fmt.Fprint(os.Stdout, buf.String())
				return err
			},
		},
	},
}
