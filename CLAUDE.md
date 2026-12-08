# CLAUDE.md

<!-- The kit rules live outside this repository; decision records are in docs/decisions/. -->
Shared kit rules: [/opt/devctx-kit/CLAUDE.md](/opt/devctx-kit/CLAUDE.md) (loaded automatically in devctx sessions; not part of this repository).
Live decisions (generated index; open a linked record only when its line matters):
@docs/decisions/INDEX.md

## Project specifics

Glove → Webhook: Go 1.25 web app (module `glove`). Builds word Groups from GloVe
suggestions, scores documents against them, fires webhooks above threshold.

- Build: `go build -o glove_server ./cmd/server` (`CGO_ENABLED=0` works: pure-Go SQLite)
- Test (all / one): `go test ./...` / `go test ./internal/scorer -run TestName`
- Lint and format: `gofmt -l .` (must print nothing), `go vet ./...`; no CI or golangci-lint yet (TODO)
- Run locally: `MODEL_DIR=/path/to/model go run ./cmd/server` → http://localhost:8001
  - Env/flags: `PORT` (8001), `MODEL_DIR` (`./model`, needs `vectors.txt` + `vocab_freq.json`),
    `DB_PATH` (`./groups.db`), `GLOVE_API` (remote suggestion service; prod Cloud Run URL default),
    `-alpha` 0.5, `-workers` 8, `-queue` 256, `-templates ./templates`.
  - The committed `model/` symlinks point at the owner's machine; mount real vectors (ADR-0004).
    Without them the server exits; unit tests do not need them.
- Before tests: nothing (`go mod download` happens automatically).
- Verifying a change: unit tests, then a manual run — suggest a group, score a document,
  check the webhook at webhook.site. Handlers, GloVe API and webhook delivery have no tests.
  Scoring changes need before/after score comparison (ADR-0005).
- Main directories:
  - `cmd/server/` — entry point, flags, model loading
  - `internal/handlers/` — chi routes, htmx handlers, GloVe API client
  - `internal/scorer/` — IDF, centroid, keyword/combined scoring (brittle, ADR-0005)
  - `internal/store/` — SQLite groups/words
  - `internal/webhook/` — best-effort dispatcher (ADR-0002)
  - `internal/word2vec/` — vector loading + tokenizer; save/load & local similarity are dead (ADR-0006)
  - `templates/` — html/template + htmx + Pico CSS (CDN)
  - `implementation.md` — executed plan for removing training code; historical only
