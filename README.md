# notion-remover

Notionデータベースから完了済みタスクを自動削除するツール。

## 機能

- 「完了」ステータスかつ1週間以上編集されていないタスクを検索・削除
- `DELETE_ALL=true` 設定時は、編集日時に関係なく全ての完了タスクを削除

## 必要な環境変数

| 変数名 | 説明 | 必須 |
|--------|------|------|
| `NOTION_INTEGRATION_KEY` | Notion Integration のAPIキー | Yes |
| `NOTION_DATABASE_ID` | 対象データベースのID | Yes |
| `DELETE_ALL` | `true`にすると全ての完了タスクを削除（デフォルト: false） | No |

## セットアップ

### Docker Compose

1. `.env`ファイルを作成

```
NOTION_INTEGRATION_KEY=secret_xxxxx
NOTION_DATABASE_ID=xxxxx
DELETE_ALL=false
```

2. 起動

```bash
docker compose up -d --build
```

3. ログ確認

```bash
docker compose logs -f scheduler
```

### Kubernetes (kind)

1. kindクラスタにイメージをロード

```bash
make load
```

2. Secretを作成

```bash
kubectl create secret generic notion-secrets \
  --from-literal=NOTION_INTEGRATION_KEY=secret_xxxxx \
  --from-literal=NOTION_DATABASE_ID=xxxxx
```

3. CronJobをデプロイ

```bash
kubectl apply -f k8s/cronjob.yaml
```

4. ジョブの確認

```bash
kubectl get cronjobs
kubectl get jobs
kubectl get pods
```

## Makefile コマンド

| コマンド | 説明 |
|----------|------|
| `make build` | Dockerイメージをビルド |
| `make load` | ビルドしてkindクラスタにイメージをロード |
| `make run` | Docker Composeで起動 |
| `make clean` | コンテナ停止とイメージ削除 |

## スケジュール設定

### Docker Compose (ofelia)

`docker-compose.yml`の`ofelia.job-exec.notion-remover.schedule`で設定。

```yaml
# 毎週日曜9時
ofelia.job-exec.notion-remover.schedule: "0 0 9 * * 0"

# 5分ごと（テスト用）
ofelia.job-exec.notion-remover.schedule: "0 */5 * * * *"
```

形式: `秒 分 時 日 月 曜日`

### Kubernetes CronJob

`k8s/cronjob.yaml`の`spec.schedule`で設定。

```yaml
# 5分ごと（テスト用）
schedule: "*/5 * * * *"

# 毎週日曜9時
schedule: "0 9 * * 0"
```

形式: `分 時 日 月 曜日`（標準cron形式、秒なし）
