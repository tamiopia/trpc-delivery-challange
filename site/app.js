/**
 * The Rock-Hewn Churches of Lalibela — Architectural Showcase Studio
 * Vanilla JavaScript: Lightweight, accessible, zero framework dependencies.
 */

(function () {
  "use strict";

  const $ = (selector, root = document) => root.querySelector(selector);
  const $$ = (selector, root = document) => root.querySelectorAll(selector);

  /* ==========================================================================
     1. DEPTH RAIL (Scrolls 0.0m Surface -> 12.0m Bedrock)
     ========================================================================== */
  const initDepthRail = () => {
    const rail = $("#rail");
    const dot = $("#dot");
    const depth = $("#depth");
    if (!rail || !dot || !depth) return;

    const onScroll = () => {
      const docHeight = document.documentElement.scrollHeight - window.innerHeight;
      const progress = docHeight > 0 ? Math.min(1, Math.max(0, window.scrollY / docHeight)) : 0;
      
      const dotTop = progress * 100;
      dot.style.top = `calc(${dotTop}% - ${progress * 16}px)`;
      depth.style.top = `calc(${dotTop}% - ${progress * 16 + 5}px)`;

      if (progress < 0.02) {
        depth.textContent = "0.0 m · Surface";
      } else {
        const meters = (progress * 12.0).toFixed(1);
        depth.textContent = `${meters} m · Depth`;
      }

      // Check current section background color to contrast depth rail
      const elementAtPoint = document.elementFromPoint(60, window.innerHeight / 2);
      if (elementAtPoint) {
        const section = elementAtPoint.closest("section, header, footer");
        if (section) {
          const isDark = section.classList.contains("cinema-section") || 
                         section.classList.contains("dig-section") || 
                         section.classList.contains("docs-section") || 
                         section.classList.contains("footer");
          rail.style.color = isDark ? "#FBF4E8" : "#2A1510";
        }
      }
    };

    window.addEventListener("scroll", onScroll, { passive: true });
    onScroll();
  };

  /* ==========================================================================
     2. MASTER CINEMA PLAYER & ASPECT TOGGLES
     ========================================================================== */
  const initCinemaPlayer = () => {
    const player = $("#main-player");
    const frame = $("#cinema-frame");
    const ghost = $("#cinema-ghost");
    const buttons = $$(".cut-btn");
    const picker = $("#file-picker");
    const specDesc = $("#cinema-spec-desc");

    if (!player || !frame) return;

    const CUTS = {
      widescreen: {
        src: "outputs/film/lalibela_churches_16x9.mp4",
        poster: "outputs/keyframes/shot_06_16x9.jpg",
        class: "widescreen",
        desc: "Widescreen documentary master (1920×1080) for desktop and TV broadcast, featuring 2x-oversampled Lanczos camera sweeps."
      },
      vertical: {
        src: "outputs/film/lalibela_churches_9x16.mp4",
        poster: "outputs/keyframes/shot_06_9x16.jpg",
        class: "vertical",
        desc: "Mobile vertical master (1080×1920) with 18% bottom safe-zone margins so subtitles never clash with TikTok / Reels interface icons."
      },
      radio: {
        src: "outputs/film/radio_cut_am.mp4",
        poster: "outputs/keyframes/shot_01_16x9.jpg",
        class: "widescreen",
        desc: "Audio-only prototype: Hasab AI native Amharic narration over procedural D-major harmonic ambient bed on black canvas."
      }
    };

    const switchFormat = (key) => {
      const config = CUTS[key];
      if (!config) return;

      buttons.forEach(btn => {
        const isCurrent = btn.dataset.cut === key;
        btn.setAttribute("aria-pressed", isCurrent);
        btn.classList.toggle("active", isCurrent);
      });

      frame.className = `cinema-frame ${config.class}`;
      player.poster = config.poster;
      player.src = config.src;
      player.load();

      if (specDesc) {
        specDesc.textContent = config.desc;
      }
    };

    player.addEventListener("loadeddata", () => {
      if (ghost) ghost.classList.add("hidden");
    });

    player.addEventListener("error", () => {
      if (ghost) ghost.classList.remove("hidden");
    });

    buttons.forEach(btn => {
      btn.addEventListener("click", () => {
        switchFormat(btn.dataset.cut);
      });
    });

    if (picker) {
      picker.addEventListener("change", (e) => {
        const file = e.target.files && e.target.files[0];
        if (file) {
          player.src = URL.createObjectURL(file);
          player.load();
          player.play();
          if (ghost) ghost.classList.add("hidden");
          if (specDesc) specDesc.textContent = `Playing local file: ${file.name}`;
        }
      });
    }

    // Default to widescreen
    switchFormat("widescreen");
  };

  /* ==========================================================================
     3. INTERACTIVE EXCAVATION SLIDER
     ========================================================================== */
  const initExcavationSlider = () => {
    const slider = $("#excavation-slider");
    const readout = $("#excavation-depth");
    const stepLabel = $("#excavation-step");
    const trenchL = $("#trench-left");
    const trenchR = $("#trench-right");
    const windows = $("#trench-windows");

    if (!slider || !readout || !stepLabel) return;

    const STEPS = [
      "1. Mark the square boundary of the church block into the mountain summit.",
      "2. Cut narrow vertical perimeter trenches straight down into the volcanic tuff.",
      "3. Continue downward 12 meters until the monolith stands completely free of the bedrock.",
      "4. Carve cross-shaped windows and archways into the monolithic stone facades.",
      "5. Excavate interior chambers, domes, and pillars from the ceiling downward to the floor."
    ];

    const updateExcavation = () => {
      const p = parseFloat(slider.value) / 100;
      const height = p * 170;

      if (trenchL) trenchL.setAttribute("height", height);
      if (trenchR) trenchR.setAttribute("height", height);
      
      if (windows) {
        windows.style.opacity = p > 0.45 ? Math.min(1, (p - 0.45) * 2.5) : 0;
      }

      readout.textContent = `${(p * 12.0).toFixed(1)} m`;

      const stepIndex = Math.min(STEPS.length - 1, Math.floor(p * STEPS.length));
      stepLabel.textContent = STEPS[stepIndex];
    };

    slider.addEventListener("input", updateExcavation);
    updateExcavation();
  };

  /* ==========================================================================
     4. 9-SHOT STORYBOARD & GROUND-TRUTH GALLERY
     ========================================================================== */
  const SHOTS_DATA = [
    {
      id: "shot_01",
      number: "Shot 01",
      title: "Dawn Over Lasta Mountains",
      amharic: "በላስታ ተራሮች ላይ ማለዳ ሲቀድ",
      desc: "Wide panoramic sweep over the rugged volcanic peaks of Lasta as golden dawn mist reveals the ancient kingdom of Roha.",
      keyframe: "outputs/keyframes/shot_01_16x9.jpg",
      reference: "outputs/references/ref_09_lasta_mountain_landscape.jpg",
      refCaption: "UNESCO Ref 09: Lasta Highlands Topography",
      camera: "pan_right · 6.5s",
      aspect: "16:9"
    },
    {
      id: "shot_02",
      number: "Shot 02",
      title: "King Lalibela's Sacred Vision",
      amharic: "የንጉሥ ላሊበላ ቅዱስ ራእይ",
      desc: "King Lalibela in embroidered white-and-gold ceremonial vestments gazing over the volcanic bedrock, holding a hand-carved cross.",
      keyframe: "outputs/keyframes/shot_02_16x9.jpg",
      reference: "outputs/references/lalibela_c1.jpg",
      refCaption: "Historical Chronicle: King Lalibela Royal Iconography",
      camera: "zoom_in · 8.2s",
      aspect: "16:9"
    },
    {
      id: "shot_03",
      number: "Shot 03",
      title: "Medieval Architectural Blueprint",
      amharic: "የመካከለኛው ዘመን ምህንድስና ንድፍ",
      desc: "Master masons studying calfskin parchment architectural diagrams, calculating downward monolithic excavation lines.",
      keyframe: "outputs/keyframes/shot_03_16x9.jpg",
      reference: "outputs/references/builder_c1.jpg",
      refCaption: "Craft Reference: Master Masons and Iron Chisels",
      camera: "tilt_down · 7.0s",
      aspect: "16:9"
    },
    {
      id: "shot_04",
      number: "Shot 04",
      title: "Trench Excavation from Summit Down",
      amharic: "ከላይ ወደ ታች የተቆፈሩት ጥልቅ ጉድጓዶች",
      desc: "Masons chiselling deep vertical perimeter trenches directly into living volcanic tuff, creating the free-standing church monolith.",
      keyframe: "outputs/keyframes/shot_04_16x9.jpg",
      reference: "outputs/references/proto_03_rock_trenches.jpg",
      refCaption: "Field Ground Truth: Monolithic Trench System",
      camera: "pan_left · 8.0s",
      aspect: "16:9"
    },
    {
      id: "shot_05",
      number: "Shot 05",
      title: "Carving Windows & Hollow Chambers",
      amharic: "መስኮቶችና ውስጣዊ አዳራሾች ሲፈለፈሉ",
      desc: "Artisans carving ornate Aksumite-style blind windows, decorative cross reliefs, and subterranean ceremonial chambers.",
      keyframe: "outputs/keyframes/shot_05_16x9.jpg",
      reference: "outputs/references/ref_07_carved_cross_ceiling.jpg",
      refCaption: "UNESCO Ref 07: Relief Carvings & Swastika Crosses",
      camera: "zoom_out · 8.4s",
      aspect: "16:9"
    },
    {
      id: "shot_06",
      number: "Shot 06",
      title: "Bete Giyorgis (Church of St. George)",
      amharic: "ቤተ ጊዮርጊስ — የድንጋይ መስቀል ድንቅ",
      desc: "Monumental Greek-cross plan excavated 12 meters straight down inside a sheer volcanic rock pit. The jewel of Lalibela.",
      keyframe: "outputs/keyframes/shot_06_16x9.jpg",
      reference: "outputs/references/ref_01_bete_giyorgis_aerial.jpg",
      refCaption: "UNESCO Ref 01: Aerial Crux of Bete Giyorgis",
      camera: "tilt_up · 7.5s",
      aspect: "16:9"
    },
    {
      id: "shot_07",
      number: "Shot 07",
      title: "Subterranean Tunnels & Catacombs",
      amharic: "የከርሰ-ምድር መተላለፊያ ዋሻዎች",
      desc: "Priests in white robes holding brass processional crosses walking through dark hand-chiselled stone tunnels connecting the churches.",
      keyframe: "outputs/keyframes/shot_07_16x9.jpg",
      reference: "outputs/references/ref_10_priests_rock_tunnel_procession.jpg",
      refCaption: "UNESCO Ref 10: Subterranean Processional Tunnel",
      camera: "pan_right · 6.8s",
      aspect: "16:9"
    },
    {
      id: "shot_08",
      number: "Shot 08",
      title: "Bete Medhane Alem Colonnade",
      amharic: "ቤተ መድኃኔ ዓለም — ግዙፉ የዓለም ቤተ መቅደስ",
      desc: "The largest monolithic rock-hewn church in the world, flanked by 34 massive chiseled stone columns beneath the golden sunset.",
      keyframe: "outputs/keyframes/shot_08_16x9.jpg",
      reference: "outputs/references/ref_08_bete_medhane_alem_facade.jpg",
      refCaption: "UNESCO Ref 08: Exterior Monolithic Colonnade",
      camera: "zoom_in · 8.8s",
      aspect: "16:9"
    },
    {
      id: "shot_09",
      number: "Shot 09",
      title: "Living Heritage & Eternal Faith",
      amharic: "ሕያው ቅርስ — ለዘመናት የጸና እምነት",
      desc: "Solemn elderly monk standing in an illuminated ancient archway holding sacred parchment scriptures as sunlight floods the stone.",
      keyframe: "outputs/keyframes/shot_09_16x9.jpg",
      reference: "outputs/references/proto_06_living_heritage_monk.jpg",
      refCaption: "Field Ground Truth: Hermit Monk & Sacred Parchment",
      camera: "tilt_down · 6.8s",
      aspect: "16:9"
    }
  ];

  const initStoryboardGallery = () => {
    const grid = $("#storyboard-grid");
    if (!grid) return;

    grid.innerHTML = "";

    SHOTS_DATA.forEach((shot) => {
      const card = document.createElement("article");
      card.className = "shot-card";
      card.innerHTML = `
        <div class="shot-media-frame">
          <img class="shot-img" id="img-${shot.id}" src="${shot.keyframe}" alt="${shot.title}" loading="lazy">
          <span class="shot-badge">${shot.number}</span>
          <div class="shot-toggle-tab">
            <button type="button" class="shot-toggle-btn active" data-target="${shot.id}" data-type="keyframe">FLUX AI</button>
            <button type="button" class="shot-toggle-btn" data-target="${shot.id}" data-type="ref">UNESCO Photo</button>
          </div>
        </div>
        <div class="shot-content">
          <h3 class="shot-title">${shot.title}</h3>
          <p class="shot-amharic">${shot.amharic}</p>
          <p class="shot-desc">${shot.desc}</p>
          <div class="shot-meta-footer">
            <span>Camera: <strong>${shot.camera}</strong></span>
            <span class="mono">${shot.aspect}</span>
          </div>
        </div>
      `;

      grid.appendChild(card);
    });

    // Handle keyframe vs reference toggle
    grid.addEventListener("click", (e) => {
      const btn = e.target.closest(".shot-toggle-btn");
      if (!btn) return;

      const shotId = btn.dataset.target;
      const type = btn.dataset.type;
      const shot = SHOTS_DATA.find(s => s.id === shotId);
      if (!shot) return;

      const img = $(`#img-${shotId}`);
      if (!img) return;

      const siblings = btn.parentElement.querySelectorAll(".shot-toggle-btn");
      siblings.forEach(b => b.classList.remove("active"));
      btn.classList.add("active");

      if (type === "keyframe") {
        img.src = shot.keyframe;
      } else {
        img.src = shot.reference;
      }
    });
  };

  /* ==========================================================================
     5. GO PIPELINE TABS & CONCURRENCY BENCHMARKS
     ========================================================================== */
  const PIPELINE_STAGES = [
    {
      name: "Validate",
      heading: "1. Storyboard Invariant Validation",
      body: "Checks storyboard.json against JSON Schema Draft 2020-12 and custom Go domain invariants. Enforces non-empty Amharic script, valid aspect ratios (9:16 and 16:9), and contiguous take sequencing before any time or compute is spent.",
      badge: "Zero Runtime Regressions · Pure Go Invariants"
    },
    {
      name: "Speak",
      heading: "2. Native Amharic Neural Speech",
      body: "Dispatches takes to Hasab AI's native Ethiopian speech model (hasab:Yared) with automated fallbacks to Edge-TTS and Gemini Interactions API. Audio is standardized into 24 kHz 16-bit mono PCM WAV with deterministic SHA-256 caching.",
      badge: "4.8/5.0 Cultural Authenticity · 5.3s Per Take"
    },
    {
      name: "Time",
      heading: "3. Frame-Aligned 24 FPS Timeline",
      body: "Snaps raw audio milliseconds to an exact 24 FPS video frame grid. Enforces mandatory 0.35s lead-in and 0.55s tail padding around speech, expanding Shot 4 & 5 to give listeners cognitive breathing room between historical revelations.",
      badge: "1,712 Contiguous Frames · 71.3s Total Duration"
    },
    {
      name: "Picture",
      heading: "4. Architectural Keyframe Diffusion",
      body: "Generates high-resolution keyframes using Black Forest Labs FLUX.1 schnell, conditioned on 12 authentic UNESCO photographic references. Completely eliminates the European Gothic cathedrals hallucinated by standard diffusion models.",
      badge: "100% Architectural Grounding · FLUX.1 schnell"
    },
    {
      name: "Move",
      heading: "5. 2x-Oversampled Ken Burns Motion",
      body: "Applies dramatic camera pans, tilts, and sweeps to keyframes. Renders at 2x resolution (2160×3840 for 9:16) and downsamples with high-order Lanczos filtering, eliminating moiré shimmer on high-frequency volcanic stone textures.",
      badge: "2x Lanczos Downsampling · Zero Moiré Aliasing"
    },
    {
      name: "Master",
      heading: "6. Broadcast Audio & Subtitle Mastering",
      body: "Normalizes audio to exactly -14.0 LUFS EBU R128 (-1.5 dBFS True Peak) via two-pass analysis. Applies dynamic 6:1 sidechain ducking (-14 dB reduction on the D-major ambient score during speech) and burns bilingual subtitles with 18% mobile safe-zone margins.",
      badge: "-14.0 LUFS EBU R128 · 18% Mobile Safe Zone"
    }
  ];

  const initPipelineTabs = () => {
    const tabsContainer = $("#pipeline-tabs");
    const panel = $("#stage-panel");
    if (!tabsContainer || !panel) return;

    tabsContainer.innerHTML = "";

    PIPELINE_STAGES.forEach((stage, idx) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "stage-tab-btn";
      btn.textContent = stage.name;
      btn.setAttribute("aria-selected", idx === 0);

      btn.addEventListener("click", () => {
        tabsContainer.querySelectorAll(".stage-tab-btn").forEach(b => b.setAttribute("aria-selected", false));
        btn.setAttribute("aria-selected", true);

        panel.innerHTML = `
          <h3 class="stage-heading">${stage.heading}</h3>
          <p class="stage-body">${stage.body}</p>
          <span class="stage-invariant-badge">${stage.badge}</span>
        `;
      });

      tabsContainer.appendChild(btn);
    });

    // Trigger first stage
    tabsContainer.children[0].click();

    // Observe concurrency bar
    const perfBar = $("#perf-bar-box");
    if (perfBar && "IntersectionObserver" in window) {
      const observer = new IntersectionObserver((entries) => {
        entries.forEach(entry => {
          if (entry.isIntersecting) {
            perfBar.classList.add("on");
          }
        });
      }, { threshold: 0.4 });
      observer.observe(perfBar);
    }
  };

  /* ==========================================================================
     6. IN-BROWSER TECHNICAL DOCUMENTATION VIEWER
     ========================================================================== */
  const initDocsViewer = () => {
    const tabNav = $("#docs-tabs-nav");
    const viewer = $("#doc-viewer-frame");
    if (!tabNav || !viewer) return;

    const DOCS = [
      { id: "REPORT.md", label: "REPORT.md (Executive Architecture)" },
      { id: "DESIGN.md", label: "DESIGN.md (Audience Discovery)" },
      { id: "EXPERIMENTS.md", label: "EXPERIMENTS.md (11 Experiments)" },
      { id: "FAILURES.md", label: "FAILURES.md (8 Blockers)" },
      { id: "COSTS.md", label: "COSTS.md (Compute & Frontier)" },
      { id: "ETHICS.md", label: "ETHICS.md (Model Licences)" },
      { id: "storyboard.json", label: "storyboard.json (Manifest)" }
    ];

    tabNav.innerHTML = "";

    const loadDoc = async (docId, btn) => {
      tabNav.querySelectorAll(".doc-tab-btn").forEach(b => b.classList.remove("active"));
      btn.classList.add("active");
      viewer.innerHTML = `<p style="color: var(--gold)">Loading ${docId}...</p>`;

      try {
        const resp = await fetch(docId);
        if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
        const text = await resp.text();

        // Basic clean rendering: wrap in pre if json, or simple markdown conversion
        if (docId.endsWith(".json")) {
          viewer.innerHTML = `<pre><code>${escapeHtml(text)}</code></pre>`;
        } else {
          viewer.innerHTML = formatMarkdown(text);
        }
      } catch (err) {
        viewer.innerHTML = `<p style="color: #E86C5D">Could not load ${docId} directly: ${err.message}. You can view the document in the repository root.</p>`;
      }
    };

    DOCS.forEach((doc, idx) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = `doc-tab-btn ${idx === 0 ? "active" : ""}`;
      btn.textContent = doc.label;

      btn.addEventListener("click", () => {
        loadDoc(doc.id, btn);
      });

      tabNav.appendChild(btn);
    });

    // Load initial doc
    loadDoc(DOCS[0].id, tabNav.children[0]);
  };

  const escapeHtml = (str) => {
    return str.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
  };

  const formatMarkdown = (md) => {
    let html = escapeHtml(md);
    // Headers
    html = html.replace(/^### (.*$)/gim, "<h3>$1</h3>");
    html = html.replace(/^## (.*$)/gim, "<h2>$1</h2>");
    html = html.replace(/^# (.*$)/gim, "<h1>$1</h1>");
    // Bold & italic
    html = html.replace(/\*\*(.*?)\*\*/gim, "<strong>$1</strong>");
    html = html.replace(/\*(.*?)\*/gim, "<em>$1</em>");
    // Code blocks
    html = html.replace(/```([\s\S]*?)```/gim, "<pre><code>$1</code></pre>");
    // Inline code
    html = html.replace(/`([^`]+)`/gim, "<code>$1</code>");
    // Line breaks
    html = html.replace(/\n\n/gim, "<br><br>");
    return html;
  };

  /* ==========================================================================
     INITIALIZATION ON DOM LOAD
     ========================================================================== */
  document.addEventListener("DOMContentLoaded", () => {
    initDepthRail();
    initCinemaPlayer();
    initExcavationSlider();
    initStoryboardGallery();
    initPipelineTabs();
    initDocsViewer();
  });
})();
