package command

import (
	"github.com/thekhanj/tci/internal/output"
	"github.com/urfave/cli/v3"
)

type OutputOptions struct {
	Wide            bool
	SelectedColumns []string
	Format          string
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
			Usage:       "Columns to display",
			Destination: &opts.SelectedColumns,
		},
		&cli.StringFlag{
			Name:        "output",
			Aliases:     []string{"o"},
			Usage:       "Output format (table, tsv, csv, json, jsonl)",
			Value:       "table",
			Destination: &opts.Format,
		},
	}
}
