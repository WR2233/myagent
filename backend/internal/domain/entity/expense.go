package entity

import (
	"time"

	domainerrors "github.com/yourorg/kakeibo/internal/domain/errors"
	"github.com/yourorg/kakeibo/internal/domain/valueobject"
)

type Expense struct {
	id          valueobject.ExpenseID
	amount      valueobject.Money
	category    valueobject.Category
	description string
	recordedAt  time.Time
}

func NewExpense(
	id valueobject.ExpenseID,
	amount valueobject.Money,
	category valueobject.Category,
	description string,
	recordedAt time.Time,
) (*Expense, error) {
	if amount.IsZero() {
		return nil, domainerrors.ErrZeroAmount
	}
	if recordedAt.IsZero() {
		return nil, domainerrors.ErrInvalidRecordedAt
	}
	return &Expense{
		id:          id,
		amount:      amount,
		category:    category,
		description: description,
		recordedAt:  recordedAt,
	}, nil
}

func ReconstructExpense(
	id valueobject.ExpenseID,
	amount valueobject.Money,
	category valueobject.Category,
	description string,
	recordedAt time.Time,
) *Expense {
	return &Expense{
		id:          id,
		amount:      amount,
		category:    category,
		description: description,
		recordedAt:  recordedAt,
	}
}

func (e *Expense) ID() valueobject.ExpenseID    { return e.id }
func (e *Expense) Amount() valueobject.Money    { return e.amount }
func (e *Expense) Category() valueobject.Category { return e.category }
func (e *Expense) Description() string          { return e.description }
func (e *Expense) RecordedAt() time.Time        { return e.recordedAt }
