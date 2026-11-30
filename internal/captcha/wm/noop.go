package wm

type NoopWm struct{}

func (NoopWm) FloatOnOpen(string) (<-chan error, error) {
	return nil, nil
}
