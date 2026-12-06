package output

type FormatOptions struct {
	Color         bool
	HumanReadable bool
}

type Formatter = func(value string, opt FormatOptions) string

func RawFormatter(value string, opt FormatOptions) string {
	return value
}

type Value struct {
	Value     string
	Lazy      func() string
	Formatter Formatter
}

func (v Value) String() string {
	if v.Lazy != nil {
		return v.Lazy()
	}
	return v.Value
}

func (v Value) Format(opt FormatOptions) string {
	raw := v.String()
	formatter := v.Formatter
	if formatter == nil {
		formatter = RawFormatter
	}

	return formatter(raw, opt)
}

func Cell(value string) Value {
	return Value{Value: value}
}

func FormattedCell(value string, formatter Formatter) Value {
	return Value{Value: value, Formatter: formatter}
}

func LazyCell(fn func() string) Value {
	return Value{Lazy: fn}
}

func LazyFormattedCell(
	fn func() string, formatter Formatter,
) Value {
	return Value{Lazy: fn, Formatter: formatter}
}

func SelectCells(
	values map[string]Value, names []string,
) []string {
	row := make([]string, 0, len(names))

	for _, field := range names {
		row = append(row, values[field].String())
	}

	return row
}
