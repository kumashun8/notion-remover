# notion-remover

Notionデータベースから完了済みタスクを自動削除するツール。

## 機能

- 「完了」ステータスかつ1週間以上編集されていないタスクを検索
- 該当タスクをアーカイブ（削除）

## 必要な環境変数

| 変数名 | 説明 |
|--------|------|
| `NOTION_INTEGRATION_KEY` | Notion Integration のAPIキー |
| `NOTION_DATABASE_ID` | 対象データベースのID |

## セットアップ

1. `.env`ファイルを作成

```
NOTION_INTEGRATION_KEY=secret_xxxxx
NOTION_DATABASE_ID=xxxxx
```

2. 起動

```bash
docker compose up -d --build
```

## スケジュール設定

`docker-compose.yml`の`ofelia.job-exec.notion-remover.schedule`で設定。

```yaml
# 毎週日曜9時
ofelia.job-exec.notion-remover.schedule: "0 0 9 * * 0"

# 5分ごと（テスト用）
ofelia.job-exec.notion-remover.schedule: "0 */5 * * * *"
```

形式: `秒 分 時 日 月 曜日`

## ログ確認

```bash
docker compose logs -f scheduler
```
