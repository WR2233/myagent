package expenseusecase

import (
	"context"

	"github.com/yourorg/kakeibo/internal/domain/entity"
	"github.com/yourorg/kakeibo/internal/domain/repository"
)

type CreateExpenseInput struct {
	AmountCents int64
	Currency    string
	Category    string
	Description string
}

type CreateExpenseOutput struct {
	Expense *entity.Expense
}

type ListExpensesInput struct {
	Filter repository.ExpenseFilter
}

type ListExpensesOutput struct {
	Expenses []*entity.Expense
}

type ExpenseUsecase interface {
	Create(ctx context.Context, input CreateExpenseInput) (*CreateExpenseOutput, error)
	List(ctx context.Context, input ListExpensesInput) (*ListExpensesOutput, error)
}
