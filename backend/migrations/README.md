# Database Migrations

マイグレーション管理ガイド。クリーンアーキテクチャの原則に従い、ドメイン層のモデルに対応したスキーマ設計。

## 命名規則

```
NNN_description.sql

NNN: マイグレーション番号（001, 002, ...）
description: 変更内容（create_expenses_table, add_user_id, など）
```

例：
- `001_create_expenses_table.sql` — Expense集約ルート用テーブル作成
- `002_add_user_id.sql` — 将来：ユーザー認証追加時のカラム追加
- `003_create_categories_table.sql` — 将来：カテゴリマスタテーブル

## 現在のマイグレーション

### 001_create_expenses_table.sql

**対応するドメインモデル:**

| スキーマ | ドメイン層 | 説明 |
|---------|---------|------|
| `id` | ExpenseID value object | UUID, PRIMARY KEY |
| `amount_cents` | Money value object | 金額（整数、浮動小数点回避） |
| `currency` | Money value object | 通貨コード（ISO 4217） |
| `category` | Category value object | ENUM型（型安全性） |
| `description` | Expense.description | 説明文 |
| `recorded_at` | Expense.recordedAt | トランザクション時刻 |

**制約:**

- `amount_cents > 0` — Domain: ErrZeroAmount 対応
- `currency ~ '^[A-Z]{3}$'` — ISO 4217準拠
- `recorded_at NOT NULL` — Domain: ErrInvalidRecordedAt 対応

**インデックス:**

- `idx_expenses_recorded_at` — 日付範囲検索（List usecase）
- `idx_expenses_category` — カテゴリフィルタ
- `idx_expenses_recorded_at_category` — 複合検索（日付+カテゴリ）

**セキュリティ:**

- RLS (Row-Level Security) 有効化
- Authenticated ユーザーのみアクセス可能
- 将来：user_id 追加時に行ベースセキュリティ実装

## Supabase での実行方法

### オプション 1: Supabase Dashboard（UI）

1. https://app.supabase.com にログイン
2. プロジェクト選択
3. "SQL Editor" タブ
4. ファイルを開く → `migrations/001_create_expenses_table.sql`
5. "Run" をクリック

### オプション 2: CLI（推奨）

```bash
# Supabase CLI インストール
npm install -g supabase

# ログイン
supabase login

# マイグレーション適用
supabase db push

# ローカル環境でテスト
supabase start
supabase db push
```

### オプション 3: psql（直接接続）

```bash
# Supabase から接続文字列を取得
# Settings → Database → Connection string → URI

psql "postgresql://user:password@host:port/database" < migrations/001_create_expenses_table.sql
```

## 将来のマイグレーション例

### 例1: ユーザーサポート追加

```sql
-- 002_add_user_id.sql
ALTER TABLE expenses 
ADD COLUMN user_id UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE;

CREATE INDEX idx_expenses_user_id ON expenses(user_id);

-- RLS ポリシー更新: ユーザー自身の expense のみアクセス可能
DROP POLICY "Authenticated users can view expenses" ON expenses;

CREATE POLICY "Users can view own expenses" ON expenses
  FOR SELECT
  TO authenticated
  USING (auth.uid() = user_id);
```

### 例2: タグ機能追加

```sql
-- 003_add_tags_support.sql
CREATE TABLE tags (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(50) NOT NULL UNIQUE,
  color VARCHAR(7),
  user_id UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE expense_tags (
  expense_id UUID NOT NULL REFERENCES expenses(id) ON DELETE CASCADE,
  tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
  PRIMARY KEY (expense_id, tag_id)
);
```

## マイグレーション戦略

### 設計原則

1. **可逆性**: ロールバック可能な設計
2. **段階的**: 破壊的変更は段階的に
3. **テスト**: ローカルで検証してから本番へ
4. **ドキュメント**: SQL に COMMENT でモデルの対応を記録

### ベストプラクティス

```sql
-- ✓ Good
BEGIN;  -- トランザクション内で実行
ALTER TABLE expenses ADD COLUMN new_field ...;
COMMIT;

-- ✗ Bad
-- 複数の無関係な変更を1つの migration に
-- 破壊的変更を段階的でなく一度に

-- ✓ Good: ロールバック可能
CREATE TABLE ... ;

-- ✗ Bad: ロールバック不可
DELETE FROM expenses;
```

## チェックリスト

新しい migration を作成する際:

- [ ] ドメイン層との対応を COMMENT で明記
- [ ] 制約（CHECK, NOT NULL, FOREIGN KEY）を適切に設定
- [ ] インデックスを usecase の検索パターンに基づいて作成
- [ ] RLS ポリシーでセキュリティを確保
- [ ] ローカル環境で `supabase start && supabase db push` でテスト
- [ ] ロールバック計画を立てる（万一の本番デプロイ失敗時）
- [ ] migration 番号を序数化（001, 002, 003 ...）
