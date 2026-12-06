package output

func Convert[T TableRow](items []T) []TableRow {
	ret := make([]TableRow, 0, len(items))
	for _, item := range items {
		ret = append(ret, item)
	}
	return ret
}
