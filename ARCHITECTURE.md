# Architecture — The Lion's Share (Go)

## Overview & Philosophy

The system is designed around a single immutable contract: `storyboard.json`. 

Every pipeline stage is a decoupled Go package that reads structured artifacts from `outputs/` and writes its own validated results. Stages never call peer stages directly to fetch data; they communicate strictly through verified disk artifacts and deterministic cache hashes.

```
storyboard.json
      │ validate (JSON Schema Draft 2020-12 + Domain Invariants)
      ├──► narration ──► timing ──────────────┐
      │    one WAV per shot    cut to the voice │
      ├──► keyframes ──► video (optional) ──► shots ──► film
      │    references first,   motion conformed   bounded   9:16 and 16:9 masters,
      │    then one image per  to shot timeline   workers   burned-in subtitles,
      │    shot per ratio      (concurrency=2)    (2x)      EBU R128 -14 LUFS sound
      └──► music ───────────────────────────────────────┘
           harmonic bed or score
```

The pipeline dispatcher (`internal/pipeline/runner.go`) orchestrates the directed acyclic graph (DAG) in strict execution order.

---

## The Contract & Invariant Gates

1. **Schema Validation**: `internal/domain/validation.go` compiles `schema/storyboard.schema.json` via `github.com/santhosh-tekuri/jsonschema/v6` (Draft 2020-12).
2. **Semantic Invariants**:
   - Shot IDs are strictly unique, contiguous, and sequentially ordered.
   - Every character referenced in a shot must exist in the root `characters` catalog.
   - Every music cue must point to a declared shot ID.
   - Both `9:16` and `16:9` delivery formats must be defined with valid pixel resolutions.
   - Total planned runtime must fall between **60 and 90 seconds** including the end card.
   - Every shot must contain a justified dramatic `reason`.

---

## Package Mapping & Responsibilities

| Stage / Component | Go Package | Primary Responsibilities |
| :--- | :--- | :--- |
| **CLI & Dispatcher** | `cmd/film/main.go`, `internal/pipeline/runner.go` | Flag parsing, OS signal cancellation (`SIGINT`/`SIGTERM`), stage dispatching |
| **Validation** | `internal/domain/validation.go` | Draft 2020-12 schema validation & semantic invariant enforcement |
| **Narration** | `internal/pipeline/stage_narration.go` | Audio generation via **Hasab AI** (`hasab:Yared`), Edge-TTS, or Gemini Interactions TTS |
| **Audio Codecs & Split** | `internal/media/wav.go`, `internal/media/split.go` | 16-bit PCM encode/decode, 20ms sliding window silence detector, 2D DP pause alignment |
| **Timeline Calculation** | `internal/domain/timeline.go` | Contiguous, 24 FPS frame-aligned cuts with lead/tail margins and voice tempo scaling |
| **Keyframes** | `internal/pipeline/stage_keyframes.go` | Character reference portraits and 9:16 / 16:9 keyframe generation |
| **Music Synthesis** | `internal/pipeline/stage_music.go` | Deterministic D-major harmonic ambient bed via FFmpeg `aevalsrc` |
| **Shot Rendering** | `internal/pipeline/stage_shots.go` | Ken Burns camera motion (`zoompan` with 2x oversampling) with bounded concurrency (`errgroup`, limit 2) |
| **Film Assembly** | `internal/pipeline/stage_assemble.go` | Premix, two-pass EBU R128 loudness normalization to **-14.0 LUFS**, voice sidechain ducking, ASS subtitle burn-in |
| **Subtitles** | `internal/media/subtitles.go` | Resolution-aware word wrapping, ASS v4.00+ script generation (18% bottom margin on vertical, 10% on widescreen) |
| **Storage & Cache** | `internal/storage/` | Canonical JSON serialization, SHA-256 cache key hashing, atomic writes (`.tmp` -> final), run ledger (`runs.jsonl`) |
| **Cost Accounting** | `internal/costs/costs.go` | Aggregates model token usage and GPU minutes into `COSTS.md` |

---

## Caching & Atomicity

Every artifact is written atomically:
1. Data is written to a temporary sibling file (`<name>.tmp.<ext>`).
2. The file is atomically renamed to its permanent target.
3. A companion sidecar `<name>.<ext>.meta.json` is saved containing the SHA-256 hash, execution timestamp, and stage parameters.

Re-running the pipeline with unchanged inputs skips computation instantaneously via `cache hit`.
