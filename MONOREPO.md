# Kakeibo Monorepo — Next.js Frontend + Go Backend

モノレポ構成で TypeScript フロントエンド と Go バックエンドを統合。

## 📁 プロジェクト構造

```
/Users/ryuhei/Codes/PlayGround/MyAgent/
├── backend/                 # Go + Clean Architecture
│   ├── cmd/server/main.go   # Composition Root (DI)
│   ├── internal/            # ビジネスロジック
│   ├── Makefile
│   └── Dockerfile
│
├── frontend/                # Next.js 14 + TypeScript
│   ├── src/
│   │   ├── types/expense.ts         # 全型定義（単一ソース）
│   │   ├── lib/api/                 # API クライアント層
│   │   ├── hooks/                   # useExpenses, useCreateExpense
│   │   ├── components/              # ExpenseForm, ExpenseList, ExpenseItem
│   │   └── app/                     # Next.js App Router
│   ├── Dockerfile
│   └── package.json
│
├── Makefile                 # Root orchestration
├── docker-compose.yml       # Local dev stack
└── .env.example
```

## 🚀 クイックスタート

### ローカル開発（Docker なし）

```bash
# ターミナル1: バックエンド起動 (http://localhost:8080)
make dev-backend
# または USE_INMEMORY=true go run ./cmd/server

# ターミナル2: フロントエンド起動 (http://localhost:3000)
make dev-frontend
# または cd frontend && npm run dev

# または並列起動
make dev
```

ブラウザで http://localhost:3000 を開く → フォーム追加 → リスト更新

### Docker Compose（推奨）

```bash
make docker-up
# または docker compose up --build
```

ブラウザで http://localhost:3000 へ。
- Backend: `http://localhost:8080/api/v1/expenses`
- Frontend: `http://localhost:3000`

停止:
```bash
make docker-down
```

## 🏗️ アーキテクチャ

### バックエンド（既存）
- **Clean Architecture**: Domain → Usecase → Infrastructure → Presentation
- **TDD**: 5 つのテストが実装を駆動
- **DI**: Repository インターフェース注入により、テスト時は InMemory、本番時は Supabase に自動切り替え
- **API**: `POST /api/v1/expenses`, `GET /api/v1/expenses`

### フロントエンド（新規）
- **Next.js 14 App Router**: 最新の React + Server/Client Component 対応
- **Type-Safe API**: `apiFetch<T>` ラッパーで型付きリクエスト/レスポンス
- **Custom Hooks**: `useExpenses` (リスト取得 + refetch), `useCreateExpense` (作成)
- **Presentational Components**: テストしやすいように Props 型定義、ネットワーク呼び出しなし
- **Tailwind CSS**: シンプルで保守性高いスタイリング

### API 接続
- `NEXT_PUBLIC_API_URL` 環境変数で動的に指定（ビルド時に注入）
- CORS: バックエンドの `middleware.CORS()` で既に有効化（変更不要）
- 直接 API 呼び出し（Next.js rewrite なし）

## 📝 API インターフェース

### リクエスト形式

```typescript
// POST /api/v1/expenses
{
  "amount_cents": 1500,    // 整数、セント単位
  "currency": "JPY",       // ISO 4217
  "category": "food",      // food, transport, utility, entertainment, other
  "description": "Ramen"   // オプション
}
```

### レスポンス形式

```typescript
// POST 201 Created
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "amount_cents": 1500,
  "currency": "JPY",
  "category": "food",
  "description": "Ramen",
  "recorded_at": "2026-05-01T12:00:00Z"
}

// GET 200 OK
{
  "expenses": [{ ...Expense }, ...]
}
```

## 🧪 テスト & ビルド

### テスト

```bash
# バックエンド
cd backend && make test

# フロントエンド
cd frontend && npm test

# 両方
make test
```

### ビルド

```bash
# バックエンド バイナリ (bin/server) + フロントエンド (.next/standalone)
make build

# または
cd backend && make build
cd frontend && npm run build
```

### Lint

```bash
# Go + TypeScript
make lint
```

## 🐳 Docker デプロイ

### イメージビルド

```bash
make docker-build
```

### スタック起動

```bash
make docker-up
```

内部動作:
1. Backend コンテナが起動 (port 8080)
2. Healthcheck が 3 回の retry で `/api/v1/expenses` 確認
3. Frontend コンテナが Backend のみに依存して起動 (port 3000)
4. `NEXT_PUBLIC_API_URL=http://localhost:8080` でビルド

## 🔧 環境変数

### Backend

```bash
USE_INMEMORY=true          # テスト用（DB 不要）
DATABASE_URL=postgresql... # Supabase 本番接続
PORT=8080                  # サーバーポート
```

### Frontend

```bash
NEXT_PUBLIC_API_URL=http://localhost:8080  # ビルド時に注入（ブラウザから見える）
```

詳細は `.env.example` を参照。

## 📚 ファイル構成（フロントエンド詳細）

### Types (`src/types/expense.ts`)
```typescript
export type ExpenseCategory = 'food' | 'transport' | 'utility' | 'entertainment' | 'other';
export interface Expense { ... }
export interface CreateExpensePayload { ... }
```

### API Layer (`src/lib/api/`)
```typescript
// client.ts: fetch ラッパー + ApiError 定義
export async function apiFetch<T>(path: string, init?: RequestInit): Promise<T>

// expenses.ts: 型付き API 関数
export function listExpenses(): Promise<ListExpensesResponse>
export function createExpense(payload: CreateExpensePayload): Promise<CreateExpenseResponse>
```

### Hooks (`src/hooks/`)
```typescript
// useExpenses: リスト取得
export function useExpenses() {
  return { expenses, loading, error, refetch }
}

// useCreateExpense: 作成
export function useCreateExpense() {
  return { create, loading, error }
}
```

### Components (`src/components/`)
```typescript
// ExpenseForm: 入力フォーム（onSubmit callback）
interface ExpenseFormProps {
  onSubmit: (payload: CreateExpensePayload) => Promise<void>;
  loading?: boolean;
  error?: Error | null;
}

// ExpenseList: リスト表示
interface ExpenseListProps {
  expenses: Expense[];
  loading?: boolean;
  error?: Error | null;
}

// ExpenseItem: 単一アイテム（カード表示）
interface ExpenseItemProps {
  expense: Expense;
}
```

### Page (`src/app/page.tsx`)
```typescript
// Hooks を合成する唯一の場所
'use client';
const { expenses, ..., refetch } = useExpenses();
const { create, ... } = useCreateExpense();

const handleSubmit = async (payload) => {
  const result = await create(payload);
  if (result) await refetch();  // 成功時のみリスト更新
};
```

## 💡 デザインパターン

### Pure Presentational Components
コンポーネントは `Props` で状態を受け取り、コールバックで親に通知。
テスト時はモック Props を注入可能 → ネットワーク呼び出しなしで unit test。

```typescript
// ✓ Good（テスト可能）
<ExpenseForm onSubmit={mockFn} loading={false} error={null} />

// ✗ Bad（テスト困難）
<ExpenseForm />  // 内部で fetch を呼ぶ
```

### API Error Handling
`ApiError` クラスで HTTP ステータスを捕捉。
Hook 層でエラーをハンドル、Component に `error` prop で渡す。

```typescript
export class ApiError extends Error {
  constructor(public status: number, message: string) { ... }
}
```

### Environment Variable Baking
`NEXT_PUBLIC_API_URL` は Next.js ビルド時にブラウザバンドルに焼き込まれる。
Docker イメージビルド時に ARG で上書き可能。

```dockerfile
ARG NEXT_PUBLIC_API_URL=http://localhost:8080
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL
RUN npm run build
```

## 🔄 Workflow

### 新機能追加フロー

1. **Backend**: TDD で usecase/API を実装
   ```bash
   cd backend
   # Test → Implement → Refactor
   make test-unit
   ```

2. **Frontend**: Type 定義 → Hook → Component
   ```bash
   cd frontend
   # src/types/ → src/lib/api → src/hooks/ → src/components/
   npm test
   ```

3. **統合テスト**: ローカル dev で動作確認
   ```bash
   make dev
   # Browser: http://localhost:3000
   ```

4. **Git Commit**: 両レイヤーの変更を 1 commit に
   ```bash
   git add backend/ frontend/
   git commit -m "Add new feature: ..."
   git push
   ```

## 🚀 将来の拡張

### LLM 統合（AI レシート解析）
- バックエンド: `usecase/port/ai_analyzer_port.go` 既存
- 実装: `infrastructure/ai/openai/receipt_analyzer.go` を追加
- フロント: 新しい Hook + Component を追加（既存コード変更なし）

### マルチテナント対応
- バックエンド: `expenses` テーブルに `user_id` カラム追加
- フロント: `useExpenses` フック パラメータで user_id 指定

## 📊 プロジェクト統計

| 項目 | 値 |
|---|---|
| Backend Language | Go 1.22 |
| Frontend Framework | Next.js 14.2 |
| UI Library | React 18 |
| Styling | Tailwind CSS 3.4 |
| Type Safety | TypeScript 5.3 |
| Testing | Go: testify, Jest |
| Containerization | Docker + Docker Compose |
| VCS | Git (GitHub: WR2233/myagent) |

## 🎯 Next Steps

1. **DB セットアップ**: SETUP_DB.md に従って Supabase 初期化
2. **ローカル開発**: `make dev` で両サーバー起動
3. **API テスト**: `curl` または ブラウザのネットワークタブで確認
4. **デプロイ**: `make docker-up` で本番準備

---

詳細は各レイヤーのドキュメントを参照:
- Backend: `backend/migrations/DOMAIN_MAPPING.md`, `SETUP_DB.md`
- Frontend: このファイル
