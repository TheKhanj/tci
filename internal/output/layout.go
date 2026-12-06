package output

type Layout string

const (
	LayoutTable Layout = "table"
	LayoutTSV   Layout = "tsv"
	LayoutCSV   Layout = "csv"
	LayoutJSON  Layout = "json"
	LayoutJSONL Layout = "jsonl"
)

func (f Layout) IsTabular() bool {
	switch f {
	case LayoutTable, LayoutTSV, LayoutCSV:
		return true
	default:
		return false
	}
}
