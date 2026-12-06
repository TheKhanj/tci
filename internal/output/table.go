package output

type HeaderSet int

const (
	HeaderSetDefault HeaderSet = iota
	HeaderSetWide
	HeaderSetAll
)

type Header struct {
	Name string
	Set  HeaderSet
}

func NewHeader(name string, set HeaderSet) Header {
	return Header{name, set}
}

type Headers []Header

func (cs Headers) Select(set HeaderSet) []string {
	ret := make([]string, 0)
	for _, c := range cs {
		if c.Set <= set {
			ret = append(ret, c.Name)
		}
	}
	return ret
}

type TableRow interface {
	Headers() Headers
	Values() map[string]Value
}
