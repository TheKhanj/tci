package output

type Value struct {
	Value string
	Lazy  func() string
}

func (v Value) String() string {
	if v.Lazy != nil {
		return v.Lazy()
	}
	return v.Value
}

func NewCell(value string) Value {
	return Value{Value: value}
}

func NewLazyCell(fn func() string) Value {
	return Value{Lazy: fn}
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
