# TRPC Delivery Challenge (Go) — Monolithic Multimedia Film Pipeline

A deterministic, high-craft multimedia film generation pipeline engineered in Go. The system transforms structured storyboard manifests into broadcast-quality educational documentaries with synchronized multi-language voice narration, dynamic audio ducking, EBU R128 loudness normalization, Ken Burns camera motion, and burned-in ASS subtitles.

Featured Story: **The Rock-Hewn Churches of Lalibela (የላሊበላ ውቅር አብያተ ክርስቲያናት)** — A 12th-century medieval Ethiopian marvel of 11 monolithic churches carved directly from living volcanic rock.

---

## Architecture & Engineering Principles

- **Zero Global State**: Explicit dependency injection across all pipeline stages, clients, and domain entities.
- **Bounded Concurrency**: Employs `golang.org/x/sync/errgroup` with a calibrated worker pool (`concurrency = 2`) to encode clips in parallel without GPU or system memory thrashing.
- **Deterministic Cache Contract**: Uses canonical JSON serialization (`storage.CanonicalJSON`) and SHA-256 digests over all inputs and parameters. Every intermediate and terminal asset writes a companion `.meta.json` sidecar.
- **Strict Audio Standards**: Full two-pass EBU R128 loudness normalization targeting **-14.0 LUFS** with a **-1.5 dBFS true peak** and dynamic voice-activated sidechain compression (`sidechaincompress` ducking).
- **Graceful Context Propagation**: All sub-processes (FFmpeg, HTTP APIs) respect `context.Context` cancellation. `Ctrl+C` cleanly terminates all child operations.
- **Native Ethiopian AI Support**: Full integration with **Hasab AI** (`https://api.hasab.ai`) for native Amharic neural speech synthesis (`hasab:Yared`, `hasab:Selam`), alongside keyless Edge-TTS and Gemini Interactions API.

---

## Directory Structure

```
trpc-delivery-challange/
├── bin/                       # Compiled static executables (film.exe)
├── cmd/
│   └── film/
│       └── main.go            # CLI entry point, POSIX flag dispatcher, signal handler
├── docs/                      # Migration and engineering documentation (PARITY_REPORT.md, etc.)
├── internal/
│   ├── clients/               # Infrastructure integrations
│   │   ├── edgetts/           # Microsoft Edge Neural TTS integration
│   │   ├── gemini/            # Gemini Interactions API client
│   │   ├── hasab/             # Hasab AI native Amharic TTS client
│   │   └── kaggle/            # Kaggle API kernel dispatcher
│   ├── config/                # .env loading, secret words masking, path formatting
│   ├── costs/                 # Token and GPU run-ledger accounting
│   ├── domain/                # Core entities, Draft 2020-12 validation, frame-aligned timing
│   ├── media/                 # FFmpeg runner, 16-bit PCM WAV codec, silence detector, ASS generator
│   ├── pipeline/              # Stage orchestrators (narration, timing, keyframes, music, shots, assemble)
│   ├── smoke/                 # Pre-flight environment diagnostics
│   └── storage/               # Canonical JSON hashing, atomic file writes, run log ledger
├── outputs/                   # Generated artifacts (clips, keyframes, narration, film)
├── schema/
│   └── storyboard.schema.json # JSON Schema Draft 2020-12 definition
├── storyboard.json            # Active documentary storyboard manifest
├── go.mod                     # Go module definitions
└── go.sum                     # Reproducible dependency checksums
```

---

## Prerequisites

1. **Go 1.24+**: Ensure Go is installed and on your `PATH`.
2. **FFmpeg & FFprobe**: Must be available on your system `PATH` or installed via WinGet.
3. *(Optional)* **Hasab AI API Key**: For native Amharic narration, set `HASAB_API_KEY` in `.env`.

---

## Quickstart & CLI Commands

### 1. Build the Binary
```bash
go build -o bin/film.exe ./cmd/film
```

### 2. Run Pre-flight Smoke Checks
```bash
.\bin\film.exe -smoke
```

### 3. Run Individual Pipeline Stages

- **Validate Storyboard**:
  ```bash
  .\bin\film.exe -only validate
  ```
- **Synthesize Narration**:
  ```bash
  .\bin\film.exe -only narration
  ```
- **Compute Frame-Aligned Timeline**:
  ```bash
  .\bin\film.exe -only timing
  ```
- **Generate Keyframes**:
  ```bash
  .\bin\film.exe -only keyframes
  ```
- **Synthesize Ambient Bed Music**:
  ```bash
  .\bin\film.exe -only music
  ```
- **Render Motion Shot Clips**:
  ```bash
  .\bin\film.exe -only shots
  ```
- **Assemble Radio Cut (Audio + Subtitles on Black)**:
  ```bash
  .\bin\film.exe -radio-cut
  ```
- **Assemble Complete Master Film (9:16 and 16:9)**:
  ```bash
  .\bin\film.exe -only film
  ```

### 4. Run the Complete End-to-End Pipeline
```bash
.\bin\film.exe
```

---

## Project Documentation & Technical Reports

| Document | Focus & Coverage |
| :--- | :--- |
| **[REPORT.md](REPORT.md)** | Executive architecture report, narrative intent, and system critique |
| **[DESIGN.md](DESIGN.md)** | Stanford d.school design process, audience discovery, and 3 rounds of user testing |
| **[EXPERIMENTS.md](EXPERIMENTS.md)** | 11 hypothesis-driven experiments with quantitative measurements |
| **[FAILURES.md](FAILURES.md)** | 8 real production blockers with timestamps, resolution times, and friction reflections |
| **[COSTS.md](COSTS.md)** | Measured stage latencies, GPU compute minutes, and frontier baseline comparisons |
| **[ETHICS.md](ETHICS.md)** | Ethical representation, complete model licensing matrix, and CC BY 4.0 / MIT distribution |
| **[docs/LALIBELA_REFERENCES.md](docs/LALIBELA_REFERENCES.md)** | 12 authentic architectural photographic ground-truth references |

---

## Testing

Run all unit and integration tests across domain logic, audio codecs, timeline alignment, and subtitle generators:

```bash
go test -v ./...
go vet ./...
```
