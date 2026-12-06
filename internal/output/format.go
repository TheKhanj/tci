package output

type OutputFormat string

const (
	OutputFormatTSV   OutputFormat = "tsv"
	OutputFormatTable OutputFormat = "table"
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
