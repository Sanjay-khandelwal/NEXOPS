package platform

type StartupError interface {
	error
	Operation() string
	Unwrap() error
}

type startupError struct {
	operation string
	err       error
}

func NewStartupError(operation string, err error) StartupError {
	return &startupError{
		operation: operation,
		err:       err,
	}
}

func (e *startupError) Error() string {
	return e.operation + ": " + e.err.Error()
}

func (e *startupError) Operation() string {
	return e.operation
}

func (e *startupError) Unwrap() error {
	return e.err
}
