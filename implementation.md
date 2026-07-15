# Implementation Plan: Remove Vector Model Files & Training Code

## Objective
Remove all vector model files, model training logic, and CLI training tool while **preserving**:
- TF-IDF document scoring (unchanged)
- Similar/dissimilar word selection (`MostSimilar`, `GetSimilarWords`)
- Group CRUD, webhook dispatch, and UI flow
- Word vocabulary lookup and tokenization

---

## Phase 1: Model Restructuring (`internal/word2vec/model.go`)

### 1.1 Modify `Model` struct (keep vectors, remove training)

**Current:**
```go
type Model struct {
    Vocab  *Vocab
    SynIn  [][]float32 // Input weight matrix (vocab_size × vector_size)
    SynOut [][]float32 // Output weight matrix (vocab_size × vector_size)
    Config TrainConfig
}
```

**New:**
```go
type Model struct {
    Vocab  *Vocab
    SynIn  [][]float32 // Input weight matrix (vocab_size × vector_size)
}

// VocabSize returns the number of words in the vocabulary.
func (m *Model) VocabSize() int {
    return len(m.Vocab.Words)
}

// VectorSize returns the dimensionality of the word vectors.
func (m *Model) VectorSize() int {
    if len(m.SynIn) == 0 {
        return 0
    }
    return len(m.SynIn[0])
}
```

### 1.2 Delete functions from `model.go`

Delete these entire functions:
- `NewModel(config TrainConfig) *Model` - training constructor
- `InitWeights()` - training
- `ExtendWeights(oldSize int)` - incremental training
- `CreateAndTrain(sentences [][]string)` - training
- `AddSentences(sentences [][]string)` - incremental training
- `SaveModel(dir string) error` / `saveBinary(dir string) error` - binary saving
- `LoadModel(dir string) (*Model, error)` / `loadBinary(path string) (*Model, error)` - binary loading

### 1.3 Simplify text format loading (keep for import, remove save)

Keep `LoadWord2VecText` and `LoadWord2VecTextWithFreq` **unchanged** — they are used to load precomputed vectors.

**Delete:**
- `SaveWord2VecText(path string) error` — no longer saving
- `saveVocabFreq(path string) error` — no longer saving

### 1.4 Delete `TrainConfig` struct and all training files

Delete `model.go`'s `TrainConfig`:
```go
// REMOVES:
type TrainConfig struct {
    VectorSize   int
    Window       int
    MinCount     int
    Workers      int
    Epochs       int
    Alpha        float32
    MinAlpha     float32
    NegSamples   int
}

func DefaultConfig() TrainConfig { ... }
```

Delete these entirely:
- `cmd/train/main.go` (entire file)
- `internal/word2vec/train.go` (entire file)
- `internal/word2vec/inference_test.go` (if it tests training paths; keep tests for `MostSimilar`/`GetSimilarWords`)
- `model_test.go` (if it tests binary serialization; remove)

---

## Phase 2: Vocabulary Cleanup (`internal/word2vec/vocab.go`)

### 2.1 Modify `Vocab` struct

**Current:**
```go
type Vocab struct {
    Words     []string       // index → word
    Index     map[string]int // word → index
    Frequency map[string]int // word → count
    MinCount  int
}
```

**New (remove MinCount):**
```go
type Vocab struct {
    Words     []string       // index → word
    Index     map[string]int // word → index
    Frequency map[string]int // word → count
}

func NewVocab() *Vocab {
    return &Vocab{
        Index:     make(map[string]int),
        Frequency: make(map[string]int),
    }
}
```

### 2.2 Delete `BuildVocab` and `ExtendVocab` from `vocab.go`

These are only used during training. Delete:
```go
func BuildVocab(sentences [][]string, minCount int) *Vocab { ... }
func (v *Vocab) ExtendVocab(sentences [][]string) { ... }
```

### 2.3 Add factory function for loading a vocab from vectors.txt

Keep this in `model.go` since it's the only way to load vocab+vectors now:
```go
func VocabSize(m *Model) int { return m.Vocab.Size() }
```
(Or just use `len(m.Vocab.Words)` directly in handlers.)

Delete `vocab_test.go` if it tests `BuildVocab`/`BuildVocab`/`ExtendVocab`.

---

## Phase 3: Remove CLI Training Tool

### 3.1 Delete `cmd/train/main.go` entirely

### 3.2 Remove elastic package dependency (only used by training)

Delete entire directory:
```
internal/elastic/
```

### 3.3 Update `go.mod`

Remove:
```
github.com/elastic/go-elasticsearch/v8
github.com/elastic/elastic-transport-go/v8
```

Run:
```bash
go mod tidy
```

---

## Phase 4: Update Server (`cmd/server/main.go`)

### 4.1 Remove `loadModel()` or simplify to just text loading

**Current logic:**
```go
func loadModel(dir string) *word2vec.Model {
    binPath := filepath.Join(dir, "model.bin")
    if _, err := os.Stat(binPath); err == nil {
        m, err := word2vec.LoadModel(dir)
        // ...
    }
    vectors := filepath.Join(dir, "vectors.txt")
    freq := filepath.Join(dir, "vocab_freq.json")
    m, err := word2vec.LoadWord2VecTextWithFreq(vectors, freq)
    // ...
}
```

**New logic:**
```go
func loadModel(dir string) *word2vec.Model {
    vectors := filepath.Join(dir, "vectors.txt")
    freq := filepath.Join(dir, "vocab_freq.json")
    
    if _, err := os.Stat(vectors); os.IsNotExist(err) {
        log.Fatalf("No vectors file found at %s", vectors)
    }
    
    m, err := word2vec.LoadWord2VecTextWithFreq(vectors, freq)
    if err != nil {
        log.Fatalf("loading vectors: %v", err)
    }
    return m
}
```

### 4.2 Update main() startup

Change the log line:
```go
log.Printf("loaded model: vocab=%d dim=%d", model.VocabSize(), model.VectorSize())
```

---

## Phase 5: Update Handlers That Reference Model

### 5.1 `handlers/groups.go` (groupSuggest)

Current uses:
```go
similar := h.model.GetSimilarWords(tokens, nil, 20, true)
```
**Unchanged** — this call remains exactly the same.

### 5.2 `handlers/groups.go` (groupEditForm)

Unchanged — uses `h.store`, not `h.model`.

### 5.3 `handlers/score.go` (score)

Unchanged — scoring logic uses `scorer.ScoreDoc(h.model, h.idf, ...)` which internally uses `MostSimilar`-like operations.

---

## Phase 6: Update Scorer That References Model

### 6.1 `internal/scorer/score.go`

Check `ScoreDoc` — it only reads from `h.model.Vocab` and `h.model.SynIn`. No changes needed to `ScoreDoc`'s logic.

### 6.2 `cmd/server/main.go`

Update:
```go
idf := scorer.BuildIDF(model)
```

Check that `BuildIDF` uses `model.Vocab.Frequency` and `model.Vocab.Words` — no changes needed if it does.

---

## Phase 7: Update Templates

### 7.1 `suggest_words.html`

No changes needed — it's purely a HTML table rendering `{{.Suggestions}}` which comes from `GetSimilarWords`.

### 7.2 `group_edit.html`, `group_form.html`

No changes needed — they don't reference model vectors or similarity scores directly (those come from the handler).

### 7.3 `score_results.html`

No changes needed — scoring uses TF-IDF + centroid cosine (vectors are used in `scorer/scorer.go` but not in templates).

---

## Phase 8: Delete Files Summary

| File | Action |
|------|--------|
| `cmd/train/main.go` | **DELETE** |
| `internal/elastic/` (entire dir) | **DELETE** |
| `model_test.go` | **DELETE** (tests binary serialization) |
| `internal/word2vec/train.go` | **DELETE** |
| `model.bin`, `vectors.txt`, `vocab_freq.json` | **DELETE** (remove from storage) |
| `go.sum` entries for elasticsearch | **PRUNE** (run `go mod tidy`) |
| `Makefile` (if exists) | Update if it references `train` target |

---

## Phase 9: Code Changes Checklist

### `internal/word2vec/model.go`
- [ ] Remove `TrainConfig` struct
- [ ] Remove `NewModel()`
- [ ] Remove `InitWeights()`
- [ ] Remove `ExtendWeights()`
- [ ] Remove `CreateAndTrain()`
- [ ] Remove `AddSentences()`
- [ ] Remove `SaveModel()`
- [ ] Remove `saveBinary()`
- [ ] Remove `LoadModel()`
- [ ] Remove `loadBinary()`
- [ ] Remove `SaveWord2VecText()`
- [ ] Remove `saveVocabFreq()`
- [ ] Keep `LoadWord2VecText()`
- [ ] Keep `LoadWord2VecTextWithFreq()`
- [ ] Add `VocabSize()` method
- [ ] Add `VectorSize()` method

### `internal/word2vec/vocab.go`
- [ ] Remove `MinCount` field from `Vocab`
- [ ] Remove parameter from `NewVocab()`
- [ ] Remove `BuildVocab()`
- [ ] Remove `ExtendVocab()`
- [ ] Keep `Size()`
- [ ] Keep `Contains()`

### `internal/word2vec/inference.go`
- [ ] **NO CHANGES** — `MostSimilar`, `GetSimilarWords`, `WordScore` all stay

### `internal/word2vec/tokenizer.go`
- [ ] **NO CHANGES** — `Tokenize` stays

### `cmd/server/main.go`
- [ ] Update `loadModel()` to only use text format
- [ ] Update log line for `VocabSize()` / `VectorSize()`

### `go.mod`
- [ ] Remove `github.com/elastic/go-elasticsearch/v8`
- [ ] Remove `github.com/elastic/elastic-transport-go/v8`
- [ ] Run `go mod tidy`

### `handlers/` & `scorer/` & `webhook/`
- [ ] **NO CHANGES** — interfaces unchanged

---

## Phase 10: Manual Steps

1. **Delete model files from storage:**
   ```bash
   rm -f model.bin vectors.txt vocab_freq.json
   rm -rf internal/elastic/
   ```

2. **Delete training files:**
   ```bash
   rm cmd/train/main.go
   rm internal/word2vec/train.go
   rm internal/word2vec/model_test.go  # if tests model serialization
   ```

3. **Apply code changes from Phase 9**

4. **Update `go.mod`:**
   ```bash
   go mod edit -droprequire=github.com/elastic/go-elasticsearch/v8
   go mod edit -droprequire=github.com/elastic/elastic-transport-go/v8
   go mod tidy
   ```

5. **Run tests:**
   ```bash
   go test ./...
   ```

6. **Build and verify:**
   ```bash
   go build ./...
   ```

---

## Final File Layout After Changes

```
glove_to_webhook/
├── cmd/
│   └── server/
│       └── main.go          ← simplified loadModel()
├── internal/
│   ├── handlers/            ← unchanged
│   ├── scorer/              ← unchanged (TF-IDF + centroid preserved)
│   ├── store/               ← unchanged
│   ├── webhook/             ← unchanged
│   └── word2vec/
│       ├── inference.go     ← keep (MostSimilar, GetSimilarWords)
│       ├── inference_test.go ← keep (tests similarity functions)
│       ├── model.go         ← restructured (no TrainConfig, no training)
│       ├── tokenizer.go     ← keep
│       └── vocab.go         ← restructured (no MinCount, no Build/Extend)
├── templates/               ← unchanged
├── model/                   ← only vectors.txt + vocab_freq.json remain
│   ├── vectors.txt
│   └── vocab_freq.json
└── go.mod                   ← cleaned up
```

---

## Verification Criteria

- [ ] `go build` succeeds without elasticsearch dependencies
- [ ] `go test ./...` passes (similarity and tokenization tests)
- [ ] Server starts successfully with `vectors.txt` + `vocab_freq.json`
- [ ] `/groups/suggest` endpoint works (uses `GetSimilarWords`)
- [ ] `/score` endpoint works (TF-IDF + centroid scoring works)
- [ ] Group CRUD works
- [ ] Webhook dispatch works
- [ ] All model.bin / training binary references are removed
