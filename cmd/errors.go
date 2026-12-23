package cmd

import "fmt"

type UsageError struct{ Err error }

func (e *UsageError) Error() string { return e.Err.Error() }

func (e *UsageError) Unwrap() error { return e.Err }

func usageErrorf(format string, args ...any) error {
	return &UsageError{Err: fmt.Errorf(format, args...)}
}

// ResultError marks an error a command already provided to the user
// main uses this only to set the exit code
type ResultError struct{ Err error }

func (e *ResultError) Error() string { return e.Err.Error() }

func (e *ResultError) Unwrap() error { return e.Err }

func resultErrorf(format string, args ...any) error {
	return &ResultError{Err: fmt.Errorf(format, args...)}
}
