package repository

import (
	"context"
	"time"

	"github.com/yourorg/kakeibo/internal/domain/entity"
	"github.com/yourorg/kakeibo/internal/domain/valueobject"
)

type ExpenseFilter struct {
	From     *time.Time
	To       *time.Time
	Category *valueobject.Category
}

type ExpenseRepository interface {
	Save(ctx context.Context, expense *entity.Expense) error
	FindByID(ctx context.Context, id valueobject.ExpenseID) (*entity.Expense, error)
	FindAll(ctx context.Context, filter ExpenseFilter) ([]*entity.Expense, error)
	Delete(ctx context.Context, id valueobject.ExpenseID) error
}
