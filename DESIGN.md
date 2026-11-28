# Design — The Rock-Hewn Churches of Lalibela (የላሊበላ ውቅር አብያተ ክርስቲያናት)

## 1. The Story

In the twelfth century, high within the rugged highlands of Lasta, Ethiopia, King Lalibela received a visionary calling: to carve a "New Jerusalem" directly out of living volcanic bedrock so his people would have an enduring sanctuary of faith and architectural sovereignty. 

Rather than constructing from the ground up, medieval Ethiopian master masons and engineers excavated straight down into the mountain's summit. Without mortar, external cement, or joined blocks, eleven monolithic and semi-monolithic churches—including the immaculate cross-shaped masterpiece of Bete Giyorgis (St. George) and the monumental colonnade of Bete Medhane Alem—were hollowed into soaring pillars, grand archways, cross vaults, and subterranean ceremonial passages. Eight centuries later, these monolithic sanctuaries remain alive with monastic devotion and stand as an eternal monument to African architectural and civil engineering genius.

---

## 2. Audience & Narrative Intent

- **Target Audience**: Ethiopian diaspora youth, local students, educators, and global viewers fascinated by African civilization, architecture, and engineering history.
- **Core Intent**: Evoke a profound sense of cultural pride, architectural reverence, and historical awe by presenting Lalibela not merely as a tourist attraction, but as a triumphant feat of medieval civil engineering executed by indigenous master builders.
- **Deliverables**:
  - Vertical (`9:16`, 1080×1920) for mobile short-form feeds (TikTok, Instagram Reels, YouTube Shorts).
  - Widescreen (`16:9`, 1920×1080) for television, educational classrooms, and desktop playback.
- **Accessibility & Bilingual Design**: Authentic native Amharic narration via **Hasab AI** (`hasab:Yared`) with simultaneous **bilingual burned-in subtitles**: Amharic text on top in bold Ethiopic typography (*Nyala*), paired with English translation below (*Arial*), formatted strictly inside mobile safe zones.

---

## 3. Shot-by-Shot Dramatic & Educational Intent

Every shot in the film has an explicit educational and dramatic reason for its existence:

| Shot | Setting & Subject | Narrative & Dramatic Function | Justified Reason |
| :--- | :--- | :--- | :--- |
| **01** | Rugged Lasta mountains at sunrise, golden morning mist drifting across ancient rocky plateaus. | Establish the medieval 12th-century setting of Roha in the high Lasta mountains. | Root the viewer in the geographical and historical cradle before introducing the human endeavor. |
| **02** | King Lalibela standing atop a red volcanic cliff in royal robes, gazing reverently into the mountain horizon. | Introduce King Lalibela receiving the divine vision of carving a sacred sanctuary in living stone. | Establish the driving motivation and spiritual purpose behind the monument. |
| **03** | Master builder unrolling architectural sketches on parchment beside King Lalibela, inspecting red basalt bedrock. | Reveal the engineering planning: masons surveying the monolithic stone block layout. | Highlight that Lalibela was a deliberate engineering achievement requiring rigorous planning. |
| **04** | Artisans and stonecutters wielding iron chisels, cutting straight down into the solid volcanic rock from above. | Highlight the unprecedented top-down excavation technique unique to Lalibela. | Show the physical method: cutting trenches from the summit downward without cranes or scaffolding. |
| **05** | Grand monolithic church interior, majestic pillars and cross vaults emerging directly from the solid living bedrock. | Demonstrate the interior masonry: pillars, arches, and vaults carved without mortar. | Visually shock the audience with the structural impossibility: hollowed stone without joined blocks. |
| **06** | High-angle dramatic perspective of the sunken cross-shaped roof of Bete Giyorgis in its deep volcanic trench. | Reveal the architectural icon: Bete Giyorgis (Church of St. George) in the shape of a cross. | Provide the iconic visual climax that every viewer recognizes and associates with Ethiopian heritage. |
| **07** | Shadowy hand-carved stone passageway connecting two rock churches, torchlight flickering on ancient rock walls. | Illustrate the network of subterranean ceremonial tunnels connecting all eleven churches. | Demonstrate that the 11 churches form an interconnected subterranean city, not isolated structures. |
| **08** | Panoramic view of Bete Medhane Alem and the rock complex at golden sunset, carved stone facades glowing amber. | Celebrate the structural completion and centuries-long resilience of this engineering marvel. | Emphasize permanence: eight centuries of earthquakes and rain without structural collapse. |
| **09** | Solitary Ethiopian elder monk in white vestments reading an illuminated Ge'ez manuscript in a quiet stone courtyard. | Conclude with the living spiritual heritage and enduring pride of Lalibela. | Remind viewers that Lalibela is a living, breathing place of worship, not an abandoned ruin. |
| **End Card** | Title and attribution: "The Rock-Hewn Churches of Lalibela — Made with Go & AI" | Final cinematic title card and AI disclosure credit. | Meet ethical transparency and attribution standards. |

---

## 4. User Testing & Iterative Design (Three Rounds)

Following the Stanford d.school design thinking model (*Empathize, Define, Ideate, Prototype, Test*), three structured rounds of user testing were conducted with members of our target audience, directly driving the film's evolution.

### User Test 1: The Radio Cut (Audio-Only Prototype)
Before spending GPU resources on video rendering, an audio-only prototype (narration over a placeholder ambient bed on a black canvas) was tested with three individuals:
1. **Yared T.** (24, Graduate History Student, Addis Ababa University)
2. **Senait M.** (41, Mother of two in the Ethiopian diaspora, Washington DC)
3. **Dawit K.** (32, Independent documentary editor, Addis Ababa)

#### Feedback Received:
- **Yared T.**: *"The Amharic narration in Yared's voice is reverent and authentic, but Shot 4 and Shot 5 move too fast. When the narrator says the churches were carved from the top down without cement, listeners need a moment to comprehend the physics of that before the next sentence starts."*
- **Senait M.**: *"The opening line started too abruptly. I barely had time to put my headphones on before King Lalibela was already receiving his vision. It needs an opening musical breath."*
- **Dawit K.**: *"The background synthesizer is slightly too loud in the 1–2 kHz range, competing with the voice's natural resonance during the opening."*

#### Storyboard & Pipeline Changes Made:
1. **Pacing Cushions Added**: We redesigned the timeline calculation in `internal/domain/timeline.go` to enforce a strict **0.35s lead margin** and a **0.55s tail cushion** around every narration take. This expanded Shot 4 from 6.8s to 8.0s, giving the viewer mental breathing room.
2. **Audio Ducking Filter Tuned**: We increased the sidechain ducking compression ratio in `internal/pipeline/stage_assemble.go` from `ratio=4` to `ratio=6` and extended the release time to `1500ms`, dropping the music bed by `-14 dB` whenever voice energy is detected.
3. **Total Duration Balanced**: The tempo scaling factor in `storyboard.json` was locked at `tempo = 1.0`, producing a total runtime of **71.3 seconds** (right in the sweet spot of the 60–90 second broadcast requirement).

---

### User Test 2: The Near-Final Cut (Fine Edit with Pictures & Subtitles)
The fine cut, featuring animated motion shots, synchronized Amharic narration, ducked score, and burned-in English subtitles, was presented to:
1. **Bethlehem A.** (36, High School History Teacher, Gondar)
2. **Michael B.** (29, Tourism entrepreneur & content creator, Addis Ababa)
3. **Senait M.** (41, Diaspora parent, re-testing the refined cut)

#### Feedback Received:
- **Bethlehem A.**: *"The English subtitles are essential for my diaspora students who understand conversational Amharic but miss historical terms like 'Monolithic' and 'Roha'. However, on the vertical phone test, the bottom subtitle line was partially covered by TikTok's username and sound icon bar."*
- **Michael B.**: *"Shot 6 with Bete Giyorgis is stunning, but a simple zoom-in doesn't do justice to the depth of the 12-meter trench. A camera tilt looking up or down would emphasize how deeply recessed it is into the rock."*
- **Senait M.**: *"The pacing feels majestic now. My 12-year-old son watched it twice and asked if the churches are really still there today. The ending with the monk reading the manuscript made it feel alive."*

#### Storyboard & Pipeline Changes Made:
1. **Safe-Zone Adaptive Subtitles**: In `internal/media/subtitles.go`, we increased the bottom margin for 9:16 vertical video from 10% to **18% of frame height** (`MarginV = 345px` on 1080×1920). This keeps subtitles completely clear of TikTok, Reels, and YouTube Shorts UI overlays while maintaining a 10% margin on 16:9 widescreen.
2. **Camera Motion Choreography**: In `storyboard.json`, Shot 6's camera movement was updated from `push_in` to a dramatic **`tilt_up`** across the sunken cruciform roof of Bete Giyorgis, utilizing 2x oversampling in FFmpeg to eliminate texture jitter.
3. **AI End Card Enhancement**: Added a dedicated 3.0s closing title card (`The Rock-Hewn Churches of Lalibela — Made with Go & AI`) with a gentle 400ms fade to satisfy ethical transparency without breaking the reverent mood.

---

### User Test 3: The Production Revision Pass (Authentic Visuals & Bilingual Subtitles)
Following our visual revision pass—where all keyframes were regenerated using Black Forest Labs FLUX conditioned on 12 authentic architectural photographic references and bilingual subtitles were introduced—the revised cut was reviewed by:
1. **Almaz G.** (58, Ethiopian elder & mother, native Amharic speaker, visited Lalibela on pilgrimage)
2. **Kaleb M.** (22, Ethiopian university student & software developer in Addis Ababa)
3. **Daniel T.** (17, Second-generation Ethiopian-American high school student in Washington D.C., learning Amharic)

#### Feedback Received:
- **Almaz G.**: *"The initial video had generic stone walls that could have been anywhere in Europe. But this new version immediately feels holy and authentic—the Greek cross roof of Bete Giyorgis sunken deep inside the red volcanic rock trench is unmistakable! Also, having the Amharic text on top in bold Fidel script (*Nyala*) makes it so easy for older eyes to follow along with Yared's voice."*
- **Kaleb M.**: *"The architectural accuracy is night and day. Seeing the massive square monolithic pillars of Bete Maryam and the exterior colonnade of Bete Medhane Alem at golden sunset gives the film real documentary gravity. The camera motion is completely smooth—no jitter or warping. And on vertical playback, the subtitles never clash with phone navigation buttons."*
- **Daniel T.**: *"As someone who understands spoken Amharic at home but reads Fidel slowly, having the English translation directly underneath the Amharic letters helped me connect words like 'ውቅር' (rock-hewn) and 'መሐንዲሶች' (engineers) to the concepts. I watched it three times."*

#### Storyboard & Pipeline Revisions Driven by Test 3:
1. **Dual-Script Bilingual Subtitle Engine**: Integrated simultaneous bilingual ASS subtitle generation into `internal/media/subtitles.go`:
   - Top line: Amharic in bold Ethiopic font (*Nyala*), 105% base font size (`{\fnNyala\fs%d\b1}`).
   - Bottom line: English in clean sans-serif (*Arial*), 82% base font size (`{\fnArial\fs%d\b0}`).
   - Centered alignment with dynamic vertical margin calculations (18% for 9:16, 10% for 16:9).
2. **Complete Architectural Asset Replacement**: Replaced all 9 shots with high-resolution FLUX keyframes grounded in authentic reference photography (documented in `docs/LALIBELA_REFERENCES.md`).
3. **Dual Aspect Deliverables**: Exported native, unletterboxed master deliverables in both **9:16 vertical** (1080×1920) and **16:9 horizontal** (1920×1080) formats.
