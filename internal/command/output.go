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

func (o OutputOptions) Headers(headersFn output.HeadersFn) []string {
	if len(o.SelectedColumns) != 0 {
		return o.SelectedColumns
	}
	if o.Wide {
		return headersFn(output.ColumnsWide)
	}

	return headersFn(output.ColumnsDefault)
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
