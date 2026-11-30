package wm

type Wm interface {
	WaitAndFloat(title string) (<-chan error, error)
}
