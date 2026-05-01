# Quick Start Guide

## 5分でわかる Kakeibo アーキテクチャ

### ファイル構造の核

```
backend/
├── cmd/server/main.go                    ← DI配線（全層を知る唯一のファイル）
├── internal/domain/
│   ├── entity/expense.go                 ← Expense集約（不変性保証）
│   ├── repository/expense_repository.go  ← ★ ポート（インターフェース）
│   ├── valueobject/                      ← Money, ExpenseID, Category（型安全性）
│   └── errors/domain_errors.go           ← ドメインエラー
├── internal/usecase/expense/
│   ├── expense_usecase.go                ← Usecase インターフェース
│   ├── create_expense.go                 ← ビジネスロジック実装
│   └── expense_usecase_test.go           ← ★ TDD テスト（最初に書く）
├── internal/infrastructure/
│   ├── persistence/inmemory/             ← テスト用（DB不要）
│   └── persistence/supabase/             ← 本番用
└── pkg/clock/clock.go                    ← Clock抽象化（テスト可能）
```

### 3つの重要ファイル

#### 1. `expense_repository.go` — ポート定義

```go
// Domain層がインターフェースを定義
type ExpenseRepository interface {
    Save(ctx context.Context, expense *entity.Expense) error
    FindByID(ctx context.Context, id valueobject.ExpenseID) (*entity.Expense, error)
    ...
}
```

#### 2. `expense_usecase_test.go` — TDDテスト

```go
// テスト最初に書く → 実装がない → Red phase
func TestExpenseUsecase_Create_Success(t *testing.T) {
    mockRepo := new(MockExpenseRepository)
    uc := expenseusecase.NewExpenseUsecase(mockRepo, clk)
    
    mockRepo.On("Save", mock.Anything, ...).Return(nil)
    output, err := uc.Create(ctx, input)
    
    assert.NoError(t, err)
    mockRepo.AssertExpectations(t)
}
```

#### 3. `create_expense.go` — ユースケース実装

```go
// インターフェース注入（DB変更されても影響なし）
type expenseUsecaseImpl struct {
    repo  repository.ExpenseRepository  // ← インターフェース
    clock clock.Clock
}

func (u *expenseUsecaseImpl) Create(ctx context.Context, input CreateExpenseInput) (*CreateExpenseOutput, error) {
    amount, _ := valueobject.NewMoney(input.AmountCents, input.Currency)
    category, _ := valueobject.NewCategory(input.Category)
    id := valueobject.NewExpenseID()
    
    expense, _ := entity.NewExpense(id, amount, category, input.Description, u.clock.Now())
    u.repo.Save(ctx, expense)  // ← インターフェース経由
    
    return &CreateExpenseOutput{Expense: expense}, nil
}
```

### TDD サイクル（10分）

```bash
cd backend

# 1. Red — テストは失敗（実装がない）
go test ./internal/usecase/expense -v
# TestExpenseUsecase_Create_Success ✗

# 2. Green — 最小実装でパス
# create_expense.go を実装
go test ./internal/usecase/expense -v
# TestExpenseUsecase_Create_Success ✓

# 3. Refactor — コード改善（テストは常にグリーン）
# ログ追加、エラー処理改善など
go test ./internal/usecase/expense -v
# すべてグリーン ✓
```

### DI — インメモリ vs Supabase

#### テスト時（DB不要）

```bash
# インメモリ自動選択
export USE_INMEMORY=true
go run ./cmd/server
```

#### 本番時

```bash
# Supabase自動選択
export DATABASE_URL="postgresql://..."
go run ./cmd/server
```

**配線ロジック** (`main.go`):

```go
var expenseRepo repository.ExpenseRepository

if useInMemory {
    expenseRepo = inmemory.NewInMemoryExpenseRepository()
} else {
    expenseRepo = supabaseinfra.NewSupabaseExpenseRepository(db)
}

expenseUC := expenseusecase.NewExpenseUsecase(expenseRepo, clk)
```

### Next Step: 新機能追加パターン

例：「カテゴリ統計」機能を追加する場合

1. **ポート定義** (`domain/repository/`):
   ```go
   type CategoryRepository interface {
       GetStats(ctx, from, to) ([]CategoryStat, error)
   }
   ```

2. **テスト** (`usecase/statistics/`):
   ```go
   func TestGetCategoryStats(t *testing.T) {
       mockRepo := new(MockCategoryRepository)
       uc := NewStatisticsUsecase(mockRepo)
       // ...
   }
   ```

3. **実装** (`usecase/statistics/get_stats.go`):
   ```go
   func (u *statisticsImpl) GetCategoryStats(...) {
       // 純粋なビジネスロジック（DB import なし）
   }
   ```

4. **インフラ** (`infrastructure/persistence/supabase/category_repository.go`):
   ```go
   func (r *supabaseRepo) GetStats(...) {
       // SQL実装
   }
   ```

5. **配線** (`cmd/server/main.go`):
   ```go
   categoryRepo := supabaseinfra.NewCategoryRepository(db)
   statsUC := statistics.NewStatisticsUsecase(categoryRepo)
   ```

**既存コード変更なし**。レイヤーが独立している証拠。

### コマンド早見表

```bash
# テスト
make test-unit          # ユニットテスト
make test-integration   # 統合テスト
make test               # すべて

# ビルド
make build              # バイナリ生成 → bin/server

# インメモリDB でローカル実行
export USE_INMEMORY=true
go run ./cmd/server
# → http://localhost:8080/api/v1/expenses

# Supabase で実行
export DATABASE_URL="postgresql://..."
go run ./cmd/server
```

## 重要な原則

| 原則 | 意味 |
|-----|------|
| **DDI** | 高位層が低位層に依存。ただし Domain は依存しない |
| **値オブジェクト** | 金額、ID は単なる型ではなく不変な値オブジェクト |
| **テスト優先** | 実装前にテストを書く（Red-Green-Refactor） |
| **ポート・アダプタ** | Domain は interface定義、Infrastructure は実装 |
| **注入** | DB、時刻、APIは inject、ハードコードしない |

---

詳細は [README.md](README.md) を参照。
