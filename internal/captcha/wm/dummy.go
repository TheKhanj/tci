package wm

type DummyWm struct{}

func (DummyWm) WaitAndFloat(string) (<-chan error, error) {
	return nil, nil
}
