package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type MultiError struct {
	errs []error
}

func (e *MultiError) Error() string {
	res := make([]string, 0, len(e.errs))

	for _, err := range e.errs {
		res = append(res, err.Error())
	}
	return "2 errors occured:\n\t* " + strings.Join(res, "\t* ") + "\n"
}

func Append(err error, errs ...error) *MultiError {
	switch e := err.(type) {
	case *MultiError:
		e.errs = append(e.errs, errs...)
		return e
	default:
		res := make([]error, 0, len(errs)+1)
		if err != nil {
			res = append(res, err)
		}
		res = append(res, errs...)
		if len(res) == 0 {
			return nil
		}
		return &MultiError{
			errs: res,
		}
	}
}

func TestMultiError(t *testing.T) {
	var err error
	err = Append(err, errors.New("error 1"))
	err = Append(err, errors.New("error 2"))

	expectedMessage := "2 errors occured:\n\t* error 1\t* error 2\n"
	assert.EqualError(t, err, expectedMessage)
}
