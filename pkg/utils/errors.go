package utils

import (
	"errors"
	"fmt"
)

// WrapError wraps an error with additional context
func WrapError(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

// IsErrorType checks if an error is of a specific type
func IsErrorType(err, target error) bool {
	return errors.Is(err, target)
}

// MultiError represents multiple errors
type MultiError struct {
	Errors []error
}

// Error implements the error interface
func (m *MultiError) Error() string {
	if len(m.Errors) == 0 {
		return "no errors"
	}
	if len(m.Errors) == 1 {
		return m.Errors[0].Error()
	}
	return fmt.Sprintf("multiple errors: %d errors occurred", len(m.Errors))
}

// Add adds an error to the MultiError
func (m *MultiError) Add(err error) {
	if err != nil {
		m.Errors = append(m.Errors, err)
	}
}

// HasErrors returns true if there are any errors
func (m *MultiError) HasErrors() bool {
	return len(m.Errors) > 0
}

// FirstError returns the first error or nil
func (m *MultiError) FirstError() error {
	if len(m.Errors) == 0 {
		return nil
	}
	return m.Errors[0]
}
