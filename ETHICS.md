# Ethics — Consent, Provenance, Labelling & Licences

## 1. Consent & Ethical Representation (Critical Gate)

This project strictly adheres to the ethical guidelines and consent requirements of the Heritage Short Challenge.

- **Historical & Cultural Subject Matter**:
  The documentary portrays the historical 12th-century marvel of **The Rock-Hewn Churches of Lalibela (የላሊበላ ውቅር አብያተ ክርስቲያናት)** located in the Lasta highlands of Roha, Ethiopia. The characters depicted represent documented historical figures (King Gebre Mesqel Lalibela, 12th-century Zagwe dynasty) and generic archetypal medieval figures (master masons, stonecutters, and an elder monastic custodian).
- **Zero Living Likenesses**:
  No living person's private face, likeness, identity, or private life is depicted, simulated, or cloned anywhere in the film or repository.
- **Voice Synthesis & Consent**:
  Narration is delivered by synthetic neural speech synthesis. We integrated **Hasab AI** (`https://api.hasab.ai`), an Ethiopian AI platform, utilizing their certified neural model voice **`hasab:Yared`** under authentic developer API authorization. No real person's personal voice was cloned, sampled, or supplied without explicit consent. As offline fallbacks, Microsoft Edge Neural TTS (`am-ET-AmehaNeural`) and Google Gemini TTS (`Fenrir`) are supported.

---

## 2. Model, Tool & Provenance Matrix

The following table provides a complete, transparent inventory of every model, runtime tool, and library utilized in this production, including upstream licences, data provenance, and output usage rights:

| Component / Stage | Provider / Source | Model / Tool Name | Version / Architecture | Upstream Licence / Terms | Data Provenance & Consent Status | Output Asset Rights |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Speech Synthesis (Lead)** | Hasab AI (Ethiopia) | `hasab:Yared` | Proprietary Neural Amharic TTS | Authorized Developer / Commercial API Terms | Trained on authorized native Ethiopian voice actors under commercial release. | Full commercial and non-commercial distribution rights. |
| **Speech Synthesis (Fallback)** | Microsoft Azure / Edge | `am-ET-AmehaNeural` | Neural TTS Engine | Microsoft Edge / Azure API Terms | Public platform TTS voice trained on consented voice talent. | Standard developer audio export rights. |
| **Speech Synthesis (Fallback)** | Google AI Studio | Gemini 1.5 Flash Audio | Multi-lingual TTS (`Fenrir`) | Google Gemini API Terms of Service | Pre-trained frontier foundational model with commercial API rights. | Developer generation rights under Gemini ToS. |
| **Keyframe Diffusion (Lead)** | Black Forest Labs / Cloudflare | `flux-1-schnell` | Latent Diffusion Transformer (FLUX.1) | Apache 2.0 / BFL Commercial & Research Terms | Open-weight foundation weights served on Cloudflare serverless GPUs. | Unrestricted commercial and open-source distribution. |
| **Keyframe Diffusion (Local/Kaggle)**| Black Forest Labs | `FLUX.2-klein-4B` | 4B Distilled Diffusion | Apache 2.0 Licence | Open-weights released for free research and commercial derivation. | Unrestricted open distribution. |
| **Video Motion (Organic)** | Wan-AI / HuggingFace | `Wan2.2-TI2V-5B` | Flow-Matching DiT (Image-to-Video) | Apache 2.0 Licence | Open weights trained on public video/image datasets. | Fully permissive output distribution under Apache 2.0. |
| **Camera Motion (Procedural)**| FFmpeg Project | `zoompan` + Lanczos | FFmpeg 8.0 Full Build | LGPL v2.1+ / GPL v2+ | Open-source mathematical image coordinate transform algorithms. | 100% user-owned output media. |
| **Harmonic Audio Synth** | FFmpeg Project | `aevalsrc` Synth | 4-Oscillator Additive Sine Waves | LGPL v2.1+ | Mathematical synthesis in code (D-major fundamental + harmonics). | 100% Public Domain code artifact. |
| **Subtitle Burn-in Engine** | VideoLAN / FFmpeg | `libass` / SSA/ASS | v4.00+ Advanced SubStation Alpha | ISC / MIT / LGPL v2.1+ | Open-source vector subtitle rasterizer. | 100% user-owned output media. |
| **Pipeline Core Engine** | Go Authors | Go Runtime / Standard Library | Go 1.23+ (`cmd/film`) | BSD 3-Clause Licence | Open-source compiled statically linked system. | Full permissive software rights. |

---

## 3. Film Reuse & Distribution Licences

To guarantee that the community, educators, and global viewers can freely share, study, and build upon this work, all project deliverables are released under explicit, internationally recognized open licences:

### A. Generated Film Masters (`outputs/film/*.mp4`)
- **Licence**: **Creative Commons Attribution 4.0 International (CC BY 4.0)**
- **Permissions**: Anyone is free to share, copy, redistribute, remix, transform, and broadcast the film (in both 9:16 vertical and 16:9 horizontal versions) in any medium or format, for any purpose (including commercial broadcasts, classrooms, and social feeds).
- **Attribution Requirement**: Credit must be given to:  
  *"The Rock-Hewn Churches of Lalibela (2026), created via the Lion's Share Go Pipeline with Hasab AI narration."*

### B. Pipeline Codebase (`trpc-delivery-challange`)
- **Licence**: **MIT License**
- **Permissions**: The Go pipeline code, build scripts, filter graphs, and schema validators are completely open-source, permitting free commercial and non-commercial reuse, modification, and integration into other software.

### C. Storyboard Manifests, Subtitles & Metadata (`storyboard.json`, `subtitles/*.srt`, `.ass`)
- **Licence**: **Creative Commons CC0 1.0 Universal (Public Domain Dedication)**
- **Permissions**: All scripts, English translations, frame timings, and prompt engineering manifests are dedicated to the public domain without copyright restrictions.

---

## 4. Public Labelling & Provenance Preservation

- **Burned-In End Card**:
  The final cut of both the vertical (`9:16`) and horizontal (`16:9`) films concludes with a visible, centered 3-second black title card reading:  
  **"The Rock-Hewn Churches of Lalibela — Made with Go & AI"**  
  with an intentional 400ms fade transition.
- **Platform AI Disclosure**:
  When publishing to social feeds (YouTube Shorts, Instagram Reels, TikTok, and LinkedIn), the native platform AI content disclosure ("Altered or synthetic content" / "Made with AI") will be explicitly toggled ON.
- **Cryptographic Provenance Preservation**:
  All underlying cryptographic hashes, seeds, model parameters, and generation latencies are preserved in the repository in `runs.jsonl` and in companion `.meta.json` sidecar files adjacent to each audio and video asset. No watermarks or provenance metadata have been obscured.

---

## 5. Privacy & Data Handling

No private family communications or personal data were submitted to external model endpoints. Prompts sent to Hasab AI and image models consisted exclusively of public historical and architectural descriptions derived from the *Gadla Lalibela* and UNESCO World Heritage documentation.
