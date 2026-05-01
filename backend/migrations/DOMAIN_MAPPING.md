# Domain ↔ Database Mapping

クリーンアーキテクチャにおけるDomain層とDatabase層のマッピング。

## Entity: Expense

### Domain定義（Go）

```go
// internal/domain/entity/expense.go
type Expense struct {
    id          valueobject.ExpenseID      // UUID, unique identifier
    amount      valueobject.Money          // {amountCents, currency}
    category    valueobject.Category       // type-safe enum
    description string                     // optional description
    recordedAt  time.Time                  // transaction timestamp
}

func (e *Expense) ID() valueobject.ExpenseID { return e.id }
func (e *Expense) Amount() valueobject.Money { return e.amount }
func (e *Expense) Category() valueobject.Category { return e.category }
func (e *Expense) Description() string { return e.description }
func (e *Expense) RecordedAt() time.Time { return e.recordedAt }
```

### Database定義（PostgreSQL）

```sql
-- migrations/001_create_expenses_table.sql
CREATE TABLE expenses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    amount_cents BIGINT NOT NULL CONSTRAINT amount_cents_positive CHECK (amount_cents > 0),
    currency VARCHAR(3) NOT NULL DEFAULT 'JPY',
    category expense_category NOT NULL,
    description TEXT,
    recorded_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
```

## Value Objects

### Money Value Object

**Domain:**

```go
// internal/domain/valueobject/money.go
type Money struct {
    amountCents int64   // Cent unit (avoids floating-point errors)
    currency    string  // ISO 4217 code (e.g., "JPY", "USD")
}

func NewMoney(amountCents int64, currency string) (Money, error) {
    if amountCents < 0 {
        return Money{}, errors.New("money amount cannot be negative")
    }
    if currency == "" {
        return Money{}, errors.New("currency is required")
    }
    return Money{amountCents: amountCents, currency: currency}, nil
}

func (m Money) AmountCents() int64 { return m.amountCents }
func (m Money) Currency() string    { return m.currency }
```

**Database:**

```sql
amount_cents BIGINT NOT NULL CONSTRAINT amount_cents_positive CHECK (amount_cents > 0)
currency VARCHAR(3) NOT NULL DEFAULT 'JPY' CONSTRAINT currency_valid CHECK (currency ~ '^[A-Z]{3}$')
```

**Why BIGINT + separate cents?**

| Approach | Pros | Cons |
|----------|------|------|
| DECIMAL(19,2) | Natural decimal | Floating-point errors possible |
| **BIGINT (cents)** | ✓ No floating-point error | Need to divide by 100 when displaying |
| | ✓ Financial standard | |
| | ✓ SQL type-safe | |
| INTEGER | Fast | Limited range (only up to ~21M) |

**Example:**

```
Domain: Money{amountCents: 1500, currency: "JPY"}
        = 1,500 yen = 15.00 USD

Database: INSERT ... VALUES (1500, 'JPY')
          SQL: SELECT amount_cents / 100 as display_amount
          = 15.00
```

### ExpenseID Value Object

**Domain:**

```go
// internal/domain/valueobject/expense_id.go
type ExpenseID struct {
    value string  // UUID v4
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
```

**Database:**

```sql
id UUID PRIMARY KEY DEFAULT gen_random_uuid()
```

**Why UUID?**

| Approach | Use Case |
|----------|----------|
| AUTO_INCREMENT INT | Local DB only, predictable |
| **UUID** | ✓ Distributed systems |
| | ✓ Privacy (not guessable) |
| | ✓ No coordination needed |

### Category Value Object

**Domain:**

```go
// internal/domain/valueobject/category.go
type CategoryType string

const (
    CategoryFood          CategoryType = "food"
    CategoryTransport     CategoryType = "transport"
    CategoryUtility       CategoryType = "utility"
    CategoryEntertainment CategoryType = "entertainment"
    CategoryOther         CategoryType = "other"
)

type Category struct {
    value CategoryType
}

func NewCategory(s string) (Category, error) {
    switch CategoryType(s) {
    case CategoryFood, CategoryTransport, ...:
        return Category{value: CategoryType(s)}, nil
    default:
        return Category{}, errors.New("unknown category: " + s)
    }
}
```

**Database:**

```sql
CREATE TYPE expense_category AS ENUM (
    'food',
    'transport',
    'utility',
    'entertainment',
    'other'
);

category expense_category NOT NULL
```

**Why ENUM?**

```
Domain validates: NewCategory("invalid") → error ✓

Database enforces: INSERT INTO expenses (category) VALUES ('invalid')
                   → PostgreSQL constraint violation ✓

Two layers of protection = type safety
```

## Invariant Constraints

Domain层で定義されたビジネス規則がDBレベルでも実装されている。

### Zero Amount Check

**Domain:**

```go
// internal/domain/errors/domain_errors.go
var ErrZeroAmount = errors.New("expense amount must be greater than zero")

// internal/domain/entity/expense.go
func NewExpense(..., amount Money, ...) (*Expense, error) {
    if amount.IsZero() {
        return nil, ErrZeroAmount  // ← Domain invariant
    }
    // ...
}
```

**Database:**

```sql
amount_cents BIGINT NOT NULL CONSTRAINT amount_cents_positive CHECK (amount_cents > 0)
                                         ↑
                                      DB constraint
```

**Flow:**

```
User Input
    ↓
Domain Layer (Go)
├─ valueobject.NewMoney(1500, "JPY")
│  └─ Check: 1500 > 0 ✓
├─ entity.NewExpense(...)
│  └─ Check: amount.IsZero() ✗
├─ UseCase.Create()
│  └─ repository.Save(expense)
│
Database Layer (PostgreSQL)
├─ INSERT expenses (...)
│  └─ CHECK (amount_cents > 0) ✓
└─ Stored ✓
```

### Invalid Recorded At

**Domain:**

```go
var ErrInvalidRecordedAt = errors.New("expense recorded_at must not be zero time")

func NewExpense(..., recordedAt time.Time) (*Expense, error) {
    if recordedAt.IsZero() {
        return nil, ErrInvalidRecordedAt
    }
    // ...
}
```

**Database:**

```sql
recorded_at TIMESTAMP WITH TIME ZONE NOT NULL
            ↑
         DB constraint (NULL not allowed)
```

## Repository Implementation

### From Go to SQL

```go
// Usecase calls:
func (u *expenseUsecaseImpl) Create(ctx, input) {
    expense, _ := entity.NewExpense(...)  // Domain layer validates
    u.repo.Save(ctx, expense)             // Repository interface
}

// Repository implementation (Supabase adapter):
func (r *supabaseRepository) Save(ctx context.Context, expense *entity.Expense) error {
    const q = `
        INSERT INTO expenses (id, amount_cents, currency, category, description, recorded_at)
        VALUES ($1, $2, $3, $4, $5, $6)
    `
    _, err := r.db.ExecContext(ctx, q,
        expense.ID().String(),           // UUID
        expense.Amount().AmountCents(),  // BIGINT
        expense.Amount().Currency(),     // VARCHAR(3)
        expense.Category().String(),     // expense_category
        expense.Description(),           // TEXT
        expense.RecordedAt(),           // TIMESTAMP WITH TIME ZONE
    )
    return err
}
```

### From SQL Back to Go

```go
// Repository: SELECT expenses
func (r *supabaseRepository) FindByID(ctx context.Context, id valueobject.ExpenseID) (*entity.Expense, error) {
    const q = `
        SELECT id, amount_cents, currency, category, description, recorded_at
        FROM expenses WHERE id = $1
    `
    row := r.db.QueryRowContext(ctx, q, id.String())

    // Scan SQL results back to domain objects
    var (
        idStr       string
        amountCents int64
        currency    string
        categoryStr string
        description string
        recordedAt  time.Time
    )
    if err := row.Scan(&idStr, &amountCents, &currency, &categoryStr, &description, &recordedAt); err != nil {
        if err == sql.ErrNoRows {
            return nil, domainerrors.ErrExpenseNotFound
        }
        return nil, err
    }

    // Reconstruct domain entity
    id, _ := valueobject.ExpenseIDFromString(idStr)
    money, _ := valueobject.NewMoney(amountCents, currency)
    category, _ := valueobject.NewCategory(categoryStr)

    return entity.ReconstructExpense(id, money, category, description, recordedAt), nil
}
```

## Indexes for Usecase Performance

**Usecase:**

```go
// ListExpenses usecase: find expenses by date range + category
type ListExpensesInput struct {
    Filter repository.ExpenseFilter
}

type ExpenseFilter struct {
    From     *time.Time
    To       *time.Time
    Category *valueobject.Category
}
```

**Database Indexes:**

```sql
-- Index 1: Date range queries (most common)
CREATE INDEX idx_expenses_recorded_at ON expenses(recorded_at DESC);

-- Index 2: Category filtering
CREATE INDEX idx_expenses_category ON expenses(category);

-- Index 3: Composite (date + category)
CREATE INDEX idx_expenses_recorded_at_category ON expenses(recorded_at DESC, category);
```

**Query Optimization:**

```sql
-- Without indexes: Full table scan O(n)
SELECT * FROM expenses WHERE recorded_at > $1 AND category = $2;

-- With idx_expenses_recorded_at_category: Index scan O(log n)
EXPLAIN ANALYZE SELECT * FROM expenses WHERE recorded_at > $1 AND category = $2;
                              ↑
                         Uses index (fast)
```

## Summary Table

| Domain | Type | Database | Constraint | Reason |
|--------|------|----------|-----------|--------|
| ExpenseID | value object | UUID | PRIMARY KEY | Unique identifier |
| Money.amountCents | value object | BIGINT | CHECK > 0 | No floating-point errors |
| Money.currency | value object | VARCHAR(3) | DEFAULT 'JPY' | ISO 4217 standard |
| Category | value object | ENUM | CONSTRAINT | Type safety |
| description | string | TEXT | nullable | Optional field |
| recordedAt | time.Time | TIMESTAMP | NOT NULL | Required business rule |

---

このマッピングにより、Domain層とDatabase層が密に連携し、ビジネス規則が全層で一貫して実装される。
