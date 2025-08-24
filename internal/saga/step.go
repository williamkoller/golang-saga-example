package saga

type Step interface {
	Name() string
	Execute() error
	Compensate() error
}
