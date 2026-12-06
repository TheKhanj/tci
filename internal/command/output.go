package command

import (
	"fmt"
	"os"

	"github.com/thekhanj/tci/internal/output"
	"github.com/urfave/cli/v3"
	"golang.org/x/term"
)

type Color string

const (
	ColorAuto Color = "auto"
	ColorOn   Color = "on"
	ColorOff  Color = "off"
)

func (c Color) IsEnabled() bool {
	switch c {
	case ColorOn:
		return true
	case ColorOff:
		return false
	case ColorAuto:
		return term.IsTerminal(int(os.Stdout.Fd()))
	default:
		panic("unreachable")
	}
}

type OutputOptions struct {
	Wide            bool
	SelectedColumns []string
	OutputFormat    string
	Color           Color
	NoHeader        bool
	HumanReadable   bool
}

func (o OutputOptions) Headers(
	table []output.TableRow,
) []string {
	if len(o.SelectedColumns) != 0 {
		return o.SelectedColumns
	}

	if len(table) == 0 {
		return []string{}
	}

	headers := table[0].Headers()

	var set output.HeaderSet = output.HeaderSetDefault
	if o.Wide {
		set = output.HeaderSetWide
	}

	return headers.Select(set)
}

func (o OutputOptions) WriteOptions() output.WriteOptions {
	return output.WriteOptions{
		FormatOptions: output.FormatOptions{
			Color:         o.Color.IsEnabled(),
			HumanReadable: o.HumanReadable,
		},
		NoHeaders: o.NoHeader,
	}
}

func OutputFlags(opts *OutputOptions) []cli.Flag {
	return []cli.Flag{
		&cli.BoolFlag{
			Name:        "wide",
			Aliases:     []string{"w"},
			Usage:       "Display all available columns",
			Destination: &opts.Wide,
		},
		&cli.StringSliceFlag{
			Name:        "columns",
			Usage:       "Select columns to display",
			Destination: &opts.SelectedColumns,
		},
		&cli.StringFlag{
			Name:        "format",
			Aliases:     []string{"f"},
			Usage:       "Output format (table, tsv, csv, json, jsonl)",
			Value:       "table",
			Destination: &opts.OutputFormat,
		},
		&cli.StringFlag{
			Name:  "color",
			Usage: "Colorize output (auto, on, off)",
			Value: "auto",
			Validator: func(c string) error {
				switch Color(c) {
				case ColorAuto, ColorOn, ColorOff:
					return nil
				default:
					return fmt.Errorf("invalid color mode `%s`", string(c))
				}
			},
		},
		&cli.BoolFlag{
			Name:        "no-header",
			Usage:       "Omit column headers",
			Destination: &opts.NoHeader,
		},
		&cli.BoolFlag{
			Name:        "human-readable",
			Aliases:     []string{"h"},
			Usage:       "Format values for human readability",
			Destination: &opts.HumanReadable,
		},
	}
}
