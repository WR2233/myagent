package valueobject

import (
	"errors"

	"github.com/google/uuid"
)

type ExpenseID struct {
	value string
}

func NewExpenseID() ExpenseID {
	return ExpenseID{value: uuid.New().String()}
}

func ExpenseIDFromString(s string) (ExpenseID, error) {
	if _, err := uuid.Parse(s); err != nil {
		return ExpenseID{}, errors.New("invalid expense ID format")
	}
	return ExpenseID{value: s}, nil
}

func (id ExpenseID) String() string { return id.value }
func (id ExpenseID) IsZero() bool   { return id.value == "" }
