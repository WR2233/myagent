# データベースセットアップガイド

Supabase (PostgreSQL) を使用したデータベース構築ガイド。クリーンアーキテクチャの原則に従い、ドメイン層のエンティティ・バリューオブジェクトに対応したスキーマを実装。

## 🏗️ アーキテクチャマッピング

Domain層のモデル ↔ Database スキーマ

```
Domain Layer                    Database Schema
─────────────────────────────────────────────────────

Expense (aggregate)         →   expenses table
├─ ExpenseID                →   id (UUID)
├─ Money value object       →   amount_cents (BIGINT)
│  ├─ amountCents          →   amount_cents (セント単位)
│  └─ currency             →   currency (VARCHAR(3))
├─ Category value object    →   category (ENUM)
├─ description             →   description (TEXT)
└─ recordedAt              →   recorded_at (TIMESTAMP)
```

### なぜセント（整数）か？

```go
// Domain: Money value object
money, _ := valueobject.NewMoney(1500, "JPY")
// 1500 = 1,500 JPY = 15.00 USD（セント単位）

// Database: BIGINT で格納（浮動小数点誤差回避）
amount_cents BIGINT NOT NULL CONSTRAINT amount_cents_positive CHECK (amount_cents > 0)
```

**メリット:**
- 浮動小数点誤差なし（金融計算の必須）
- Domain値オブジェクトと DB スキーマが一致
- SQL で BIGINT により 64-bit 整数の完全性

### なぜ ENUM 型か？

```go
// Domain: Category value object
type CategoryType string
const (
    CategoryFood          = "food"
    CategoryTransport     = "transport"
    // ...
)

// Database: ENUM で制約実装
CREATE TYPE expense_category AS ENUM ('food', 'transport', ...)
```

**メリット:**
- 無効なカテゴリが DB に入力されない
- Domain と Database の制約が一致
- 型安全性が向上

## 📋 前提条件

### 1. Supabase アカウント

```bash
# Supabase にサインアップ
https://supabase.com

# プロジェクト作成
- Organization: Create a new organization
- Project name: kakeibo-dev
- Database password: (strong password)
- Region: Asia Northeast 1 (Tokyo)
```

### 2. 接続情報を取得

```bash
# Supabase Dashboard
Settings → Database → Connection Pooling

# 接続文字列をコピー
postgresql://postgres.xxxxx:password@db.xxxxx.supabase.co:5432/postgres
```

### 3. ローカル環境変数設定

```bash
# backend/.env （gitignore で外す）
export DATABASE_URL="postgresql://postgres.xxxxx:password@db.xxxxx.supabase.co:5432/postgres"

# または
cat > backend/.env.local << EOF
DATABASE_URL=postgresql://...
EOF
```

## 🚀 セットアップ手順

### オプション A: Supabase Dashboard（初心者向け）

**1. SQL Editor で migration を実行**

```bash
# Supabase Dashboard → SQL Editor
# 「New Query」をクリック
# 以下のファイル内容をコピペ：
cat backend/migrations/001_create_expenses_table.sql
```

コピーして実行 → 成功確認

**2. サンプルデータ投入**

```bash
# SQL Editor で新規クエリ
# 以下のファイル内容をコピペ：
cat backend/scripts/seed.sql
```

実行 → 10件のサンプルレコード確認

### オプション B: Supabase CLI（推奨・スクリプト化可能）

```bash
# 1. Supabase CLI インストール
npm install -g supabase

# 2. ログイン
supabase login
# → ブラウザで認証 → Supabase アクセストークン入力

# 3. リンク
cd backend
supabase link --project-ref xxxxx
# xxxxx = Supabase Dashboard の Project Settings → Reference ID

# 4. マイグレーション適用
supabase db push
# → migrations/001_create_expenses_table.sql が自動実行

# 5. サンプルデータ投入
supabase db execute -f scripts/seed.sql
```

### オプション C: psql（ダイレクト接続）

```bash
# 1. psql インストール
brew install postgresql  # macOS
# または
sudo apt-get install postgresql-client  # Ubuntu

# 2. 接続して実行
psql "postgresql://postgres.xxxxx:password@db.xxxxx.supabase.co:5432/postgres" << EOF
$(cat migrations/001_create_expenses_table.sql)
$(cat scripts/seed.sql)
EOF
```

## ✅ セットアップ確認

### テーブル・カラム確認

```sql
-- Supabase Dashboard → SQL Editor で実行
SELECT
  table_name,
  column_name,
  data_type,
  is_nullable,
  column_default
FROM information_schema.columns
WHERE table_name = 'expenses'
ORDER BY ordinal_position;
```

**期待される出力:**

| table_name | column_name | data_type | is_nullable | column_default |
|-----------|-----------|---------|-----------|--------|
| expenses | id | uuid | NO | gen_random_uuid() |
| expenses | amount_cents | bigint | NO | |
| expenses | currency | character varying | NO | 'JPY'::character varying |
| expenses | category | expense_category | NO | |
| expenses | description | text | YES | |
| expenses | recorded_at | timestamp with time zone | NO | |

### データ確認

```sql
-- データ投入確認
SELECT COUNT(*) as total_records FROM expenses;
-- 期待: 10

-- 最新の transaction
SELECT * FROM expenses ORDER BY recorded_at DESC LIMIT 1;
```

### インデックス確認

```sql
SELECT indexname, indexdef FROM pg_indexes WHERE tablename = 'expenses';
```

**期待:**
- `idx_expenses_recorded_at` — 日付範囲検索用
- `idx_expenses_category` — カテゴリフィルタ用
- `idx_expenses_recorded_at_category` — 複合検索用

### RLS ポリシー確認

```sql
SELECT * FROM pg_policies WHERE tablename = 'expenses';
```

**期待: 4 件のポリシー**
- SELECT: Authenticated users can view expenses
- INSERT: Authenticated users can insert expenses
- UPDATE: Authenticated users can update expenses
- DELETE: Authenticated users can delete expenses

## 🔗 Go バックエンド接続

### 環境変数設定

```bash
cd backend

# 1. 接続文字列を .env に設定
export DATABASE_URL="postgresql://..."

# または
echo "DATABASE_URL=postgresql://..." > .env.local
```

### テスト実行

```bash
# インメモリ（DB不要）
export USE_INMEMORY=true
make test-unit
# ✓ All tests pass

# Supabase 接続テスト
unset USE_INMEMORY
export DATABASE_URL="postgresql://..."
go run ./cmd/server

# → http://localhost:8080/api/v1/expenses
# POST: 新規支出記録
# GET: 支出一覧取得
```

### API テスト

```bash
# 1. サーバー起動
go run ./cmd/server &

# 2. 支出追加
curl -X POST http://localhost:8080/api/v1/expenses \
  -H "Content-Type: application/json" \
  -d '{
    "amount_cents": 1500,
    "currency": "JPY",
    "category": "food",
    "description": "Lunch"
  }'

# 3. 支出一覧取得
curl http://localhost:8080/api/v1/expenses

# 4. サーバー停止
pkill -f "go run"
```

## 🛡️ セキュリティ設定

### 1. Database Password（変更推奨）

```bash
# Supabase Dashboard
Settings → Database → Database Password → Reset Password
```

新しいパスワード → `DATABASE_URL` に反映

### 2. Network Restrictions（本番向け）

```bash
# Supabase Dashboard
Settings → Network → IP Whitelist
→ Cloud Run IP を追加（デプロイ時）
```

### 3. RLS Policies（デフォルト有効）

```sql
-- ユーザー認証追加時（将来）
ALTER TABLE expenses
ADD COLUMN user_id UUID NOT NULL REFERENCES auth.users(id);

-- ポリシー更新
DROP POLICY "Authenticated users can view expenses" ON expenses;

CREATE POLICY "Users see own expenses" ON expenses
  FOR SELECT
  TO authenticated
  USING (auth.uid() = user_id);
```

## 📊 監視・メンテナンス

### ストレージ確認

```sql
-- テーブルサイズ
SELECT
  schemaname,
  tablename,
  pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables
WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;
```

### クエリパフォーマンス

```sql
-- 遅いクエリ検出
SELECT
  query,
  calls,
  mean_exec_time,
  total_exec_time
FROM pg_stat_statements
ORDER BY mean_exec_time DESC
LIMIT 10;
```

### バックアップ

```bash
# Supabase は日次自動バックアップ
# Settings → Backups → Point-in-time recovery (30日)

# 手動バックアップ
pg_dump "postgresql://..." > backup_$(date +%Y%m%d).sql
```

## 🔄 マイグレーション（将来）

### ユーザー認証追加時

```sql
-- 002_add_user_id.sql
ALTER TABLE expenses
ADD COLUMN user_id UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE;

CREATE INDEX idx_expenses_user_id ON expenses(user_id);

-- RLS ポリシー厳格化
ALTER POLICY "Authenticated users can view expenses" ON expenses
  USING (auth.uid() = user_id);
```

実行:

```bash
supabase db push  # 自動で適用
```

## ⚠️ トラブルシューティング

### 接続エラー: "connection refused"

```bash
# 1. 接続文字列確認
echo $DATABASE_URL

# 2. パスワード確認
# Supabase Dashboard → Settings → Database → View connection pooler

# 3. ファイアウォール確認
# Cloud Run IP を Supabase IP Whitelist に追加
```

### "permission denied" エラー

```sql
-- RLS ポリシー確認
SELECT * FROM pg_policies WHERE tablename = 'expenses';

-- ローカル開発では RLS 無効化（非推奨）
ALTER TABLE expenses DISABLE ROW LEVEL SECURITY;
```

### "duplicate key value" エラー

```bash
# サンプルデータ重複
# seed.sql を再実行前に DELETE FROM expenses を実行
```

## 📚 参考資料

- [Supabase Docs](https://supabase.com/docs)
- [PostgreSQL ENUM Types](https://www.postgresql.org/docs/current/datatype-enum.html)
- [Row-Level Security](https://supabase.com/docs/guides/auth/row-level-security)
- [Database Migrations](backend/migrations/README.md)

---

セットアップ完了後、`make test-unit` で動作確認してください！
