# go-trending-trio

Three small, original Go projects — one per theme from this week's GitHub Go
trending list. A Go workspace (`go.work`) with one module each.

| Project | Theme | What it does |
| --- | --- | --- |
| [`llmchat`](llmchat) | AI agents & LLM tooling | Terminal chat client for any OpenAI-compatible API (OpenAI, Ollama, LocalAI) |
| [`secretscan`](secretscan) | Security / pentest | Scans a directory for leaked secrets (keys, tokens, private keys); CI-gate friendly |
| [`miniproxy`](miniproxy) | Networking / self-hosting | HTTP reverse proxy / load balancer with active health checks + round-robin |

Inspired by trending repos (alma/ollama, gitleaks/trivy, traefik) — these are
clean-room implementations, not copies.

## Requirements

- Go 1.26+

## Build & test

```bash
# per module
cd llmchat    && go build ./... && go test ./...
cd secretscan && go build ./... && go test ./...
cd miniproxy  && go build ./... && go test ./...
```

## llmchat

```bash
cd llmchat
# REPL against a local Ollama model
go run . -model llama3.2 -base http://localhost:11434/v1
# one-shot against OpenAI
LLM_API_KEY=sk-... go run . -base https://api.openai.com/v1 -model gpt-4o-mini -p "Say hi"
```

Env: `LLM_BASE_URL`, `LLM_MODEL`, `LLM_API_KEY`.

## secretscan

```bash
cd secretscan
go run . path/to/repo          # human output, exits 1 if secrets found
go run . -json path/to/repo    # JSON output
```

Detects AWS keys, GitHub/Slack/Google tokens, private keys, JWTs, and generic
`password/secret/token = "..."` assignments. Matches are redacted in output.
Skips `.git`, `node_modules`, `vendor`, etc. Non-zero exit on findings → drop it
into CI as a pre-merge gate.

## miniproxy

```bash
cd miniproxy
go run . -addr :8080 -backends http://localhost:9001,http://localhost:9002 \
         -health-path /healthz -health-interval 5s
```

- Round-robins across healthy backends.
- Active health checks mark backends up/down; unhealthy ones are skipped.
- `GET /_miniproxy/health` reports proxy readiness (503 if no healthy backend).

## License

MIT
