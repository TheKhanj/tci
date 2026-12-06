package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

type ColumnSet int

const (
	ColumnSetDefault ColumnSet = iota
	ColumnSetWide
)

type Header struct {
	Name string
	Set  ColumnSet
}

func NewHeader(name string, set ColumnSet) Header {
	return Header{name, set}
}

type Headers []Header

func (cs Headers) Set(set ColumnSet) []string {
	ret := make([]string, 0)
	for _, c := range cs {
		if c.Set <= set {
			ret = append(ret, c.Name)
		}
	}
	return ret
}

type OutputFormat string

const (
	OutputFormatTable OutputFormat = "table"
	OutputFormatTSV   OutputFormat = "tsv"
	OutputFormatCSV   OutputFormat = "csv"
	OutputFormatJSON  OutputFormat = "json"
	OutputFormatJSONL OutputFormat = "jsonl"
)

func (f OutputFormat) IsTabular() bool {
	switch f {
	case OutputFormatTable, OutputFormatTSV, OutputFormatCSV:
		return true
	default:
		return false
	}
}

type Tabular interface {
	Headers() Headers
	Values() map[string]Cell
}

func Convert[T Tabular](items []T) []Tabular {
	ret := make([]Tabular, 0, len(items))
	for _, item := range items {
		ret = append(ret, item)
	}
	return ret
}

type writeNs struct{}

var Writer = writeNs{}

func (writeNs) Write(
	w io.Writer,
	format OutputFormat,
	headers []string,
	rows []Tabular,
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
	w io.Writer, arr []Tabular,
) error {
	return json.NewEncoder(w).Encode(arr)
}

func (writeNs) WriteJSONL(
	w io.Writer, arr []Tabular,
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
	arr []Tabular,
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
	arr []Tabular,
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
	arr []Tabular,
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
	arr []Tabular,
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

type Cell struct {
	Value string
	Lazy  func() string
}

func (v Cell) String() string {
	if v.Lazy != nil {
		return v.Lazy()
	}
	return v.Value
}

func NewCell(value string) Cell {
	return Cell{Value: value}
}

func NewLazyCell(fn func() string) Cell {
	return Cell{Lazy: fn}
}

func SelectCells(
	values map[string]Cell, names []string,
) []string {
	row := make([]string, 0, len(names))

	for _, field := range names {
		row = append(row, values[field].String())
	}

	return row
}
