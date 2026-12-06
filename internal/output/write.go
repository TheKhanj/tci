package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

type writeNs struct{}

var Writer = writeNs{}

func (writeNs) Write(
	w io.Writer,
	format OutputFormat,
	headers []string,
	rows []TableRow,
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
		return Writer.WriteTabular(w, format, headers, rows)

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
) error {
	switch format {
	case OutputFormatTable:
		return Writer.WriteTable(w, names, arr)
	case OutputFormatCSV:
		return Writer.WriteCSV(w, names, arr)
	case OutputFormatTSV:
		return Writer.WriteTSV(w, names, arr)
	default:
		return fmt.Errorf("unsupported tabular output format: %q", format)
	}
}

func (writeNs) WriteTable(
	w io.Writer,
	names []string,
	arr []TableRow,
) error {
	if len(arr) == 0 {
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	fmt.Fprintln(tw, strings.Join(names, "\t"))
	for _, item := range arr {
		v := item.Values()

		fmt.Fprintln(tw, strings.Join(SelectCells(v, names), "\t"))
	}

	return tw.Flush()
}

func (writeNs) WriteCSV(
	w io.Writer,
	names []string,
	arr []TableRow,
) error {
	cw := csv.NewWriter(w)

	if err := cw.Write(names); err != nil {
		return err
	}

	for _, item := range arr {
		v := item.Values()

		if err := cw.Write(SelectCells(v, names)); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

func (writeNs) WriteTSV(
	w io.Writer,
	names []string,
	arr []TableRow,
) error {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'

	if err := cw.Write(names); err != nil {
		return err
	}

	for _, item := range arr {
		v := item.Values()

		if err := cw.Write(SelectCells(v, names)); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}
