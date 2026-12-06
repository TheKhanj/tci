package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

type writeNs struct{}

type WriteOptions struct {
	FormatOptions
	NoHeaders bool
}

var Writer = writeNs{}

func (writeNs) Write(
	w io.Writer,
	format OutputFormat,
	headers []string,
	rows []TableRow,
	opts WriteOptions,
) error {
	if len(rows) == 0 {
		return nil
	}

	switch {
	case format == OutputFormatJSON:
		return Writer.WriteJSON(w, rows)

	case format == OutputFormatJSONL:
		return Writer.WriteJSONL(w, rows)

	case format.IsTabular():
		return Writer.WriteTabular(w, format, headers, rows, opts)

	default:
		return fmt.Errorf("unsupported output format: %q", format)
	}
}

func (writeNs) WriteJSON(
	w io.Writer, arr []TableRow,
) error {
	return json.NewEncoder(w).Encode(arr)
}

func (writeNs) WriteJSONL(
	w io.Writer, arr []TableRow,
) error {
	enc := json.NewEncoder(w)

	for _, item := range arr {
		if err := enc.Encode(item); err != nil {
			return err
		}
	}

	return nil
}

func (writeNs) WriteTabular(
	w io.Writer,
	format OutputFormat,
	names []string,
	arr []TableRow,
	opts WriteOptions,
) error {
	switch format {
	case OutputFormatTable:
		return Writer.WriteTable(w, names, arr, opts)
	case OutputFormatCSV:
		return Writer.WriteCSV(w, names, arr, opts)
	case OutputFormatTSV:
		return Writer.WriteTSV(w, names, arr, opts)
	default:
		return fmt.Errorf("unsupported tabular output format: %q", format)
	}
}

func (writeNs) WriteTable(
	w io.Writer,
	names []string,
	arr []TableRow,
	opts WriteOptions,
) error {
	table := tablewriter.NewTable(
		w,
		tablewriter.WithRendition(tw.Rendition{
			Borders: tw.BorderNone,
			Symbols: tw.NewSymbols(tw.StyleNone),
			Settings: tw.Settings{
				Lines: tw.Lines{
					ShowHeaderLine: tw.Fail,
				},
			},
		}),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignLeft},
			},
			Header: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignLeft},
			},
		}),
		tablewriter.WithHeaderAutoFormat(tw.Fail),
	)

	if !opts.NoHeaders {
		table.Header(names)
	}

	for _, item := range arr {
		table.Append(selectCells(
			item.Values(),
			names,
			opts.FormatOptions,
		))
	}

	return table.Render()
}

func (writeNs) WriteCSV(
	w io.Writer,
	names []string,
	arr []TableRow,
	opts WriteOptions,
) error {
	return writeDelimited(w, names, arr, opts, ',')
}

func (writeNs) WriteTSV(
	w io.Writer,
	names []string,
	arr []TableRow,
	opts WriteOptions,
) error {
	opts.FormatOptions.Color = false
	return writeDelimited(w, names, arr, opts, '\t')
}

func writeDelimited(
	w io.Writer,
	names []string,
	arr []TableRow,
	opts WriteOptions,
	delimiter rune,
) error {
	cw := csv.NewWriter(w)
	cw.Comma = delimiter

	if !opts.NoHeaders {
		if err := cw.Write(names); err != nil {
			return err
		}
	}

	opts.FormatOptions.Color = false
	for _, item := range arr {
		if err := cw.Write(
			selectCells(item.Values(), names, opts.FormatOptions),
		); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

func selectCells(
	values map[string]Value, names []string, opt FormatOptions,
) []string {
	row := make([]string, 0, len(names))

	for _, field := range names {
		row = append(row, values[field].Format(opt))
	}

	return row
}
