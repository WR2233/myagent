package expenseusecase

import (
	"context"

	"github.com/yourorg/kakeibo/internal/domain/entity"
	"github.com/yourorg/kakeibo/internal/domain/repository"
	"github.com/yourorg/kakeibo/internal/domain/valueobject"
	"github.com/yourorg/kakeibo/pkg/clock"
)

type expenseUsecaseImpl struct {
	repo  repository.ExpenseRepository
	clock clock.Clock
}

func NewExpenseUsecase(repo repository.ExpenseRepository, clk clock.Clock) ExpenseUsecase {
	return &expenseUsecaseImpl{repo: repo, clock: clk}
}

func (u *expenseUsecaseImpl) Create(ctx context.Context, input CreateExpenseInput) (*CreateExpenseOutput, error) {
	amount, err := valueobject.NewMoney(input.AmountCents, input.Currency)
	if err != nil {
		return nil, err
	}

	category, err := valueobject.NewCategory(input.Category)
	if err != nil {
		return nil, err
	}

	id := valueobject.NewExpenseID()

	expense, err := entity.NewExpense(id, amount, category, input.Description, u.clock.Now())
	if err != nil {
		return nil, err
	}

	if err := u.repo.Save(ctx, expense); err != nil {
		return nil, err
	}

	return &CreateExpenseOutput{Expense: expense}, nil
}

func (u *expenseUsecaseImpl) List(ctx context.Context, input ListExpensesInput) (*ListExpensesOutput, error) {
	expenses, err := u.repo.FindAll(ctx, input.Filter)
	if err != nil {
		return nil, err
	}
	return &ListExpensesOutput{Expenses: expenses}, nil
}
