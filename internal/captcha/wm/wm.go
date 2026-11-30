package wm

type Wm interface {
	FloatOnOpen(title string) (<-chan error, error)
}
