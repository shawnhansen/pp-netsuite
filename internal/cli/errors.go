package cli

const (
	ExitOK        = 0
	ExitUsage     = 2
	ExitConfig    = 3
	ExitAuth      = 4
	ExitNetSuite  = 5
	ExitTruncated = 6
	ExitSafety    = 7
)

type CodedError struct {
	Code int
	Err  error
}

func (e CodedError) Error() string {
	return e.Err.Error()
}

func (e CodedError) Unwrap() error {
	return e.Err
}

func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	if coded, ok := err.(CodedError); ok {
		return coded.Code
	}
	return 1
}

func coded(code int, err error) error {
	if err == nil {
		return nil
	}
	return CodedError{Code: code, Err: err}
}
