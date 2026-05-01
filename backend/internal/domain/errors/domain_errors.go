package domainerrors

import "errors"

var (
	ErrZeroAmount        = errors.New("expense amount must be greater than zero")
	ErrInvalidRecordedAt = errors.New("expense recorded_at must not be zero time")
	ErrExpenseNotFound   = errors.New("expense not found")
	ErrDuplicateExpense  = errors.New("expense already exists")
)

type DomainError struct {
	Code    string
	Message string
	Err     error
}

func (e *DomainError) Error() string { return e.Message }
func (e *DomainError) Unwrap() error { return e.Err }

func NewDomainError(code string, message string, err error) *DomainError {
	return &DomainError{Code: code, Message: message, Err: err}
}
