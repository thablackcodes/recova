package outbox

import "errors"

type jobError struct {
	err       error
	permanent bool
}

func (e *jobError) Error() string { return e.err.Error() }
func (e *jobError) Unwrap() error { return e.err }
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &jobError{err: err, permanent: true}
}
func IsPermanent(err error) bool {
	var target *jobError
	return errors.As(err, &target) && target.permanent
}
