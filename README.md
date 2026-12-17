# Telegram Channel Watcher — Go

[![CI](https://github.com/andy-takker/telegram_channel_watcher_go/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/andy-takker/telegram_channel_watcher_go/actions/workflows/ci.yml)

This small Go service monitors a public Telegram channel and forwards matching posts to a chat through the Telegram Bot API. It supports keyword filtering and an optional file-backed checkpoint for restarts. A failed batch may be retried, so duplicate notifications are possible.

## How it works

1. Every `APP_POLL_SECONDS` the service fetches the public web preview `https://t.me/s/<channel>` and parses posts from the HTML.
2. Posts with an ID greater than the stored `last_seen_id` that contain `APP_KEYWORD` (case-insensitive substring) form a batch.
3. Each post in the batch is sent to `APP_CHAT_ID` via `sendMessage`. After the whole batch is delivered, `last_seen_id` is set to the ID of the last sent post.
4. The checkpoint is kept in memory, or in a JSON file when `APP_STATE_FILE` is set (written atomically via a temp file and rename).

No official Telegram client API (MTProto) access is needed; only a bot token.

## Configuration

| Variable               | Required | Default | Description                                                                    |
| ---------------------- | -------- | ------- | ------------------------------------------------------------------------------ |
| `APP_BOT_TOKEN`        | yes      | –       | Bot token (`123456:ABC...`)                                                    |
| `APP_CHAT_ID`          | yes      | –       | Chat or channel ID to send notifications to                                    |
| `APP_CHANNEL_USERNAME` | yes      | –       | Public channel username, with or without `@`                                   |
| `APP_KEYWORD`          | yes      | –       | Keyword to match in post text (case-insensitive)                               |
| `APP_POLL_SECONDS`     | no       | `5`     | Polling interval in seconds                                                    |
| `APP_STATE_FILE`       | no       | –       | Path to a JSON file with `last_seen_id`. If unset, the position is kept in memory and lost on restart |

The service exits on start if a required variable is missing.

## Running

Locally (Go 1.24+):

```bash
export APP_BOT_TOKEN="123456:ABC..."
export APP_CHAT_ID="123456789"
export APP_CHANNEL_USERNAME="mychannel"
export APP_KEYWORD="release"
export APP_STATE_FILE="./last_seen.json"

go run ./cmd/poller
```

Docker — mount a volume **and** point `APP_STATE_FILE` into it, otherwise the checkpoint stays in memory:

```bash
docker build -t telegram-channel-watcher .

docker run --rm \
  -e APP_BOT_TOKEN="123456:ABC..." \
  -e APP_CHAT_ID="123456789" \
  -e APP_CHANNEL_USERNAME="mychannel" \
  -e APP_KEYWORD="release" \
  -e APP_STATE_FILE=/data/last_seen.json \
  -v "$(pwd)/data:/data" \
  telegram-channel-watcher
```

## Development

```bash
make vet     # go vet ./...
make test    # go test -v -race -cover ./...
make run     # go run ./cmd/poller
make build   # binary in ./bin/poller
```

Tests use the standard `testing` package and do not touch the network. They cover keyword filtering, restoring the position from the state file after a restart, a send failure in the middle of a batch, and HTML parsing.

## Limitations

- **At-least-once delivery.** The checkpoint is saved only after the whole batch is sent. If a send fails mid-batch, the next tick re-sends the posts that were already delivered, so duplicates are possible. Posts are never skipped because of a failed send.
- Errors writing the state file are not reported; the in-memory position keeps advancing.
- Only posts visible on the `t.me/s/<channel>` page are seen. If more new posts appear between polls than the page shows, the older ones are missed.
- Post text is truncated to 600 characters.
- Scraping depends on Telegram's public HTML markup and breaks if it changes.

## Project structure

```
cmd/poller/            entrypoint, wiring
internal/app/          polling loop, filtering, batching
internal/config/       environment configuration
internal/domain/       entities and interfaces (Scraper, Notifier, State)
internal/infra/
  scraper/             fetch and parse t.me/s/<channel>
  notifier/            Telegram Bot API client
  state/               in-memory and JSON-file checkpoint
internal/logx/         logging setup
pkg/httputil/          preconfigured http.Client
```

## License

[MIT](LICENSE)
