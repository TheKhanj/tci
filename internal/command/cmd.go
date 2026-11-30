package command

import (
	"github.com/urfave/cli/v3"
)

func NewCommand() cli.Command {
	return cli.Command{
		Name:                  "tci",
		Usage:                 "Manage internet.tci.ir panel",
		EnableShellCompletion: true,
		Commands: []*cli.Command{
			StatusCommand(),
			ConfigCommand,
			VersionCommand,
		},
	}
}
