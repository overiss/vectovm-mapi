package healthcheck

import "fmt"

type Checker interface {
	Ready() error
}

type Composite struct {
	checkers []Checker
}

func NewComposite(checkers ...Checker) *Composite {
	return &Composite{checkers: checkers}
}

func (c *Composite) Ready() error {
	for _, checker := range c.checkers {
		if checker == nil {
			continue
		}
		if err := checker.Ready(); err != nil {
			return fmt.Errorf("%w", err)
		}
	}
	return nil
}
