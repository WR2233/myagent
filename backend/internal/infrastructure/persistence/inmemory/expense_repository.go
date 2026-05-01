package inmemory

import (
	"context"
	"sync"

	"github.com/yourorg/kakeibo/internal/domain/entity"
	domainerrors "github.com/yourorg/kakeibo/internal/domain/errors"
	"github.com/yourorg/kakeibo/internal/domain/repository"
	"github.com/yourorg/kakeibo/internal/domain/valueobject"
)

type InMemoryExpenseRepository struct {
	mu       sync.RWMutex
	expenses map[string]*entity.Expense
}

func NewInMemoryExpenseRepository() repository.ExpenseRepository {
	return &InMemoryExpenseRepository{
		expenses: make(map[string]*entity.Expense),
	}
}

func (r *InMemoryExpenseRepository) Save(ctx context.Context, expense *entity.Expense) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := expense.ID().String()
	if _, exists := r.expenses[key]; exists {
		return domainerrors.ErrDuplicateExpense
	}
	r.expenses[key] = expense
	return nil
}

func (r *InMemoryExpenseRepository) FindByID(ctx context.Context, id valueobject.ExpenseID) (*entity.Expense, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.expenses[id.String()]
	if !ok {
		return nil, domainerrors.ErrExpenseNotFound
	}
	return e, nil
}

func (r *InMemoryExpenseRepository) FindAll(ctx context.Context, filter repository.ExpenseFilter) ([]*entity.Expense, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*entity.Expense, 0, len(r.expenses))
	for _, e := range r.expenses {
		result = append(result, e)
	}
	return result, nil
}

func (r *InMemoryExpenseRepository) Delete(ctx context.Context, id valueobject.ExpenseID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.expenses[id.String()]; !ok {
		return domainerrors.ErrExpenseNotFound
	}
	delete(r.expenses, id.String())
	return nil
}
