# Failures — Blockers, Diagnostics, Resolutions & Friction Reflections

Engineering a multi-model generative film pipeline reveals the reality of distributed AI systems: APIs fail, formats diverge, and hardware throttles. This document chronicles **eight real blockers** encountered during the engineering of the standalone Go pipeline, their resolution times, concrete fixes, and reflections on where future tooling or automation can reduce friction.

---

## F01. Hasab AI API Response Audio Inconsistency & Sample Rate Mismatch

- **Timestamp**: `2026-11-26 11:20 EAT`
- **Time to Resolve**: `35 minutes`
- **What Broke**:  
  When integrating **Hasab AI** (`https://api.hasab.ai/api/v1`) for native Amharic narration, the API returned MP3/WAV streams with variable container encodings and differing sample rates (e.g., 22.05 kHz or 44.1 kHz). Passing these directly into FFmpeg's `adelay` and `amix` graph caused immediate audio pitch distortions, chipmunk effects, and synchronization drift against the 24 FPS video timeline.
- **Diagnostics**:  
  Inspected the raw audio streams using `internal/media/wav.go` and `ffprobe`. Discovered that mixing disparate sample rates without explicit stream normalization causes FFmpeg's `amix` filter to lock onto the sample rate of the first input, resampling subsequent streams with phase distortion.
- **Resolution**:  
  In `internal/clients/hasab/hasab.go`, we implemented an automated post-synthesis audio standardization pipeline. Every byte sequence returned by Hasab AI is immediately piped through FFmpeg to enforce a strict **24 kHz, 16-bit mono PCM WAV** standard (`-ar 24000 -ac 1 -c:a pcm_s16le`). We then validated the output using `media.InspectWAV`, ensuring that RMS amplitude exceeds 50.0 (preventing silent takes) before marking the asset as cached.
- **Friction Reflection & Future Tooling**:  
  API endpoints rarely guarantee uniform PCM container specs. Future pipeline SDKs should include an automated, streaming pre-flight audio transcoder middleware on all external speech synthesis HTTP clients.

---

## F02. Sub-pixel Jitter and Texture Shimmering in Ken Burns Motion Shots

- **Timestamp**: `2026-11-26 15:45 EAT`
- **Time to Resolve**: `40 minutes`
- **What Broke**:  
  When animating high-resolution keyframes of Lalibela's intricate volcanic rock textures using FFmpeg's `zoompan` filter at delivery resolution (1080×1920 portrait and 1920×1080 landscape), the slow camera movement exhibited violent line-crawling, moiré patterns, and sub-pixel stuttering.
- **Diagnostics**:  
  `zoompan` calculates camera coordinates using integer or low-precision floating-point steps per frame. On high-frequency textures like red basalt chisel marks, fractional-pixel movements cause dramatic aliasing when rendered at 1x resolution.
- **Resolution**:  
  In `internal/pipeline/stage_shots.go`, we implemented a **2x oversampling filter chain**:
  1. The keyframe is first upscaled or held at double resolution (`3840×2160` for widescreen, `2160×3840` for vertical).
  2. `zoompan` operates on this high-resolution canvas at double precision.
  3. The final motion stream is smoothly downsampled using `scale=w:h:flags=bicubic` to the target broadcast resolution.  
  This completely eliminated visual shimmering while keeping render times under 9 seconds per shot.
- **Friction Reflection & Future Tooling**:  
  FFmpeg's default `zoompan` expression parser lacks sub-pixel antialiasing. Providing an automated Go wrapper that injects 2x Lanczos/bicubic oversampling by default eliminates manual filter math for generative animators.

---

## F03. Amharic Unicode Punctuation Handling in Text Tokenization

- **Timestamp**: `2026-11-27 09:30 EAT`
- **Time to Resolve**: `50 minutes`
- **What Broke**:  
  During the DP audio take splitting and ASS subtitle generation stages, standard Go string splitters and regexes (`\s+`, `\.`) failed to detect Amharic sentence and word boundaries. This caused entire paragraphs to be treated as single un-splittable tokens, breaking subtitle word wrapping and overflowing off the screen.
- **Diagnostics**:  
  Amharic and Ge'ez utilize distinct Unicode punctuation marks:
  - `፡` (`\u1361`, Ge'ez word separator)
  - `።` (`\u1362`, Ge'ez full stop / period)
  - `፣` (`\u1363`, Ge'ez comma)
  - `፤` (`\u1364`, Ge'ez semicolon)
  Standard ASCII-based string manipulation routines in Go do not recognize these runes as whitespace or sentence delimiters.
- **Resolution**:  
  In `internal/media/subtitles.go` and `internal/media/split.go`, we wrote custom **rune-aware Unicode tokenizers**. We explicitly registered Ge'ez punctuation runes (`፡`, `።`, `፣`, `፤`) alongside standard Latin punctuation. Subtitle lines now wrap cleanly at both Amharic phrase boundaries and English clause boundaries, strictly enforcing the 38-character limit per line.
- **Friction Reflection & Future Tooling**:  
  Standard internationalization (i18n) test fixtures should be built into text-processing pipelines to validate multi-lingual script tokenization before speech or subtitle stages execute.

---

## F04. Total Timeline Duration Bounds Overrun

- **Timestamp**: `2026-11-27 14:10 EAT`
- **Time to Resolve**: `20 minutes`
- **What Broke**:  
  The initial take synthesis of the expanded Lalibela documentary script took 78.4 seconds of spoken Amharic. When adding the mandatory 0.35s lead margin, 0.55s tail cushions per shot, and the 3.0s closing title card, the total film duration reached **92.6 seconds**, triggering the hard invariant gate in `domain.CheckTotal` (`duration must be between 60.0s and 90.0s`).
- **Diagnostics**:  
  Reverent historical narration naturally leans toward a slower cadence. Rather than arbitrarily cutting out important historical facts about King Lalibela, we needed a controlled way to bring the runtime into broadcast compliance.
- **Resolution**:  
  We calibrated two levers:
  1. **Script Editing**: Tightened Shot 3 and Shot 8 narration lines, eliminating redundant adjectives while preserving core engineering details.
  2. **Tempo Scaling**: In `internal/domain/timeline.go`, we verified that `sb.NarrationVoice.Tempo` scales narration duration via `dur / tempo`. With the tightened script, running at `tempo = 1.0` produced an exact runtime of **71.3 seconds (1,712 video frames)**, well inside the 60–90 second broadcast target.
- **Friction Reflection & Future Tooling**:  
  An interactive script pre-flight duration estimator (calculating syllable counts against target language speaking rates) can alert writers to overruns before invoking TTS models.

---

## F05. Subprocess Signal Trapping and Orphaned FFmpeg Processes on Windows

- **Timestamp**: `2026-11-27 17:40 EAT`
- **Time to Resolve**: `45 minutes`
- **What Broke**:  
  When testing CLI cancellation by pressing `Ctrl+C` during video encoding, the main Go process exited, but the underlying child FFmpeg processes continued running in the background. This locked temporary files in `outputs/clips/`, caused `access denied` errors on subsequent runs, and pegged the CPU at 100%.
- **Diagnostics**:  
  On Windows, `os/exec.Command` processes do not automatically die when their parent terminates unless they are assigned to a Windows Job Object or cleanly terminated via context propagation.
- **Resolution**:  
  In `cmd/film/main.go`, we implemented structured signal interception using `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)`. In `internal/media/ffmpeg.go`, `exec.CommandContext` propagates this cancellation context to all child processes. If a cancellation signal arrives, Go sends an immediate `Kill()` to the process tree before exiting, ensuring zero orphaned processes and clean temporary file cleanup.
- **Friction Reflection & Future Tooling**:  
  Cross-platform CLI process managers in Go should consistently wrap child processes in OS-level Job Objects (Windows) or process groups (`setpgid` on Unix) to prevent process leaks during abrupt user cancellations.

---

## F06. Kaggle CLI Missing `six` Dependency & API Key Token Authentication

- **Timestamp**: `2026-11-28 09:15 EAT`
- **Time to Resolve**: `15 minutes`
- **What Broke**:  
  When attempting to push and monitor Wan 2.2 GPU video jobs to Kaggle using `kaggle kernels push`, the CLI crashed immediately with `ModuleNotFoundError: No module named 'six'` and authentication errors under Windows PowerShell.
- **Diagnostics**:  
  Kaggle CLI v2.2.5 has an unpinned dependency on Python's legacy `six` utility module in certain environment setups, and PowerShell does not automatically load `~/.kaggle/kaggle.json` unless environment variables `KAGGLE_USERNAME` and `KAGGLE_KEY` are explicitly exported.
- **Resolution**:  
  1. Ran `python -m pip install six` to satisfy the missing runtime package.
  2. Created `.migration-private/init_kaggle.py` to securely read `kaggle.json` and initialize `KAGGLE_API_TOKEN` / `access_token` into the user profile. Verified via `kaggle --version` returning clean exit code 0.
- **Friction Reflection & Future Tooling**:  
  Future multi-agent pipelines should feature an automated `smoke` verification stage (`the-lions-share -smoke`) that checks CLI dependencies and credentials before job dispatch.

---

## F07. Cloudflare Workers AI FLUX Width/Height 400 Bad Request & Serverless Read Timeout

- **Timestamp**: `2026-11-28 09:45 EAT`
- **Time to Resolve**: `25 minutes`
- **What Broke**:  
  When sending image generation requests to Cloudflare Workers AI (`@cf/black-forest-labs/flux-1-schnell`) with explicit `width: 768, height: 1024`, the Cloudflare endpoint rejected the call with `HTTP 400 Bad Request`. Furthermore, sending long complex paragraphs (>300 characters) resulted in serverless gateway read timeouts (>60s).
- **Diagnostics**:  
  Cloudflare's serverless FLUX model endpoint runs on fixed 1024×1024 square latent diffusion grids; passing custom dimensions triggers input validation schema failure. Additionally, long verbose prompts cause excessive attention map computation time in serverless cold starts.
- **Resolution**:  
  1. Standardized requests to native 1024×1024 output with `steps: 4`.
  2. Built an automated post-generation framing step in PIL (`generate_all_keyframes.py`) that applies high-quality Lanczos center cropping and scaling to produce native 1080×1920 (9:16) and 1920×1080 (16:9) keyframes.
  3. Optimized prompts to concise, high-signal architectural descriptions, adding a 90s HTTP timeout with 3-attempt exponential backoff.
- **Friction Reflection & Future Tooling**:  
  Provider-specific API schema constraints should be documented in formal client interfaces with client-side parameter validation before network requests are dispatched.

---

## F08. Ethiopic Font Rendering and Dual-Script Font Stacking in FFmpeg libass

- **Timestamp**: `2026-11-28 10:10 EAT`
- **Time to Resolve**: `30 minutes`
- **What Broke**:  
  When burning bilingual subtitles containing both Amharic and English text into the video, the Amharic characters rendered as empty rectangular boxes ("tofu" glyphs) or broken fallback characters when using standard font declarations (`Style: Sub,Arial,...`).
- **Diagnostics**:  
  Standard Latin fonts like *Arial* do not contain glyphs for the Ethiopic Unicode block (`\u1200`–`\u137F`). When FFmpeg's `libass` subtitle filter parses ASS dialogue without explicit font overrides, it falls back to fontconfig or default system fallbacks, which failed on Windows without font registration.
- **Resolution**:  
  In `internal/media/subtitles.go`, we implemented **inline dual-script font stacking**:
  - Registered Windows native Ethiopic font **`Nyala`** (`nyala.ttf`) for the top Amharic line: `{\fnNyala\fs%d\b1}%s\N`.
  - Registered **`Arial`** for the bottom English line: `{\fnArial\fs%d\b0}%s`.
  - Formatted text with high-contrast outlines (`&H00000000`) and semi-transparent shadow backings to guarantee legibility on both bright stone and dark cave backgrounds.
- **Friction Reflection & Future Tooling**:  
  Multi-script subtitle generators should automatically bundle or link script-appropriate TrueType fonts (e.g. *Noto Sans Ethiopic*, *Nyala*) in the repository to guarantee cross-platform font availability without relying on host system font installations.
