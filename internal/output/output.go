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
	ColumnsDefault ColumnSet = iota
	ColumnsWide
)

type Column struct {
	Header string
	Set    ColumnSet
}

type Columns []Column

type HeadersFn = func(set ColumnSet) []string

func (cs Columns) Headers(set ColumnSet) []string {
	ret := make([]string, 0)
	for _, c := range cs {
		if c.Set <= set {
			ret = append(ret, c.Header)
		}
	}
	return ret
}

func NewColumn(name string, set ColumnSet) Column {
	return Column{name, set}
}

type OutputFormat string

const (
	OutputTable OutputFormat = "table"
	OutputTsv   OutputFormat = "tsv"
	OutputCsv   OutputFormat = "csv"
	OutputJson  OutputFormat = "json"
	OutputJsonL OutputFormat = "jsonl"
)

func (f OutputFormat) IsTabular() bool {
	switch f {
	case OutputTable, OutputTsv, OutputCsv:
		return true
	}

	return false
}

type Tabular interface {
	Columns() Columns
	Values(names []string) []string
}

func TableWrite[T Tabular](
	w io.Writer,
	format OutputFormat,
	headers func(headersFn HeadersFn) []string,
	rows []T,
) error {
	switch {
	case format == OutputJson:
		return TableWriteJson(w, rows)

	case format == OutputJsonL:
		return TableWriteJsonL(w, rows)

	case format.IsTabular():
		var columns Columns
		if len(rows) > 0 {
			columns = rows[0].Columns()
		}

		h := headers(columns.Headers)
		return TableWriteTabular(w, format, h, rows)

	default:
		return fmt.Errorf("unsupported output format: %q", format)
	}
}

func TableWriteJson[T Tabular](
	w io.Writer, arr []T,
) error {
	return json.NewEncoder(w).Encode(arr)
}

func TableWriteJsonL[T Tabular](
	w io.Writer, arr []T,
) error {
	enc := json.NewEncoder(w)

	for _, item := range arr {
		if err := enc.Encode(item); err != nil {
			return err
		}
	}

	return nil
}

func TableWriteTabular[T Tabular](
	w io.Writer,
	format OutputFormat,
	names []string,
	arr []T,
) error {
	switch format {
	case OutputTable:
		return TableWriteTable(w, names, arr)
	case OutputCsv:
		return TableWriteCsv(w, names, arr)
	case OutputTsv:
		return TableWriteTsv(w, names, arr)
	default:
		return fmt.Errorf("unsupported tabular output format: %q", format)
	}
}

func TableWriteTable[T Tabular](
	w io.Writer,
	names []string,
	arr []T,
) error {
	if len(arr) == 0 {
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	fmt.Fprintln(tw, strings.Join(names, "\t"))
	for _, item := range arr {
		fmt.Fprintln(tw, strings.Join(item.Values(names), "\t"))
	}

	return tw.Flush()
}

func TableWriteCsv[T Tabular](
	w io.Writer,
	names []string,
	arr []T,
) error {
	cw := csv.NewWriter(w)

	if err := cw.Write(names); err != nil {
		return err
	}

	for _, item := range arr {
		if err := cw.Write(item.Values(names)); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

func TableWriteTsv[T Tabular](
	w io.Writer,
	names []string,
	arr []T,
) error {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'

	if err := cw.Write(names); err != nil {
		return err
	}

	for _, item := range arr {
		if err := cw.Write(item.Values(names)); err != nil {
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

func SelectCell(fields []string, values map[string]Cell) []string {
	row := make([]string, 0, len(fields))

	for _, field := range fields {
		row = append(row, values[field].String())
	}

	return row
}
