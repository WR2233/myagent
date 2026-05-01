# Kakeibo — Go + TypeScript Clean Architecture + TDD

ビジネスロジックと外部依存を疎結合にしたクリーンアーキテクチャ、テスト駆動開発（TDD）を徹底した家計簿アプリケーション。モノレポ構成で Go バックエンド と Next.js フロントエンドを統合。将来的にLLM統合もスムーズ。

## 🚀 クイックスタート

```bash
# ローカル開発（Docker なし）
make dev                          # Backend + Frontend 並列起動

# または
make dev-backend                  # Terminal 1: http://localhost:8080
make dev-frontend                 # Terminal 2: http://localhost:3000

# Docker Compose
make docker-up                    # Full stack local (http://localhost:3000)
make docker-down
```

ブラウザ: http://localhost:3000 → フォーム入力 → リスト更新 ✓

詳細は **[MONOREPO.md](./MONOREPO.md)** を参照。

## プロジェクト構成

```
root/
├── Makefile                 # Root orchestration (make dev, make docker-up)
├── docker-compose.yml       # Local dev: backend + frontend
│
├── backend/                 # Go Clean Architecture + TDD
│   ├── cmd/server/          # DI Composition Root
│   ├── internal/
│   │   ├── domain/          # Entities, Value Objects, Ports
│   │   ├── usecase/         # Business Logic (TDD)
│   │   └── infrastructure/  # Supabase, InMemory adapters
│   ├── pkg/                 # Utilities (Clock abstraction)
│   └── Dockerfile
│
└── frontend/                # Next.js 14 + TypeScript + Tailwind
    ├── src/
    │   ├── types/           # Expense, CreateExpensePayload
    │   ├── lib/api/         # Typed fetch wrapper, API functions
    │   ├── hooks/           # useExpenses, useCreateExpense
    │   ├── components/      # ExpenseForm, ExpenseList, ExpenseItem
    │   └── app/             # Next.js App Router
    └── Dockerfile
```

## アーキテクチャ

### レイヤー構成

```
Presentation  → HTTP Handlers
                    ↓
Usecase       → Business Logic
                    ↓
Domain        → Entities, Value Objects, Ports (Interfaces)
                    ↓
Infrastructure → Supabase, External APIs
```

### 依存方向

- **逆依存の原則**: 上位レイヤーは下位レイヤーに依存。ただしDomain層は依存しない。
- **インターフェース駆動設計**: Domain層がインターフェース（ポート）を定義し、Infrastructure層が実装（アダプタ）する。
- **コンテキスト境界**: `internal/` により外部パッケージからのimportを強制遮断。

## セットアップ

### 前提

- Go 1.22+
- PostgreSQL (Supabase推奨)
- Node.js 18+ (フロントエンド用)

### 1. データベース初期化（Supabase）

詳細は **[SETUP_DB.md](./SETUP_DB.md)** を参照。

```bash
# Supabase Dashboard または CLI で migration 実行
supabase db push  # migrations/001_create_expenses_table.sql

# サンプルデータ投入
psql $DATABASE_URL < backend/scripts/seed.sql
```

### 2. バックエンド初期化

```bash
cd backend

# Go モジュール確認
go mod tidy

# インメモリDBでローカルテスト（DB不要）
export USE_INMEMORY=true
go run ./cmd/server

# Supabase接続（本番）
export DATABASE_URL="postgresql://user:password@host:port/database"
go run ./cmd/server
```

### テスト & ビルド

```bash
# すべてのテスト（Backend + Frontend）
make test

# Production ビルド
make build

# TypeScript 型チェック
cd frontend && npx tsc --noEmit

# Lint
make lint
```

## TDD ワークフロー

### フェーズ1: Red（失敗するテストを先に書く）

例：`internal/usecase/expense/expense_usecase_test.go` を実装

```go
func TestExpenseUsecase_Create_Success(t *testing.T) {
    mockRepo := new(MockExpenseRepository)
    uc := expenseusecase.NewExpenseUsecase(mockRepo, clk)
    
    mockRepo.On("Save", mock.Anything, mock.MatchedBy(...)).Return(nil)
    
    output, err := uc.Create(ctx, input)
    assert.NoError(t, err)
    mockRepo.AssertExpectations(t)
}
```

このテストは実装前は必ず失敗します（Green phase後にパスします）。

### フェーズ2: Green（最小実装）

`internal/usecase/expense/create_expense.go` で実装

```go
func (u *expenseUsecaseImpl) Create(ctx context.Context, input CreateExpenseInput) (*CreateExpenseOutput, error) {
    amount, err := valueobject.NewMoney(input.AmountCents, input.Currency)
    if err != nil {
        return nil, err
    }
    // ... ビジネスロジック
    return &CreateExpenseOutput{Expense: expense}, nil
}
```

テスト実行: `go test ./internal/usecase/expense -v` → すべてグリーン

### フェーズ3: Refactor

- ログ追加
- エラーハンドリング改善
- テストは常にグリーン

## ファイル構成と役割

### Domain Layer

| ファイル | 役割 |
|---------|------|
| `entity/expense.go` | Expense 集約ルート（不変性・不変式を保証） |
| `valueobject/money.go` | Money 値オブジェクト（負数禁止） |
| `valueobject/expense_id.go` | UUID型安全な ID |
| `valueobject/category.go` | カテゴリ列挙型（型安全性） |
| `repository/expense_repository.go` | ★ ExpenseRepository インターフェース（ポート） |
| `errors/domain_errors.go` | ドメインエラー定義 |

### Usecase Layer

| ファイル | 役割 |
|---------|------|
| `expense/expense_usecase.go` | Usecase インターフェース + Input/Output型 |
| `expense/create_expense.go` | Create/List ユースケース実装 |
| `expense/expense_usecase_test.go` | ★ TDD テスト（最初に書く） |
| `port/ai_analyzer_port.go` | LLM拡張用ポート（将来用） |

### Infrastructure Layer

| ファイル | 役割 |
|---------|------|
| `persistence/supabase/expense_repository.go` | Supabase 実装 |
| `persistence/inmemory/expense_repository.go` | テスト用インメモリ実装 |
| `ai/openai/receipt_analyzer.go` | OpenAI アダプタ（将来） |

### Presentation Layer

| ファイル | 役割 |
|---------|------|
| `handler/expense_handler.go` | HTTP ハンドラ |
| `router/router.go` | ルート定義 |

### 実行層

| ファイル | 役割 |
|---------|------|
| `cmd/server/main.go` | ★ Composition Root（DI 配線） |
| `pkg/clock/clock.go` | Clock 抽象化（テスト可能なtime.Now） |

## DI（依存性注入）の仕組み

### main.go での配線

```go
// Infrastructure
expenseRepo := supabaseinfra.NewSupabaseExpenseRepository(db)
// テスト時: expenseRepo := inmemory.NewInMemoryExpenseRepository()

// Usecase（インターフェース注入）
expenseUC := expenseusecase.NewExpenseUsecase(expenseRepo, clk)

// Handler
expenseHandler := handler.NewExpenseHandler(expenseUC)
```

**メリット**:
- DB実装が変更されても Usecase コードは変わらない
- テスト時はインメモリ、本番時は Supabase に自動切り替え
- LLM統合時も既存コードを変更不要

## LLM 拡張パス

将来的に Receipt 解析・AI 家計相談機能を追加する場合：

1. **Port定義**（既存）: `usecase/port/ai_analyzer_port.go` に `ReceiptAnalyzer` インターフェース
2. **Adapter実装**: `infrastructure/ai/openai/receipt_analyzer.go` で OpenAI 実装
3. **新規Usecase**: `usecase/receipt/analyze_receipt.go` で新規ユースケース
4. **main.go で配線**: `if os.Getenv("AI_ENABLED") == "true" { ... }`

**既存のExpense関連コードは一切変更不要**。

## API Endpoints

### Expenses

| Method | Path | 説明 |
|--------|------|------|
| `POST` | `/api/v1/expenses` | 支出を記録 |
| `GET` | `/api/v1/expenses` | 支出一覧を取得 |

### Request Example

```json
POST /api/v1/expenses
{
  "amount_cents": 1500,
  "currency": "JPY",
  "category": "food",
  "description": "Lunch at ramen shop"
}
```

### Response Example

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "amount_cents": 1500,
  "currency": "JPY",
  "category": "food",
  "description": "Lunch at ramen shop",
  "recorded_at": "2026-05-01T12:00:00Z"
}
```

## 重要な設計パターン

### 1. Value Objects

```go
money, err := valueobject.NewMoney(1500, "JPY")
// 負数は自動検証される
```

**メリット**: 型システムで無効な状態を表現不可にする

### 2. Repository Pattern

Domain層がインターフェースを定義、Infrastructure層が実装。テスト時は Mock に差し替え可能。

### 3. Clock 抽象化

```go
clk := clock.NewRealClock()  // 本番
clk := &fixedClock{t: ...}   // テスト
```

テスト時の時刻を固定でき、フレーキーなテストを回避。

### 4. Error Handling

Domain層で独自エラーを定義し、層間で情報を保持したまま伝播。

```go
if amount.IsZero() {
    return nil, domainerrors.ErrZeroAmount
}
```

## ビルド & デプロイ

### Docker ビルド

```bash
cd backend
docker build -t kakeibo-server:latest .
docker run -e DATABASE_URL=... -p 8080:8080 kakeibo-server:latest
```

### Google Cloud Run へのデプロイ

```bash
docker build -t gcr.io/your-project/kakeibo-server:latest .
docker push gcr.io/your-project/kakeibo-server:latest

gcloud run deploy kakeibo-server \
  --image gcr.io/your-project/kakeibo-server:latest \
  --set-env-vars DATABASE_URL=postgresql://... \
  --region asia-northeast1
```

## 学習リソース

- Clean Architecture: Robert C. Martin 『クリーンアーキテクチャ』
- DDD: Eric Evans 『ドメイン駆動設計』
- TDD: Kent Beck 『テスト駆動開発』

## トラブルシューティング

### テストが `undefined` エラーで失敗

まず `create_expense.go` を実装したことを確認。Red-Green-Refactor サイクルを守る。

### Supabase 接続エラー

```bash
export DATABASE_URL="postgresql://..."
go run ./cmd/server
```

テスト時は `USE_INMEMORY=true` で DB 不要。

### モック生成エラー

```bash
# mockery は開発ツール（CI では不要）
go install github.com/vektra/mockery/v2@latest
```

## ライセンス

MIT
