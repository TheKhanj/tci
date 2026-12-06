package output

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
