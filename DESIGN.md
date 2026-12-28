---
name: Kraken
description: Self-hosted control panel for a personal game-server fleet — professional telemetry in an abyssal world.
colors:
  abyss-floor: "#050d14"
  abyss-mid: "#071521"
  abyss-panel: "#0a1e2c"
  abyss-void: "#02090E"
  depth-shallow: "#0d3340"
  depth-upper: "#082530"
  depth-lower: "#04141B"
  trench-upper: "#030d16"
  trench-mid: "#04121d"
  upwelling-violet: "#2a2033"
  sodium-lumen: "#ffc266"
  ember-gold: "#d99a3c"
  surface-light: "#FFD79A"
  status-ok-gold: "#d8b46a"
  spectrum-deep-teal: "#1a7a6d"
  caution-violet: "#9d8cff"
  crisis-magenta: "#ff4d9d"
  sand-primary: "#f5dfc1"
  sand-secondary: "#b6a894"
  sand-faint: "#7d7160"
typography:
  headline:
    fontFamily: "Archivo, Segoe UI, sans-serif"
    fontSize: "clamp(19px, 1.5vw, 34px)"
    fontWeight: 700
    letterSpacing: "0.04em"
  title:
    fontFamily: "Archivo, Segoe UI, sans-serif"
    fontSize: "clamp(22px, 1.9vw, 40px)"
    fontWeight: 700
    letterSpacing: "0.05em"
  body:
    fontFamily: "Archivo, Segoe UI, sans-serif"
    fontSize: "clamp(12px, 0.82vw, 16px)"
    fontWeight: 400
  data:
    fontFamily: "Spline Sans Mono, Consolas, monospace"
    fontSize: "clamp(20px, 1.7vw, 40px)"
    fontWeight: 500
  label:
    fontFamily: "Archivo, Segoe UI, sans-serif"
    fontSize: "clamp(11px, 0.72vw, 14px)"
    fontWeight: 600
    letterSpacing: "0.22em"
  rack:
    fontFamily: "Archivo, Segoe UI, sans-serif"
    fontSize: "11px"
    fontWeight: 600
    letterSpacing: "0.26em"
  wire:
    fontFamily: "Spline Sans Mono, Consolas, monospace"
    fontSize: "10px"
    fontWeight: 500
    letterSpacing: "0.08em"
rounded:
  sm: "3px"
  md: "4px"
  lg: "6px"
spacing:
  sm: "clamp(10px, 1.3vh, 20px)"
  md: "clamp(12px, 1.3vh, 20px)"
  lg: "clamp(16px, 1.6vw, 30px)"
  xl: "clamp(18px, 1.8vw, 40px)"
components:
  panel:
    backgroundColor: "{colors.abyss-panel}"
    textColor: "{colors.ice-text}"
    rounded: "{rounded.lg}"
    padding: "clamp(12px, 1.6vh, 24px) clamp(16px, 1.6vw, 30px)"
  chip-running:
    backgroundColor: "rgba(255, 194, 102, 0.09)"
    textColor: "{colors.sodium-lumen}"
    rounded: "{rounded.sm}"
    padding: "3px 10px"
  chip-stopped:
    textColor: "{colors.sand-faint}"
    rounded: "{rounded.sm}"
    padding: "3px 10px"
  button-ghost:
    textColor: "{colors.sand-secondary}"
    rounded: "{rounded.md}"
    padding: "clamp(8px, 1vh, 14px) clamp(12px, 1.2vw, 22px)"
  chip-agent-update:
    backgroundColor: "rgba(157, 140, 255, 0.05)"
    textColor: "{colors.caution-violet}"
    rounded: "{rounded.sm}"
    padding: "3px 9px"
  chip-agent-update-hover:
    backgroundColor: "rgba(157, 140, 255, 0.12)"
    textColor: "{colors.caution-violet}"
    rounded: "{rounded.sm}"
    padding: "3px 9px"
  control-start-waiting:
    backgroundColor: "rgba(157, 140, 255, 0.08)"
    textColor: "rgba(157, 140, 255, 0.8)"
    rounded: "{rounded.md}"
    padding: "14px 10px"
  build-status-available:
    textColor: "{colors.caution-violet}"
---

# Design System: Kraken

## Overview

**Creative North Star: "The Instrument Room at Depth"**

Kraken is a professional operations surface that happens to sit at the bottom of the sea. The seriousness comes first: dense, tabular, glanceable telemetry engineered for a 10ft read on screens from 1080p to 4K. The atmosphere comes only from light and depth — grounds graduate from shallow blue-green into near-black like a water column, panels are lit faintly from within, and one sodium gold is the only light source on the surface. Nothing is illustrated; no creatures, no metaphor imagery. The sea is a palette and a physics of light, never a costume.

The pane is singular: one full-bleed screen, no sidebar, no top navigation, no routes. Everything drills in through full-screen overlays and returns. The fleet itself scrolls — identity and event stream stay pinned while the deck between them grows with the estate — but the page never does. Density is a feature — wider viewports show more, not bigger.

**Key Characteristics:**
- One light source: sodium gold carries "alive"; its absence carries "stopped".
- Depth gradients instead of decoration; glow instead of ornament.
- Live data everywhere: charts breathe, numbers tick, staleness is visible.
- 10ft legibility: primary numerals are huge, labels are tracked caps, everything tabular.

## Colors

A two-family palette: abyssal blue-green grounds and a single living sodium gold, with violet and magenta held in reserve as semantics. The grounds stay cold and the light stays warm, so temperature alone separates "alive" from "everything else".

### Primary
- **Sodium Lumen** (#ffc266): the only light. Live chart lines and fills, running-state chips and dots, glowing text-shadows on primary numerals, hover accents, focus rings. It always means "alive and healthy". Alpha variants come from `--lumen-rgb`, never a hardcoded triplet.
- **Ember Gold** (#d99a3c): the bottom stop of the one gradient fill in the house, under Sodium
  Lumen on a solid button. It is never used on its own and never on text — it exists only to give
  that fill a direction to fall in, so a lit button reads as a lamp with a top rather than a flat
  swatch. It is the single exception to "alphas come from the token": a gradient stop cannot be an
  alpha of the colour it is falling away from.

### Neutral
- **Abyss Floor** (#050d14): the deepest page ground (bottom of the body gradient).
- **Abyss Mid** (#071521): panel gradient base; the middle of the water column.
- **Abyss Panel** (#0a1e2c): panel gradient top; the shallowest surface on screen.
- **Sand** (#f5dfc1): primary text and numerals (carried the name *Ice Text* through earlier drafts of this file, which fought the warm family it belongs to); carries 30% of the sodium accent, so no white on the page reads as foreign. Never pure white.
- **Sand Secondary** (#b6a894): secondary text — always warm-tinted, never gray.
- **Sand Faint** (#7d7160): labels, tertiary text, stopped-state text.
- **Edge** (rgba(255,194,102,0.16)): the universal 1px border; a gold-tinted hairline, never a gray line.

### Ambient backdrop (carried over from the existing Kraken panel)
- **Abyss Void** (#02090E): the page's deepest ground beneath the depth gradient.
- **Depth Gradient** (#0d3340 0% → #082530 34% → #04141B 64% → #02090E 100%): the fixed water-column backdrop. The stops are uneven on purpose - the top third is the lit shallows and gets a third of the height, while the dark two thirds fall away slowly, which is what makes the page feel deep rather than merely dark.
- **Surface Light** (#FFD79A at low alphas): god rays and the breathing surface glow; backdrop only, never UI chrome.
- **Trench Ground** (#030d16 0% → #04121d 55% → #02090E 100%) with **Upwelling Violet** (#2a2033,
  a radial `100vw 70vh at 50% 130%` fading to transparent by 60%): the *second* backdrop. Every
  full-screen surface that opens over the pane — the drill-in overlay and the whole sheet family —
  drops this in place of the page's water column. Read the two side by side: the page gradient is
  lit from above and travels 0d3340 to void across four stops, while this one starts already dark,
  barely moves, and puts its only light *below the fold*, rising from 130% of the viewport height
  (see The Lit-From-Below Rule).

### Semantic (reserved)
- **Status Gold** (#d8b46a): healthy-zone data (e.g. RAM under 50%); pairs with position/pattern, never color alone. Also 2xx in the audit log.
- **Caution Violet** (#9d8cff): warning zone (50%+ RAM, warning events). Also 4xx in the audit log and the api reference, and the `no auth` mark on an unauthenticated route, and a **closed port on a running server** — the one place the panel is not guarding you, which is the same reading. Also an **agent whose version has fallen behind the panel's**: the node runs, but the panel is holding fixes it cannot execute yet, so something *is* prevented and the test comes out the same way. Also a **server whose installed Steam build is behind its branch** (the build check, #392): Steam clients update themselves, so a server on the old build turns away players who already have the new one — prevented again. And the **start control while an install, update or restore runs** (`.ctl-wait`): the press is refused, so the control says so in the semantic colour rather than standing there in the start's sand.
- **Crisis Magenta** (#ff4d9d): critical zone only (75%+ RAM). Never decorative. Also 5xx in the audit log, and the `DELETE` method in the api reference — the same colour the house already spends on destroying a server.
- **Spectrum Deep Teal** (#1a7a6d): the cool end of the heat-spectrum gradient (`.occ-ghost` / `.occ-fill` on the server cards' occupancy rail, and the drill-in's cpu/mem `.heat-rail` rows), and the only green on the page. **It is the last survivor of the pre-Kraken teal palette** - every other cool accent migrated to Caution Violet, and this one was missed. Its retirement question got an answer this round: the temp gauge that first carried the spectrum left the node band, and instead of dying with it the gradient moved to the players readout — where the left-to-right scale reading is the whole point (an empty server sits at the cool end; a filling one climbs into the light and past it). The fourth hue keeps its keep.

### Named Rules
**The One Light Rule.** Sodium gold is the surface's only light source and always means "alive". Violet and magenta appear only as semantics, never as accents. A stopped thing loses its light; it is never painted crisis-magenta for being off. Losing the light is the whole statement in that case - a stopped server dims and says nothing further. But **a thing that is off is not the same as a thing that blocks something else**: a closed port on a running server is not dim, it is a condition, and it takes Caution Violet. The test is whether anything is prevented. Nothing is prevented by a server you chose to stop; a player is prevented by a closed game port. And a **finished** thing is a third state again: a completed setup step keeps its colour and gives up its glow. It is not live, so it must not pulse; it is not off, so it must not dim. Solid gold with no bloom is what "done" looks like, and it is what lets one glow on the rail mean *here*. And a **resting** reading is the same statement spent on a number rather than an object: a metric whose fresh sample is exactly zero gives up its ink, because an all-zero board of lit numerals reads as a dead fleet when it is only an idle one — see Metric for the three boundaries that keep that honest.
**The Violet Pulse Rule.** Motion in the gold family means *alive* — a live dot, a packet crossing the channel, a meter taking a sample. So a thing that moves to ask for **action** must move in the semantic colour instead, never in the light: the agent-update chip sweeps in Caution Violet, and a gold pulse spent on an errand would make "alive" and "attend to me" the same signal. The finished-step clause above is unchanged — a completed step is not asking for anything, so it still must not pulse at all. Three constraints come with the licence, and they are what keep an attention pulse from becoming an alarm: the element's **geometry must not change** (light moves across or around it, so the pointer never chases a target that is resizing); pointing at it **settles** it (`animation-play-state: paused` — it has your attention, it can stop asking); and it **yields to `prefers-reduced-motion` by holding its lit state**, not by pausing mid-cycle. That last one is the one place the house parts with the ticker family's reduced-motion convention, and deliberately: a ticker paused mid-scroll is still readable, but a sweep frozen mid-pass is just a smear, and the signal has to survive the motion being switched off. A fourth constraint arrived with the chip's states: **the sweep belongs to the idle states only.** (The waiting start control, `.ctl-wait`, is the same statement from the other side: it is working, not asking, so it holds still in violet and lets its label — `updating…` — say the work is moving. Its first build swept; that was this rule broken, and it was taken out.) "Waiting for you" stops being true the instant the operator acts, so a control that is working, restarting or failed must not still be asking — and the licence is written as a *grant* to the states that sweep, never as a revocation from the ones that don't, because naming two cannot silently miss a third the way un-setting three can. And a fifth arrived when one of those busy states had something to *measure*: **an asking element's quantitative reading gets its own box.** The pushing chip's determinate fill is a second child under the same clip, not the sweep's `::after` doing double duty — one element cannot both ask and measure, and the geometry constraint is satisfied either way because the box that grows is inside the silhouette, not the silhouette itself.

**The Warm Light, Cold Water Rule.** The light is the only warm thing on screen; every ground stays abyssal blue-green. Severity moves *away* from the light on the colour wheel, so an alarm can never read as an accent.
**The Tinted Neutral Rule.** No pure grays anywhere: grounds carry the blue-green hue, text and hairlines carry the warm hue.
**The Token Channel Rule.** Any colour needing an alpha uses its `--*-rgb` channel token. Hardcoded triplets are how a palette half-migrates.
**The Whose-Fault Rule.** Where an HTTP status is shown — the audit log, and the response list on an endpoint row in the api reference — its colour comes from the status *family*, not from a verdict we invent: 2xx Status Gold, 4xx Caution Violet — the caller got it wrong — and 5xx Crisis Magenta, meaning we did. A 4xx is never painted crisis, because a mistyped password is not an outage.
**The Verb-Risk Rule.** Where an HTTP method is shown, it is lit by what the call can *do to you*, never by which verb it happens to be. A read is left unlit in Sand Faint because nothing happens; every method that writes takes Sodium Lumen; `DELETE` alone takes Crisis Magenta, because it is the only one you cannot take back. Three colours, not the five a generated reference reaches for by default — the difference between `POST` and `PUT` is already written in the word, and a hue per verb spends the whole palette saying nothing. A websocket route takes no colour at all, only the dashed edge the house uses for "different in kind".

## Typography

**UI Font:** Archivo (with Segoe UI fallback)
**Data Font:** Spline Sans Mono (with Consolas fallback)

**Character:** A workhorse grotesk carrying names and labels, with a precise mono carrying every live value. Personality lives in scale contrast and tracking, not in display flourish.

### Hierarchy
- **Headline** (700, clamp(19–34px), 0.04em, line-height 1.05): server names. The tight leading is what lets a Rack Label sit directly above the name instead of floating above it.
- **Title** (700, clamp(22–40px), 0.05em): the `h2` of every sheet and of the drill-in (`.depth-title`) — the one place a screen says what it is. The login title is its close cousin (clamp(22–34px), 0.06em). Node names are *not* Title: on a band they are the Hollow Nameplate, and panel titles are Label-scale caps, so this role appears exactly once per screen.
- **Data** (Spline Sans Mono 500, clamp(20–40px)): primary numerals — vitals, player counts; one size up on the node band's rail (clamp(22–42px), see Metric). Always `font-variant-numeric: tabular-nums`, often with a soft gold text-shadow.
- **Body** (400, clamp(12–16px)): metadata lines, event text. Mono at weight 300 for machine strings (worlds, ports, versions).
- **Label** (600, clamp(11–14px), 0.18–0.28em, uppercase): section labels and metric names, in Sand Faint.
- **Rack Label** (600, 11px, 0.26em, uppercase, Sand Secondary): the owning node above a server name — `node 01 **behemoth**`, the whole label on the same value as the metadata line beneath it, with the node name at 700 as the only mark separating it from the id. This is the one tracked-caps type that sits *above* a headline rather than beside a value, because a node contains servers and its name is a heading, not a datum. Underlined by a gold hairline at 0.15 alpha whose width fits the text plus a `clamp(20px, 3vw, 60px)` overhang, so the rule stops just past the label and never crosses the card.
- **Wire Token** (Spline Sans Mono 500, 10px, 0.08em, as authored): an HTTP method on an endpoint row. Centred in a fixed 58px pill so that every route beside them holds one left edge down the whole list — the pill is sized for `DELETE` and the short verbs sit centred in it rather than closing the gap. The only type in the house that keeps its uppercase because the source does.

### Named Rules
**The Mono Means Measured Rule.** Spline Sans Mono is reserved for values a machine produced — numbers, addresses, versions, timestamps, and protocol tokens such as an HTTP method or a route. Prose and names never use it. A protocol token is also reproduced exactly and never folded into the house lowercase: `POST /servers` is what goes on the wire, so it is what goes on the page.
**The Hollow Nameplate Rule.** The node name renders as a large outlined letterform: transparent fill, 1.4px gold text-stroke, gold drop-glow, 0.1em tracking. Server names stay solid Archivo 700. The brand wordmark on the login screen earns it too — at the same 1.4px, which the chosen value landed on independently — because that screen has no data to be the lit thing and the name takes its place. Everything else stays solid, the header wordmark included: a fixed 1.4px stroke is 2.9–4.3% of the login mark (`clamp(32.5px, 3vw, 49px)`) but 5.4–8.2% of the header one (`clamp(17px, 1.2vw, 26px)`), so repeating the declaration there would be a heavier design rather than the same one smaller. Two nameplates, no third.

## Layout

One 100vh pane, `body { overflow: hidden }`, no page scroll ever. The pane is a three-row grid (`auto 1fr auto`) whose vertical order is a water column: identity strip on top, the deck in the middle, event stream at the floor. All sizing is fluid via `clamp()` with vw/vh so 4K gains density and detail rather than magnification; 1080p is the composed floor. Grids use `gap`, never margin stacks. Wide content scrolls inside its own container, never the body.

The **deck** is the middle row and the only thing on the page that scrolls: `overflow-y: auto` with `min-height: 0`, `align-content: start`, and a thin gold-tinted scrollbar. It holds every node band (full-width, instrumented) and every server card below them, stacked at `minmax(clamp(230px, 24vh, 360px), auto)` so a card can grow past its floor but never collapse under it. `padding-bottom: 2px` keeps the last card from reading as clipped rather than scrolled.

### Named Rules
**The Pinned Ends Rule.** The identity strip and the event stream are locked by being grid rows *outside* the scroller, never by `position: sticky`. Neither of them has a background: both sit directly on the page ground, which is what keeps the water column unbroken. A sticky element stays inside the scrolling box, so cards would travel visibly *through* the wordmark and the event line — and the only fix would be giving the ends an opaque fill, which is the thing the world is built to avoid. One `1fr` row scrolls; the two `auto` rows cannot. There is no `position: sticky` anywhere in the build, and that is on purpose.

**The Instruments Line Up Rule.** A node band is an identity column and five equal instruments, and the identity column is capped: `grid-template-columns: fit-content(clamp(280px, 19vw, 400px)) repeat(5, minmax(0, 1fr))`. The track used to be `auto`, and one node carrying a long condition line — an untracked container named with its refusal — stretched its identity to half the band and crushed that band's gauges to a third of their width while the bands around it kept full-size ones. `fit-content` keeps a short identity tight and makes a long one wrap inside the cap, so every band's instruments come out the same size. The gauges are the reading, and readings line up down the deck; an identity with more to say grows taller, never wider.

Capping the band's track is only half of it, because **everything inside the cap has to wrap to fit it**. `.node-id` is a grid of its own, and its implicit column was `auto`: a nowrap child sized that inner column past the cap, and the refusal line painted 34px over the cpu meter at 1280px. So `.node-id` declares `grid-template-columns: minmax(0, 1fr)` with `min-width: 0`, and its contents give way: condition lines wrap (`.node-cond { overflow-wrap: anywhere }`), a refusal wraps rather than clips (`.nc-fail { white-space: normal; overflow-wrap: anywhere }` at `max-width: 42ch`), and a node name — the server allows 64 characters — wraps too (`.node-name { overflow-wrap: anywhere; min-width: 0 }`). The two doors are the exception that proves it: their labels do not break (`.node-actions .prefs-open { white-space: nowrap }`), so where the pair does not fit side by side it stacks (`.node-actions { flex-wrap: wrap }`). The cap's 280px floor exists for them — at 240px each button broke its label over two lines. Measured on the mock: at 1280px and 1536px viewports the column (280px, 292px) is still narrower than the pair plus its padding and the pair stacks; at 1920px (365px) they sit side by side.

## Elevation & Depth

Depth is atmospheric, not stacked: panels carry a top-lit vertical gradient (Abyss Panel → Abyss Mid) plus a deep soft shadow (`0 18px 50px rgba(0,0,0,0.45)`) and a 1px inner top highlight (`inset 0 1px 0 rgba(255,194,102,0.07)`). Hover raises a surface by 1px translate and warms its border toward the lumen — light response, not shadow growth.

### Shadow Vocabulary
- **Depth** (`0 18px 50px rgba(0,0,0,0.45), inset 0 1px 0 rgba(var(--lumen-rgb), 0.07)`): resting panels. The inset top lip is part of the shadow, not a border - it is the surface catching the light from above.
- **Glow** (`0 18px 50px rgba(0,0,0,0.5), 0 0 30px rgba(var(--lumen-rgb), 0.06)`): hovered/active live surfaces. The ambient shadow *darkens* as the glow arrives, so the surface reads as lit rather than raised.
- **Lifted** (`0 18px 50px rgba(0,0,0,0.51-0.55), inset 0 1px 0 rgba(var(--lumen-rgb), 0.07-0.084)`): overlays that float above a panel - the select picker and the modal card. Same geometry as Depth with both terms scaled ~1.13x, so a floating layer is the resting surface turned up rather than a new material.

### Breakpoints
Two widths, and no relationship between them. Everything else is fluid:
the layout is composed against the 1080p floor Layout commits to and scales by `clamp()`
above it, so a
breakpoint here is always a specific structural failure being caught, never a device class.
- **1100px (max-width), four queries:** the deck reflow, and three other structures that fail at the same width — the drill-in body (`.depth-body`) and the split preferences sheet (`.prefs-body.pb-split`) go to one column, and the step rail's labels drop (`.wz-lbl`). In the deck itself the node band stops being an identity column beside five instruments: the identity takes a row of its own (so the 280px cap no longer applies), the instruments become an auto-fit grid of meters on a 190px floor, and the rail's hairline dividers give way to gutters again (see Metric); a server card drops to two columns. Only at **640px** does the band become a single column.
- **640px (min-width):** an opt-in, gating the data-directory field's `grid-column: span 2`. It is a `min-width` rather than a `max-width` because `auto-fit` manufactures a second track for a spanning item even when only one track fits - ungated, a 380px viewport got tracks of 210px and 108px and every other row in the sheet was squeezed by a field that only needed room on wide screens. The revive sheet added the gate's second member, `.ns-grid > .cfg-row.ns-wide` (`grid-column: 1 / -1`), for a row whose value is a sentence — see Revive Sheet.
- **640px (max-width):** the wizard's own two-column config grid (`.cfg-2`) collapsing to one. The same number in the opposite direction, and deliberately not folded into the rule above: one is a field asking for room it can only use when there is room, the other is a fixed two-track grid that has to stop being two tracks. Sharing a number is a coincidence, and writing them as one query would make the next person believe it is a system.

### Named Rules
**The Light-Not-Lift Rule.** Interaction feedback is a change of light (border, glow, brightness), never a bigger drop shadow.
**The Lit-From-Below Rule.** The page's water column is lit from above; anything that opens over
it is lit from beneath. A drill-in and every sheet replace the backdrop with the trench ground,
whose only light is an Upwelling Violet radial rising from 130% of the viewport height — below the
fold, off screen, inferred. That is the whole reason a full-screen surface reads as *further down*
rather than stacked on top, and it is done with a light source rather than a scrim: a scrim would
say "something is in front of this", and the house needs it to say "you have descended".

**The Topmost Closes Last Rule.** When one full-screen surface replaces another, the surface on top closes *after* the one beneath it has finished opening — never in the same tick. Every member of this house wipes with a 0.65s `clip-path` circle, so two of them transitioning at once means the viewer sees through one into the other mid-flight: during the Postgres restart the interstitial and the login screen were both mid-wipe and both partly visible. Open the lower one first, hidden behind the upper, then let the upper wipe away to reveal a screen that is already fully there. The reveal is free; the overlap is the bug.

## Shapes

Quiet rectangles with 6px outer radius (4px for controls, 3px for chips), 1px gold-tinted hairline borders, no other decoration. Capacity and meter bars are 6px tall with 3px radius. Status dots are 7–9px circles that glow when live. No pills except status chips; no cut corners; no outlines heavier than 1px.

## Components

### Panels / Bands
- **Corner Style:** 6px
- **Background:** linear-gradient(180deg, #0a1e2c, #071521)
- **Border:** 1px Edge; **Shadow:** Depth (+ inner top light)
- **Hover (interactive bands):** border to rgba(255,194,102,0.42), Glow shadow, translateY(-1px)

### Status Chips
- **Running:** gold text on rgba(255,194,102,0.09), 1px gold border, glowing 7px dot, uppercase 0.2em label.
- **Stopped:** Sand Faint text, hairline sand border, hollow dot. The whole parent band drops to 72% opacity.

### Node Condition (`.node-cond`)
An extra `.node-meta` line in the band's id cell, stating something true of the node that its
vitals cannot show. A band may carry more than one, so the layout and the key / value / separator
bits are shared: `.nc-k` is the 0.8em/0.18em Archivo caps key in Sand Faint, `.nc-v` the mono 300
values, `.nc-sep` whatever glyph divides them. **At most one value per line takes `.nc-v.act` and
its Caution Violet** — the one you would act on. The version being moved *to*, the containers
nobody is tracking; everything else in the line is context, and colouring context spends the
semantic for nothing. A line that only reads — Removals Owed, the plain containers line with its
stopped count — takes none.

The lines live inside the identity column's cap, so a long one wraps (`.node-cond { overflow-wrap:
anywhere }`) instead of widening the column — see The Instruments Line Up Rule.

A condition is not the node being unwell, which is why none of this touches Status: the node is
online, and something about it nevertheless needs attention. Four members so far — Agent Drift,
Container Drift (with its plain form, the stopped count), Removals Owed and Updates Available below
(see Build Check).

### Agent Drift (panel newer than the node's agent)

A **Node Condition line** in the band's id cell, not an object of its own: `agent` as the key, then
the two versions either side of a `&rarr;`, then the action. Only the version being moved **to**
takes `.nc-v.act`; the one the node is on is a fact and stays Sand Faint. It states itself as a line because the id cell is
already where what-this-node-*is* gets said — a badge beside the display name would have spent a
new silhouette on a sentence that fits the ones already there, and the name is the band's loudest
element, so anything docked to it competes with the one thing that identifies the row.

The action is a `.ad-go` chip: 0.76em/0.2em caps in Caution Violet, `3px 9px` on a 3px radius, and
**lit at rest** — a 0.5 violet border on a 0.05 ground. That is a deliberate departure from the
Ghost Button rule, and the reason is that this control exists only when there *is* an update: a
list of eight of them cannot happen, and "unlit until pointed at" would hide the one thing the chip
is there to say. It stays a ghost in every other respect; see the One Committing Control Rule for
why the band's update affordance is not a lamp.

Its motion is a **clipped traversal**, not a throb: a `::after` at `width: 55%` carrying a
`linear-gradient(100deg, …0, …0.34, …0)` violet highlight crosses the chip once per 3.6s
(`translateX(-160%)` → `260%` at the 45% mark, then a long wait) under `overflow: hidden`, so the
light is masked to the chip's own box and the chip's geometry never moves. The long tail matters as
much as the pass: a fleet parked on a second monitor gets a signal it can ignore between sweeps
rather than something strobing at the edge of vision. Hover pauses it, focus takes the house's 2px
violet outline, and `prefers-reduced-motion` drops the sweep and holds the lit state (0.6 border,
0.12 ground). All three behaviours are required by The Violet Pulse Rule.

**The chip's five states.** The line always carries exactly one `st-*` class, which is what lets
the sweep be granted rather than revoked (see above). The chip's label always names what clicking
it *does* — never the state it is in, which the line already says.

| state | class | sweep | chip label | what it means |
| --- | --- | --- | --- | --- |
| rest | `st-rest` | yes | `update` | the panel is newer; the action is available |
| ahead | `st-ahead` | yes | `match panel` | the **agent** is newer, after a panel rollback: the action downgrades it, so `update` would be a lie |
| pushing | `st-pushing` | no | `pushing…` | the Panel is streaming the binary; the chip is disabled and carries a determinate fill |
| restarting | `st-restarting` | no | `restarting…` | the agent took the binary and is rebooting into it; disabled, and held with no timeout |
| failed | `st-failed` | no | `retry` | the reason is on the line and takes the act colour |

**`pushing` measures itself.** The chip carries a second box for it — `.ad-fill`, an
absolutely-positioned first child under the same `overflow: hidden`, with the label moved into a
positioned `.ad-lbl` sibling so it paints above the fill rather than being washed over by it.
Two jobs, two elements: the `::after` is the sweep and says "something is waiting for you", and
the fill is a reading. Its width is `var(--push-pct, 0%)` under `.agent-drift.st-pushing` **only**,
with `transition: width 0.3s linear` — a 17MB push over a switch is two poll ticks, and without the
transition the bar is one frame at 0 and one at 100. Reading the var nowhere else means a stale
`--push-pct` left on the line cannot paint a bar after the push ends, and a preflight that failed
before sizing (`bytes_total === 0`) sets no var at all, falling through to the `0%` default instead
of lying with a full one. Position is the quantitative channel and the label stays qualitative:
a percentage ticking inside a 9px tracked-caps chip is noise, and the operator's actual question is
"is it moving". The Violet Pulse Rule still holds — the chip's geometry never changes, only the
light inside it — and under `prefers-reduced-motion` the fill keeps its width and drops the tween.

Two of those are worth their reasoning. **`ahead` keeps the action** rather than going
information-only: a mixed fleet after a panel rollback genuinely needs it, and the arrow in the
line is already honest about the direction. And **`failed` hands the act colour to the reason** —
the target version gives it up, because one value per line carries the colour and in that state
the reason is the thing to act on. The reason itself has two sources rendered identically: the
job's error (the push refused) and `last_update_error` (the agent rolled back after restarting,
which reaches the panel through the node record and had previously been rendered nowhere at all).

`restarting` is deliberately unbounded. The outcome is not the job's to report: either the drift
line dissolves because the node came back on the new build, or `last_update_error` appears. Both
arrive from the node record, and a timeout here would only let the UI guess ahead of it.

### Container Drift (the panel has lost track of a container)
A Node Condition line reading `containers · 3 running · 1 untracked`, where the surplus takes
`.nc-v.act`. The two numbers come from opposite directions and that is the whole value: `3 running`
is the **agent's own count** of its `kraken.managed` containers, adopted into the node record on
reconcile, and the tracked figure is the servers the *panel* has placed here. Everything else in
the panel reasons from its own rows outward — `reconcileOnce` walks its records and asks the agent
about each — so this is the one place the question runs the other way, and the only way an
untracked container can ever be seen.

It exists because that state is reachable: a server retired while its node is unreachable leaves
its container on the host until the queued removal lands (see Removals Owed), and an agent call that
never answered can leave one behind for good. Nothing else would ever notice. Caution Violet is the right band for it by the closed-port test — the node is
perfectly healthy, but something on it is outside what the panel is guarding, and a surplus
container is holding memory and ports the scheduler believes are free.

A **deficit** reads the same way and is not an error either: containers stopped behind the panel's
back. The line names whichever direction is true rather than assuming a surplus.

**The stopped count sits beside the running one.** `containers · 2 running · 1 stopped`: the
containers the agent reports that are not running, in plain `.nc-v` like the running count and
never `.act`. A stopped container is a condition, not a fault — nothing is prevented by it, and
nothing on this line lifts into the light. With drift it takes the middle place, `3 running · 1
stopped · 1 untracked · …`, and the surplus keeps the line's one act colour. Without drift the line
still stands once a stopped container exists, so an empty `docker ps` is explained where the
operator first looks; that line carries the semantic class `.containers-plain` instead of
`.container-drift`, because it is a reading and not a drift, and it needs no styling of its own
beyond what every `.node-cond` line gets. It names no servers: the count is a node-wide total, and
which server has no container is the drill-in's answer, not this line's.

**The line names the containers and offers each its retire.** An untracked container is printed on
the line as a `.nc-name` — mono 300 in Sand Faint, so it reads as context beside the count — spelt
the way the Panel makes it, `kraken_` plus the id's first eight (`kraken_f4030778…`), with the full
name and id in the title. The id column used to size to its content, and a whole UUID pushed the
instruments into each other; it is capped now (The Instruments Line Up Rule), and the short name
still keeps the line from wrapping around a string nobody reads whole. Each name is followed by its own `.nc-go` chip reading `retire`
(0.76em/0.2em caps in Caution Violet, `3px 9px`, 3px radius, a 0.5 border on a 0.05 ground — the
Locked Node's chip), and it carries **no sweep**: a sweep says "a build is waiting for you", which
is not true of a container nobody asked for. The sweep is the agent update's alone. **Past three
names the line carries one `retire all` chip** instead of a row of them, and the roll call stays in
the title. The count keeps the line's one act colour; the names are context.

**Any condition may carry a refusal.** `.node-cond .nc-fail` — generalised from
`.agent-drift .nc-fail`, which it replaces — is the answer where the eye already is when the node
says no: Caution Violet at `max-width: 42ch`, the same measure the ticker family uses, the whole
sentence in the title. It **wraps rather than clips** (`white-space: normal; overflow-wrap:
anywhere`): the message is the reason for the refusal, and an ellipsis cut the reason off — while
`nowrap` also forced the capped identity column wider (see The Instruments Line Up Rule). The retire of an untracked container is refused the same way
an update push is (`retire · node did not answer within the time allowed — the action may still be
completing`). One rule, one measure.

### Removals Owed (a node still owes a removal)
A Node Condition line reading `removals · 1 pending`, in which **nothing takes the act colour**:
`.removals-owed .nc-v` is the plain value ink (`--ink-3`, Sand Faint), and the roll call —
`dragonwilds-02 (retry in 40s · could not reach the node's agent)` — is in the title. It appears
when a server was retired while its node could not be reached: the row is already in the retired
group, the world and config are still on the host, and the Panel is retrying the removal. That is
the whole reason it is a reading and not a condition to act on — the Panel is already doing the only
thing there is to do.

**The Pending Is a Reading Rule.** A count of work the Panel is already retrying is a reading, never a control. It wears the plain value ink, offers no chip and takes no Caution Violet: the semantic colour asks for an act, and there is none to ask for. A pending count that turned violet would put the operator to work on something that will finish by itself.

### Build Check (the server's Steam build, #392)
The Panel compares the build in each server's Steam manifest with the build its branch ships now, and
says what it found in four places, all in the same two voices: **plain ink when current, Caution
Violet when a newer build is waiting.**

- **The drill-in's build line** (`.depth-build`): its own line closing the drill-in header,
  right-aligned under the state/uptime/players/port/ver meta it belongs with, in that meta's mono
  300 at the same size. `build <b>25630937</b>` (the id in the value ink, `--ink`, 500), then the
  status in `.bs` — Sand Faint (`--ink-3`) for `current · checked 3h ago`, `.bs.avail` Caution
  Violet for `update available · 25805654 · start to apply` or the mid-update `→ 23204410 ·
  updating now` — then a `.mini-act` **check** that asks Steam again. It is a line of its own
  because the longest status would otherwise squeeze every meta field onto two lines; the header
  wraps (`.depth-head { flex-wrap: wrap }`) and the line takes `flex-basis: 100%` with a negative
  top margin of one header gap, so it reads as the meta's second row rather than a new block. At phone width (≤640px) it wraps and starts from the left instead of pinning right.
- **The server card** ends its `.srv-meta` line in `· update available` (`.srv-upd`, Caution
  Violet). Nothing on a current server's card: current is the resting state and says nothing.
- **The node band** carries **Updates Available**, a Node Condition line `updates · 1 available`
  whose count is the line's one `.nc-v.act` and whose title names the servers and both builds
  (`dragonwilds-01 · 25630937 → 25805654`). It counts the node's servers that are behind; no line
  when none are.
- **The top bar** holds the fleet-wide count, `1 update available` (`.top-upd`, Caution Violet),
  first in `.top-right` before `live · ping`, with the servers in its title. Absent at zero.

A server whose build cannot be compared (the node was unreachable, the Agent predates the check, the
spec is not a Steam install) shows no status word at all rather than a third colour: unknown is not
a condition anyone can act on.

**The Old Build Turns Players Away Rule.** An available build is a condition, not news: Steam clients update themselves, so a server left on the old build refuses the players who already have the new one. That is the One Light Rule's test coming out "prevented", which is why it takes Caution Violet everywhere it appears and why a current build takes nothing — the absence of the word is the all-clear.

### Locked Node (cordon)
**"Lock" is the operator's word; `cordon` is the API's.** The panel says lock, `POST
/nodes/{id}/cordon` says cordon, and that split is deliberate — do not reintroduce "cordon" into
the interface. What it means: the scheduler places no new servers here. Nothing already running is
touched, which is the whole reason it is not destructive — no crisis colour, and no confirmation.

Two halves, deliberately different in kind:

- **The mark** — a 21px drawn padlock (`.node-lock`) beside the display name, Caution Violet with
  the house's 8px bloom. An indicator, never a control. Its entire job is that a node you locked
  three days ago and forgot cannot look identical to one you did not, which is why it rides the
  name: that is where the eye already lands when scanning the fleet. The stroke is **1.2 on a
  6-unit body** — about 20%. That number is load-bearing: the first draft was 1.6 at 15px (27%),
  which closed the interior to under 2px and read as a solid blob. A drawn glyph has to keep its
  interior, and going bigger alone does not fix it — SVG scales stroke proportionally, so the size
  and the weight had to move together.
- **The control** — `.lock-node`, a full-size ghost in the node-settings footer sitting beside
  `delete node`, so the two node-lifecycle controls group at one end and the hairline `.acts-split`
  already draws separates both from `close` and `save & apply`. Geometry comes from
  `.cfg-btn.ghost`; `.lock-node` adds only the glyph layout, and `.on` the locked state's Caution
  Violet (0.5 border on a 0.05 ground).

Locked takes the condition colour by the closed-port test: the node is perfectly healthy, and
something is nevertheless prevented. That it is *intended* — a hold you put there yourself, unlike
version drift or a closed port — does not change what the colour is for. It does change the motion:
`.nc-go`'s chip carries no sweep, because a sweep says "something is waiting for you", which is
false of your own hold. Only the agent update sweeps.

**The status word gives way to the mark.** A node band must not say `cordoned` in its meta line and
show a padlock beside its name — the same fact twice in one cell. The glyph wins because it is the
glanceable one; the meta line keeps `online`.

### Metric (vital readout)
Label (tracked caps, Sand Faint) + huge mono value with a gold glow. Unit suffixes (`%`, `/64G`, `Mb/s`, `ms`) render in Status Gold at 0.5em. The chart zone beneath is one of the signature meters below (disk still carries the legacy gold area sparkline).

**A resting metric gives up its ink.** A value whose *fresh* sample is exactly zero takes
`.resting` — Sand Faint (`--ink-3`) with `text-shadow: none` — instead of full Sand plus the bloom.
The reason is a real misread: an idle fleet reported itself honestly (one jiffy per sampling window
on 32 cores, a NIC averaging bytes per second, nothing placed yet) and the all-zero board read as a
*dead* one. Truth should not look like failure, and the house already had the sentence for it — the
One Light Rule's "a thing at rest loses its light", spent on a number. It is not a new state:
nothing is prevented by an idle node, so nothing here takes Caution Violet, and the glow is simply
reserved for numbers that are alive.

Three boundaries make it honest. **Unknown stays the em-dash** — "the host cannot report this" is a
different sentence from "this is zero", and it keeps its blanked chart. **A stale zero must not
dim as resting**, because "the number stopped arriving" is not "the number is zero". And it applies
to **rates only** — cpu and network. Memory and disk are levels, and an empty level is a fact about
capacity rather than a thing at rest. The test the app applies is what the operator *sees*: cpu
dims when the reading rounds to `0`, network when it formats to `0.0`, not when the underlying float
happens to be zero. The unit suffix keeps its Status Gold either way; the scale the reading is
measured against did not stop being true.

**On the node band the five metrics are one rail** (accepted from live, mock round 2026-09-25).
The band's `column-gap` drops to 0 and the gutters between meters become hairline dividers:
`border-left: 1px solid rgba(var(--lumen-rgb), 0.12)` on each `.node-band > .metric`, padded
`0 clamp(10px, 1vw, 18px)`. The first metric after `.node-id` (`:nth-child(2)`) takes a transparent
divider and no left padding — the identity column's own `var(--edge)` border already draws that
seam, and the identity keeps its distance with `margin-right: clamp(14px, 1.6vw, 34px)` in place of
the gap — and the last takes no right padding. The rail sits on the band's centre line
(`align-items: center`, each metric `align-self: center` at `gap: 5px`), the numeral steps up one
size to `clamp(22px, 1.8vw, 42px)` from the base `clamp(20px, 1.7vw, 40px)`, and every chart zone
is 1.35× the band's own base meter height, `clamp(30px, 4.5vh, 62px)` (see the Dot-matrix history
meter). It is the band's alone: server cards keep
their own meter sizing (`.srv-chart`). Below 1100px the wrapped rail is rows of meters again, so
it gets its gutters back — `column-gap` returns, dividers and padding go, and the identity's
margin with them. **The structure is load-bearing:** the `:nth-child(2)` rule assumes the band's
direct children are `.node-id` and then the five `.metric`s with nothing between them. Anything
inserted there puts a divider in front of the first meter.

### Label-Value Row
The smallest readout in the house and the one to reach for first: tracked caps in Sand Faint on
the left, the value as mono tabular `<b>` in Sand on the right, pushed apart by
`justify-content: space-between` on one line. The label is uppercase with 0.12em tracking and the
value explicitly cancels both (`letter-spacing: 0`, `text-transform: none`) — a machine value is
never tracked, per the Mono Means Measured Rule. A `.railed` variant swaps to a
`74px 1fr auto` grid when a run of rows needs its values to line up in a column instead of each
finding its own right edge. Three readouts, one ladder: this row for one fact, **Metric** for a
vital worth a glow, the **dot-matrix meter** for a fact with a history.

### Dot-matrix history meter (signature)
The house chart: a row of dot columns (`--cell: 6px`, `--dot: 2.4px`), each column one sample, scrolling left as new samples arrive; the newest column glows (`.now`). History fades toward the left via mask — except on the node band's rail, where the mask is dropped (`mask-image: none`): a rail reads as one continuous instrument, and a fade at every divider would cut it into five. On that rail the track is `calc(clamp(30px, 4.5vh, 62px) * 1.35)` tall with `--cell: 6.5px` and `--dot: 2.6px`, and the packet channel (`.chan`) and the disk sparkline's canvas take the same ×1.35; server cards keep `clamp(26px, 4vh, 54px)`. Track length is **72 columns** on both node bands and server cards: at `flex: 1` the columns stretch to fill the cell, so a count near the cell's own pixel width is what makes the ridge read *dense* — 48 stretched across a wide band cell left the dots widely spaced and sparse. 72 fills the width as a near-solid ridge that still shows its per-sample grain (raising it further, ~96, closes the grain into a solid bar; lower, ~48, spaces the dots out again). **Zone-coded variant** (`.zone-track`): columns recompute their color live — Status Gold below 50%, Caution Violet 50–75%, Crisis Magenta above 75% — with faint threshold guide lines at 50/75.

`--lvl` drives both the column's fill height *and* its zone color, which is why the sample band matters as much as the styling: a track whose values never leave one zone renders as a single-color block at a single height, and the chart stops being a chart. Both the seeded history and the live walk must span a threshold, and a walk with hard clamping will not do it — it piles up against whichever bound it drifts into. Mean-revert toward the middle of the band instead. The last column carries `.now` permanently, because the tick shifts values *between* columns rather than moving elements.

A metric that is not naturally a percentage joins the zone track by declaring a full scale and mapping into it: the node band's **link** readout (the Panel→Agent telemetry round trip) walks in track units on a 0–20ms scale, so the standing 50/75 guides land at 10ms and 15ms — the point where a LAN link stops being boring — and only the numeral converts back to milliseconds. A healthy link renders as a low quiet ridge, and that is the reading, not a dead meter; on an idle node it is the one readout that keeps ticking, because the Panel polling is exactly what distinguishes a node at rest from a node that is gone.

### Occupancy heat rail (players)
An 8px rail under each server card's player count carrying the full heat spectrum (Spectrum Deep Teal → Sodium Lumen at 45% → Caution Violet at 76% → Crisis Magenta at 95%) as a faint ghost (0.18), with a solid fill clip-pathed to players/capacity (`--pct`) and a 2px Sand edge line glowing at the reading; fill and edge both ease on the house `1.2s cubic-bezier(0.22, 1, 0.36, 1)`. The gradient is anchored to the scale, so a filling server expands out of the cool end, through the light, and into violet/magenta territory — occupancy is the one level where "hot" is something the operator can feel, which is why the spectrum keeps its keep here after the temp gauge left the node band. An **offline card keeps the bare track** — no ghost, no fill, no edge — because no players is not a temperature. It replaced the plain gold capacity bar, and that bar's doctrine carries over: the rail means quantity-of-capacity, a scale being read, never health.

### Packet channel (network)
A bordered lane between `wan` and `lan` endpoint tags; gold packet dots animate across (translateX keyframes over container-query width), bigger dots = bigger packets and slower travel; return traffic dimmed. Whole-channel rate (`--rate`) scales with live Mb/s.

### Game art layer (server cards)
Each server card carries its game's key art as `.srv-art` — an absolute paint layer (zero layout impact) in **abyssal duotone**: `grayscale(1) sepia(0.5) hue-rotate(125deg) saturate(1.6) brightness(0.55)` at 0.5 opacity under a `.srv-shade` legibility gradient. Stopped servers desaturate fully and drop to 0.25.

### Drill-in overlay (server depth)
Full-screen fixed overlay opening with a circular clip-path plunge from the click point; SURFACE button and Esc return. The header is the SURFACE button, the server's name and the right-aligned meta row, closed by the build line (see Build Check). Layout: live console (left, streaming mono log with severity colors — and a system voice, `.sys`, for the lines Kraken writes about an install or update itself: Sand Faint body with the `[panel]` / `[kraken]` tag alone in Lumen, so the installer's own output stays the louder voice — sharing its tab strip with settings and the file listing) + side column of press-travel controls (stop/restart, or start when stopped; while an install, update or restore runs the start control is `.ctl-wait`: inert and disabled, in Caution Violet rather than the start's sand, the press travel and hover brightening gone, its label saying what is happening — `updating…`, `installing…`, `restoring…` — the way the agent-update chip says `pushing…` while it works, and like that chip it holds still: a working control does not sweep (The Violet Pulse Rule)), player roster with kick, vitals, the network ledger, backups, schedules, access (see Access Block), share links (see Share Links Block), and the danger block. Per-server data; a stopped server shows a dark room. The file listing is a mono ledger of `.f-row`s — folders in the light, files in Sand Secondary, size and date right-aligned in Sand Faint — with upload in its footer and a revealed `download · delete` pill cluster per row (see Destructive Control, The Revealed Pill Rule).

### Solid Button (the one lit control)
The house's only filled control, and the only place the palette inverts: Abyss Floor text on a
Sodium Lumen → Ember Gold gradient with no border, plus a `0 6px 20px rgba(--lumen-rgb, 0.25)`
lumen-tinted cast beneath it. Everything else on screen is light on dark; this is dark on light,
which is what makes one per surface enough. It appears at two sizes off the same recipe — the
sheet-footer control (`.cfg-btn.solid`, 11px/0.24em, 10x18 padding) and the standalone action
(`.bk-big`, 12px/0.26em at 700, 13px all round) — and both press with `translateY(2px)` on
`:active` rather than a shadow change, because a lamp you push should move.

**The One Committing Control Rule.** One filled control per surface, and it is the one that
commits. A screen with two solid buttons is a screen that has not decided what it is for; every
other action on it takes a ghost. This is the One Light Rule spent on controls instead of data.

Its disabled states are deliberately not the same: the footer control keeps its gold and drops to
`opacity: 0.4` with `filter: none`, while the standalone one goes `grayscale(0.5) brightness(0.7)`.
The first sits in a row of controls where a grey button would read as missing; the second stands
alone, where a still-gold button would read as pressable.

### Ghost Button ("open" affordance)
Tracked-caps label + drawn SVG stroke icon (1.5px, round caps), 1px Edge border, 4px radius. Unlit at rest, always: a list of eight of them lit would spend more light than any screen here earns.

The one documented exception is the agent-update chip, and it earns it by **existing conditionally**: it is rendered only when the panel is newer than the node's agent, so the "eight of them lit" case cannot arise, and an unlit chip would suppress the only fact it was added to carry. The test for any future exception is that same one — not "this action is important" (every action's owner thinks so), but "this control is absent whenever it has nothing to say".

How it lights depends on whether its **parent is the target**. On a server card the whole card is the thing you are opening, so hovering the card fills the button — the button is a label for the card’s own affordance. In a row of records the row is not a target and holds more than one control, so hovering the row only **warms the primary action’s edge** (`color` to Sand Secondary, border to lumen at 0.4) and the fill stays the control’s own to give on its own hover or focus. Pointing at a row is not the same as pointing at its control.

The two-stage form has a specificity trap: `.row:hover .btn` is (0,3,0) and `.btn:hover` only (0,2,0), and hovering the button also hovers the row — so the plain form loses and the button never fills. Write the fill as `.row .btn:hover, .row .btn:focus-visible` (also (0,3,0)) and place it *after* the row rule, so equal specificity plus source order decides it. That ordering also keeps the fill on a focused button whose row happens to be under the pointer.

### Brand Lockup
The glyph and the wordmark on one line, in both places the name appears (`.kr-lock`). The glyph is sized in `em` off the wordmark (`width: 1.095em`, `aspect-ratio: 398 / 429`) rather than in pixels, so the 26px header and the 49px login mark get the same lockup instead of two tunings; the gap is `0.43em` for the same reason. `align-items: baseline`, so the **word** gives the lockup its baseline — an inline-flex box takes its baseline from the first item that has one, and an empty block's baseline is its bottom edge, which rides the wordmark high above anything it should sit level with. The glyph then re-centres against the word with `align-self: center`. It arrives as a `background-image` under a filter chain that starts at `brightness(0)`, so the gold is built from black and does not depend on what color the source file happens to be, plus a `drop-shadow(0 0 14px)` in lumen at 0.4. A `mask-image` would be the exact answer and cannot be used cross-origin: masks are CORS-gated and a blocked mask paints nothing at all, silently.

### Spec code editor (syntax highlight)
The Game Spec sheet reads a spec as a form or as **itself** — a JSON/YAML document in a mono
`<pre>` (`.spec-code`), each source line its own `.l` block so a wrapping line hangs under its own
key rather than restarting at the margin. A JSON⇄YAML segmented control pins to the block's frame.

Its highlighting is a **deliberate editor-only exception to the One Light Rule.** Everywhere else
the light means "alive" and violet/magenta are reserved for warning and danger; the code view has
no server state, so those hues carry no meaning here and are freed to do colour work. The result is
a full-colour key/value read on a **violet-and-green duotone**: violet names the property, green
carries everything structural around it — the strings themselves and the punctuation that frames
them — so a pair reads as *violet : green* at a glance and only whitespace is left uncoloured:

- **key** (`<b>`) — **Caution Violet** (`var(--caution)`): the property you scan.
- **string** (`<i>`) — **Spectrum Teal**, lightened to `#3fb69b` for legibility on the code ground.
- **number** (`.n`) — **Status Gold** (`var(--ok)`).
- **literal** (`.k`, `true`/`false`/`null`) — **Crisis Magenta** (`var(--crisis)`): a keyword, not data.
- **template** (`.t`, `{{SLOT}}`) — **Sodium Lumen** with a dotted underline: a value filled at
  deploy time, the one place the light appears here, marking the fillable slots.
- **punctuation** (`.p`, the structural `{ } [ ] : ,` and YAML's `-` list marker) — **Spectrum
  Teal, one step under the strings** (`#2a9a89`): the scaffold the pairs hang on. It is green so
  the structure joins the value side of the duotone rather than vanishing, and it is a step darker
  than string teal so a value always sits in front of its own brackets and comma. Indentation is
  the only text left on the faint base.
- **comment** (`<em>`) — Sand Faint.

**The Editor-Palette Exception Rule.** These colour roles live only in the spec code view. Do not
carry them back into the app chrome, where Caution Violet and Crisis Magenta are semantics — a
string painted violet in a node band would read as a warning. The exception is sound precisely
because a code editor is stateless; it is not licence to loosen the semantics anywhere a state exists.

### Spec Settings Groups Editor (the spec form's settings groups)
The form view's "settings groups" section edits what Settings Sections render, and it is built to
**look like the thing it produces**. One `.spec-grp` per group (`display: grid; gap: 8px`) holds
three strips on the house `.spec-sub` ground (`rgba(5,13,20,0.35)`, a 1px Ink-3 0.2 border, 4px
radius, `12px 14px` padding, mono fields at 12px under 9px labels):

- **head strip** (`.spec-sub.grps`) — id, label, `nested under` select, drop:
  `minmax(0, 0.8fr) minmax(0, 1.2fr) minmax(150px, max-content) max-content`.
- **lock strip** (`.spec-sub.grp-more`) — description, `locked unless` select, `is one of`:
  `minmax(0, 2fr) minmax(150px, max-content) minmax(0, 1fr)`. `is one of` is disabled — dashed —
  while `locked unless` reads `— always editable —`, because a value list for no condition is
  nothing to fill in.
- **fields** (`.spec-flds`) — the group's own fields on a **dashed left rail** (14px margin, 12px
  padding, 1px dashed Ink-3 at 0.3, rows at a 6px gap), each a `.spec-sub.flds` strip of key,
  label, type, default, options *or* `min · max`, help, required toggle and drop
  (`minmax(0, 0.9fr) minmax(0, 1fr) minmax(92px, max-content) minmax(0, 0.7fr) minmax(0, 1fr)
  minmax(0, 1.3fr) max-content max-content`), on a lighter `rgba(5,13,20,0.2)` ground with `8px 12px`
  padding so a field row reads as inside its group rather than beside it. A numeric field's
  `min · max` is one cell split into two equal inputs (`.spec-rng`, 6px gap). An `add field`
  mini-act closes the rail, `justify-self: start`.

Top-level groups part on a solid Edge rule (`.spec-rows > .spec-grp:not(.nested):not(:first-child)`:
10px margin, 18px padding). A **nested group** (`.spec-grp.nested`, `nested under` set) takes the
whole block onto a rail instead — `margin-left: 18px`, `padding-left: 14px`, a 1px Ink-3 0.35
border-left — the same left-rail grammar Settings Sections uses for a sub-section, so the editor's
shape and the rendered panel's shape agree, and a nested group's block never shows a top rule of
its own. Under 1100px the field strip folds to three equal columns and the head and lock strips to
two; the section's `cfg-badge.env` counts what is defined (`2 defined`).

### Sheet (full-screen overlay family)
The house's one navigation mechanism, since there are no routes. A sheet is `position: fixed; inset: 0` at `z-index: 35`, opening with the same circular `clip-path` plunge from the click point that a drill-in uses (`circle(0%)` → `circle(150%)` at `--ox/--oy`, 0.65s), over a ground of its own: a violet-tinted radial rising from below the fold on the abyssal gradient, so a sheet reads as *deeper* than the pane rather than stacked on it. Two rows, `auto 1fr`: a title bar that stays, and a `.sheet-body` scroller with the house thin gold scrollbar. The body reads a `--measure` token set on the sheet — 1040px by default, 1240 for the spec sheets, 1280 for new server, 1640 for the audit log, and 2000 while the spec code view is open — and is centred in it with `margin-inline: auto`. **The title bar is not capped.** It keeps the full width it has on `.prefs`, the one multi-column sheet, so `surface` and the sheet name land in the same place on every page no matter how wide that page’s content column is: the bar is page chrome, and chrome does not move because the content beneath it got narrower. Centring uses auto margins and never `justify-self: center`, which would size the column shrink-to-fit and let its content decide the measure. `.prefs` takes no measure at all: a two-column split is not a single-column view. Escape dismisses, focus lands only once the plunge finishes, and each sheet remembers what opened it so closing returns there rather than to the pane. Membership in this family *is* the Escape behavior — the login screen is deliberately not a member.

The first-run wizard is a member with **one deliberate omission: it has no `surface` button.** Every other sheet can be left because there is a fleet behind it; on first run there is not one yet. The way out is the footer's own opt-out — "skip for now", "skip", "skip & finish" — a `cfg-btn ghost` in the forward cluster beside the step's primary action, never quieter than that: an exit rendered as bare text read as an afterthought next to a solid continue, so the text-skip idiom was retired and every opt-out wears the same ghost the back button does. Where leaving costs context the label says what leaving means ("skip for now"); a mid-flow step whose skip simply closes the sheet may say just "skip". Its focus landing follows from the missing `surface` button: the plunge ends on the open step's first field, or on its primary action when the step has no fields. The wizard also owns **no manual catalog step** — the bundled Game Specs import themselves during setup, and the deploy step says so in one `cfg-help` line rather than spending a whole step on a table that always ends fully imported.

### Modal Card (centred dialog family)
The house's *other* overlay, and deliberately not a member of the Sheet family. A modal card is `position: fixed; inset: 0` with `display: grid; place-items: center` and a 24px gutter, over a full-bleed veil layer that closes on click; the card itself is `width: min(<measure>, 100%)`, 6px radius, 1px border, the panel gradient (`#0a1e2c` → `#071521`) and the **Lifted** shadow. Two members so far: the typed confirmation (`.confirm`, `z-index: 40`, 430px, crisis-tinted border) and SFTP access (`.sftp`, `z-index: 42`, 780px, neutral Edge border). They are the same card at two widths, and the border colour is the only thing severity changes.

**The No-Plunge Rule.** A modal card appears; it does not descend. The circular `clip-path` wipe is the Sheet family's signature and it means *you have gone somewhere* — so a surface you will dismiss in ten seconds without leaving the page must not spend it. The measure follows from the same reasoning: a card is sized to its content, not to a `--measure` token, because it is an interruption rather than a page. 430px holds one sentence and one input; 780px is what the SFTP connection URI needs to sit on one line, and the width was chosen by what wrapped, not by a scale.

**The Dim-What-Is-Lit Rule.** The shared veil is `rgba(2,9,14,0.78)`, and what it dims is the *content*, not the ground. A panel at `#0a1e2c` lands near `#040e15` beneath it — roughly halved — and lit controls fall with it. The grounds barely move: the trench a drill-in and every sheet use (`#030d16`) resolves to about `#020a10`, one or two levels per channel. That is not a failure, it is the point. A near-black ground has no light to take, and it does not need to lose any: the separation comes from every lit thing standing on it going quiet at once. Judge a veil by what happens to the panels and the buttons, never by arithmetic on the backdrop colour — and judge it with the surface it will really open over actually open, since a modal checked against the pane has been checked against the wrong ground.

**The One Sighting Rule.** A secret the panel does not store is shown exactly once, and the interface says so in the same breath. Plaintext lands in a `rgba(caution-rgb, 0.45)`-bordered well — Caution Violet, not Crisis Magenta, because losing it costs a rotation, not an outage — with a copy control and a single line naming why this is the only sighting. Closing the dialog clears the reveal rather than remembering it, which is exactly what reopening does in production. Never render a stored-secret field that *looks* like this one; the border is a promise about the value's lifetime. The rule has two members. The first is a rotated SFTP password. The second is a **share URL** (see Share Links Block): the panel keeps only a digest of the token, so the link a create returns is on screen once, in the same well with the same copy control, and its line says so — `copy it now — the panel keeps only a digest, so this is the one time the link is on screen.` A URL earns one thing a password does not: on a page the browser gives no clipboard (plain HTTP on a LAN address) the copy control cannot work, so the well selects the link's text and adds a second Caution Violet line telling the operator to copy it by hand before pressing `done`. A reveal that silently failed to copy would spend the one sighting on nothing.

### Tab Strip
Radio-driven, no script: caps at 600 with the widest tracking the house spends on a control (0.28em - only the wordmark at 0.34em and section labels at 0.3em go wider) in Sand
Faint, 10x16 padding, over a 1px Edge rule under the whole row. The active tab goes Sodium Lumen
and grows a lumen bottom border pulled onto that rule with `margin-bottom: -1px`, so the strip
reads as one line the active tab has claimed a segment of rather than a box with a lid. Hover only
lifts the label to Sand Secondary — pointing is not choosing.

**The Tabs Don't Travel Rule.** The strip moves between panels; it never changes what the screen is. Page-level movement
belongs to the sheet family, which plunges. A tab is a swap inside one surface, so it gets the
cheapest possible transition (`color 0.15s`) and no motion at all on the panel beneath: the
`:checked ~ .panel` sibling rules simply lay out one panel and not the others, and a panel that is
not chosen is `display: none` rather than hidden, so it costs no layout.

**The Far-End Affordance Rule.** The strip may carry things that are not tabs, and they go to the
far end on `margin-left: auto` where nothing can be mistaken for the next tab in the sequence. A
tab and a far-end affordance must not share a silhouette: tabs are bare tracked caps that mark
themselves with a bottom border on the rule, so an affordance takes the opposite shape — a bordered
4px chip on a 5% lumen ground (`.stn-chip`), lifting to a 0.4 lumen border and a 9% ground on hover
per the Light-Not-Lift Rule. It earns the strip rather than a panel of its own when it is *read
once and left*: SFTP connection details are set when a server is created and then carried to another
client, so a fourth tab would spend a permanent seat on a destination nobody revisits. The chip
also does a tab's job in passing — it shows the live port (`:2022` in Wire mono against a Sand Faint
tracked key), so the strip answers "is SFTP even on?" without being opened.

### Corner Segmented Switch
A two-option toggle parked in the top-right corner of the surface it governs (`.cd-sw`, at 20px
inset): the smallest type in the house (9px caps, 0.2em, `--ui` not mono) in a 4px-radius bordered
pill on a `rgba(3,10,17,0.82)` well with `backdrop-filter: blur(4px)`, options divided by a single
Edge hairline and the selected one carrying Sodium Lumen text on a `--lumen-soft` ground.

**The Quiet Until Asked Rule.** A control that changes *how you are reading* something sits at
0.775 opacity until the pointer is anywhere in the surface it governs, then comes up to full. The
container is the hover target, never the control itself: you notice you want the switch while
looking at the content, not while looking at the corner. The unchosen option is `display: none`, not
`visibility: hidden`: only the chosen serialisation exists, so nothing is laid out twice and the
scroller's height is honest. The first line of the content it governs carries a 96px right pad so
it cannot run under the pill.

### Data Table (subgrid)
Rows of records — the audit log, the user list — are one grid, not a stack of independently laid-out rows. The container declares the column measures once (`minmax(0, 1fr)` for the elastic ones, `max-content` for the ones that must not wrap) and every head and row is `grid-column: 1 / -1; grid-template-columns: subgrid`, so all of them inherit those tracks and nothing can drift out of alignment. Head labels are 9px/0.22em caps in Sand Faint; rows are mono 300 at 12.5px with `tabular-nums`, separated by a `rgba(--ink-3-rgb, 0.14)` hairline, hovering to a 5% lumen wash. Row state is a left bar (`box-shadow: inset 3px 0 0`) in the semantic color — caution on a 4xx, crisis on a 5xx, lumen on "this is the account you are signed in as" — never a filled row background. The discipline is not table-only: the users sheet’s role legend runs a `max-content` label column against a description column the same way — each legend line is `grid-column: 1 / -1; grid-template-columns: subgrid` — so every role name sits flush on one left spine. As a wrapping flex row, the second line inherited no column edges from the first, and `operator` landed wherever `owner` happened to end.

### Net Table (state ledger)
A run of Label-Value Rows grown into one shared grid — the drill-in’s network block. The
container declares four tracks once (`1fr minmax(0, auto) minmax(2.4em, auto) minmax(56px,
max-content)`) and every row is `display: contents`, so the numerals hold a real column, unit suffixes (`udp`,
`local`) hang in a mono 0.82em Sand Faint track of their own, and each tail control — state
pill, copy button, publish flip — stretches to fill the same fourth track and stays matched
if a label’s wording changes. Port state is a real control with no script: a visually-hidden
checkbox and a `label.net-state` pill (10px/0.18em caps, 3px 9px, 3px radius). Below an Edge
hairline (`.dns-sep`), the DNS rows carry inline-editable values (see Form Field — borderless
inputs that keep a clickable floor width when empty) with the record kind (`dns`, `srv`) in the
unit track and the publish flip in the tail.

**The Ledger Yields Rule.** A ledger fits its column; the column never grows to fit a ledger.
The drill-in's side column is one `minmax(0, 1fr)` track, and so is every block body
(`.side-body`) and every backup row group (`.bk`): an implicit `auto` track takes the widest
child's min-content, and that is how one wide ledger used to push every block in the column past
its edge (#499). The column is also a size container (`container: side / inline-size`), so a
block can ask how much room it really has. The net table uses that in three steps:

- The value track is `minmax(0, auto)`; the label track keeps its min-content floor, so a label
  is never the thing squeezed out.
- A value with no unit and a tail control — the endpoint — spans the value and unit tracks, and
  an empty unit (`.nu:empty`) takes no cell at all.
- When the column is too narrow for label, value, unit and control on one line, the row stacks
  instead of breaking an address mid-number: the label takes a line of its own and the value
  drops beneath it across the label and value tracks, pulled 6px closer than the row gap. Unit
  and tail control stay in their own tracks, so they still line up with the port rows above. The
  address rows (`.net-addr`: lan address, endpoint) stack below 400px; the DNS rows, whose values
  are hostnames, below 500px.

Wrapping (`overflow-wrap: anywhere` on the value) is the last resort for a value wider than even
the stacked line, such as an IPv6 endpoint. The inline-editable DNS value is capped at its track
and scrolls its text like any input.

The backup ledger yields the same way without a query: `.backup-row` wraps, the archive's name
keeps a 15ch floor (`.bk-sum` at `flex: 1 1 15ch`), and when the column cannot give it that
beside the state word and the row actions, the actions drop to a line of their own against the
right edge (`margin-left: auto`).

### Backup Ledger
The drill-in’s backups block, sitting above the schedules block it shares its voice with.
Each archive is a `.bk` row — `when · schedule-name · size` in mono 300/13px — fronted by a
`.bk-more` disclosure chevron (rotates 90° when open) and tailed by its state word plus the
`.mini-act` restore/delete ghosts. A future run keeps its place at the top as the same
`scheduled` marker in Status Gold the schedule block uses.

**The word at the right edge is the state of the OFF-NODE copy, not a verdict on the archive.**
The shipped panel folded a done and a failed mirror into one green `ok`, so a mirror that had
been failing for a week read as fine. Each state the agent reports gets its own word, coloured
by what it prevents:

- **`mirrored`** (Status Gold) — archive kept and the off-node copy landed.
- **`mirroring`** (Sodium Lumen, with a pulsing dot) — the mirror is in flight. This is the one
  place a *work in progress* wears the light and moves: it is narration, not an errand asking
  for action, so the dot only breathes opacity on a fixed silhouette (per the Violet Pulse
  Rule’s geometry constraint) and holds steady under `prefers-reduced-motion`.
- **`mirror failed`** (Caution Violet) — the save exists on this node but not off it. Something
  *is* prevented (the off-node copy), so it takes Caution, exactly as a closed port does — see
  the One Light Rule’s “is anything prevented” test.
- **`failed`** (Crisis Magenta) — no world was captured at all. Its restore ghost is `disabled`,
  because there is no archive to restore.

**A restore measures itself.** An archive being restored keeps its place in the ledger as a
`.bk-live` row (mono 300/13px, tabular, a `1fr auto` grid with a `6px 12px` gap): `restoring
aug 20 03:00 · nightly` on the left, the reading in its **own `.pct` box** in Sodium Lumen at the
right — the Violet Pulse Rule's fifth clause, one element cannot both narrate and measure — and
beneath both, spanning the row, the 6px/3px `.bk-progress` track whose fill is `scaleX(--prog / 100)`
of the same number, easing on `transform 0.3s linear`. The number is compressed bytes read over the
archive size, from the agent. A create in flight is the same row with a **`.phase`** word where the
state word would sit — `archiving`, Sodium Lumen, a 5px dot before it breathing opacity 1 → 0.3 on
`bk-breathe` 1.6s: the mirroring dot, because this too is work in progress narrating itself. An
archive the agent cannot size (`bytes_total` 0) is **`.bk-live.unsized`**: the fill stays at 0,
`.pct` is `display: none`, and the phase word's dot is what says "in progress" — narrated, not
measured. The creating row is unsized by construction, since a backup in flight reports no size;
the ticking 60% it used to carry was invented. Under `prefers-reduced-motion` the dot holds and the
fill drops its transition.

**The restore's outcome is spoken once**, above the eviction line, as a `.bk-note` — mono 300/11px
at 0.02em with a 5px `currentColor` dot before it, the eviction line's own shape in a different ink.
`.ok` is Status Gold when the archive landed (`restored aug 21 03:00 · nightly — start the server
when ready`): gold rather than lumen because a landed restore is *finished*, not alive. `.failed` is
Crisis Magenta when it did not, the agent's reason following the dash: crisis rather than caution
because no world came back, the same reading a `failed` backup takes.

The chevron reveals a `.bk-detail` block in place — never a modal — of house **Label-Value
Rows** indented to the summary text: `captured` (the spec’s backup globs), `archive` (the file
name), `mirror` (the node’s target plus the replication state in words), and `note` (the
archive’s error string, or on a READY archive the degraded-capture note that used to live only
in a tooltip). Every field is a fact the agent already reports or the spec makes derivable;
nothing invents a timestamp or a progress figure.

**Retention.** The block keeps the **5 most recent archives** (fixed; there is no per-server
knob yet). A footer ledger line — the specs sheet’s footnote voice — states the policy and the
live counts: `keep 5 · N of 5 · <size> on disk` with the target on the right, the count tinted
Caution once it reaches the cap. All counts are derived from the list, never written twice. A
**failed attempt holds no retention slot** — it captured nothing, so it neither counts toward
the 5 nor is ever evicted; only archives that kept data (`.bk[data-slot]`) do.

**The eviction is named before the button, not discovered after it.** At capacity, a Caution
line above `create backup now` says which archive the next backup will remove *and that it goes
from the node and its mirror both* — the one committing control is about to delete a save, and
the One Committing Control Rule’s honesty extends to naming the cost. Eviction is Caution, not
Crisis: an operator-configured rotation is expected, not an outage.

**The Spoken Mirror Rule.** A backup’s status word is the state of its off-node copy, and
`done` / `mirroring` / `failed` / none each get their own word — never folded into a single
green `ok`. A mirror that failed is Caution, because the redundancy you asked for is the thing
prevented; the local save is still safe, and the word says exactly that.

**The Unsized Meter Rule.** A meter shows a number only when the agent sent one. An archive the agent cannot size gets a fill held at 0, no percentage, and a breathing phase word — work in progress, narrated, not measured. Inventing a figure to make a bar move is the same lie as the ticking 60% the creating row used to carry, and a reading that is not a reading teaches the operator to ignore the ones that are.

### Schedule Row
A standing order in the drill-in’s schedules block: the order’s name in mono 300/13px over
its `action · cron` in an 11px Sand Faint small, with the next firing at the right edge in
Status Gold — the same voice the backup list uses for `scheduled`, because “03:00” here and
“tonight 03:00” there are the same promise. Paused keeps its place and gives up its ink: the
row drops to 0.55 opacity, the firing slot reads `paused` in Sand Faint, and the pause pill
becomes `resume` — an order that is off is still a fact about this server, so it dims rather
than leaves. Every control in the block is a ghost — the `.mini-act` pause/delete pills, the
full-width `new schedule` ghost button — because the backups block above already spends this
surface’s one solid button (`create backup now`), per the One Committing Control Rule. The
add form reveals in place under an Edge hairline: house fields for name, action, and cron,
plus a row of cron-preset chips (mono 10px/0.08em, 3px 8px) that write the expression for you
and light like Filter Chips (lumen text on lumen-soft, a 0.35 lumen border) when the cron
field matches — synced by script rather than `:has()`, because they set a value instead of
filtering a list.

### Access Block
Who reaches this server beside its owner (#146), in the drill-in's side column between the
schedules block and the share links block. It is built entirely from the Schedule Row's parts and adds
no style of its own: one `.sch-row` per person, the username in mono 300/13px over an 11px Sand
Faint small — `owner · <role>` for the owner, `<role> · shared by <who> · <date>` for everyone it
is shared with — and the row's one action at the right edge as a `.mini-act` pill: `transfer` on
the owner's row (administrators only; nobody else sees it), `remove` in its delete voice on a
shared row. Beneath the rows, a house Form Field `select` labelled `share with` lists the people
a share could go to — never the owner, nobody it is already shared with, no disabled account, no
role that reaches every server anyway — with a full-width ghost `share` button, and a Field Help
line saying the one thing a share does not do: `a share only lets them see the server — their
role decides what they can do on it.` Every control stays a ghost because the backups block above
already spends the surface's one solid button (the One Committing Control Rule). The owner also
appears in the drill-in header's meta row as `owner <name>`, last after `ver`, in the same
label-plus-bold voice as the rest of that row: to someone the server is shared with, that is the
answer to "whose is this?" without opening anything.

### Share Links Block
The read-only public cards made for this server (#475), in the drill-in's side column between the
access block and the danger block, shown to anyone who may change the server's settings. Like the
Access Block it is built from existing parts and adds no style of its own.

- **Rows.** One `.sch-row.acc-row` per link: the label in mono 300/13px (`untitled link` when it
  has none) over an 11px Sand Faint small that reads, in order, what the link shows (`status only`,
  or `status + address + password`; `invite code` in place of `address` for a game joined by code)
  · its expiry (`no expiry`, `until <date>`, `expired`) · when it was last opened (`opened <when>`,
  `never opened`) · `made by <who>`. The one action is a `revoke` pill in the delete voice
  (`.mini-act.del`). An expired link keeps its row and gives up its ink with the Schedule Row's
  `.paused` (opacity 0.55): it is still there to revoke, and it no longer opens anything.
- **The create form.** A full-width ghost `new share link` button (`.sch-new`) opens a `.sch-form`
  in its place: a Form Field for the label (`label — only you see it`), a Toggle Switch per value
  the spec's join block allows (`show the address and port` or `show the invite code`, then `show
  the join password`), a Form Field `select` for the expiry (`never — until revoked`, 1, 7, 30
  days), and ghost `create link` / `cancel` buttons. Switching the password toggle on adds one
  Caution Violet line (`.sftp-once`) under it: `a chat keeps the card it was shown. revoking the
  link closes its page, not the messages it was posted in — change the password to take it back.`
  Violet, not magenta: nothing is broken, but something cannot be undone from here. A spec with no
  join block shows a Field Help line instead of the toggles, saying a link then shows status and
  players only.
- **The new link.** The URL a create returns lands at the top of the block in the One Sighting
  well (`.sftp-reveal` / `.sftp-pw`), with the copy control, the digest line, the no-clipboard line
  when it applies, and a ghost `done` that clears it (The One Sighting Rule).
- **No public address.** A link is built on the panel's public address. Until one is set, a Field
  Help line stands in for both the button and the form: `a share link needs the panel's public
  address — set it under sessions & security first.` The rows stay, so links made earlier can
  still be revoked.

The block closes on a Field Help line saying what a link is: `a link shows this server's card to
anyone who has it: name, game, status and players, plus what you switch on. it is never used up;
revoke it to close it.` Every control is a ghost, for the Access Block's reason. The mock draws
every part in one frame; in the app the well, the form and the no-public-address note are states.

### Public Share Page and Card (surfaces outside the app)
What a share link opens, and the image a chat service shows under it. Both are drawn by the Panel
without the SPA — the page from `internal/panel/share/page.html.tmpl` with
`internal/panel/share/static/share.css`, the 1200×630 card in pure Go by
`internal/panel/share/card.go` — and both follow their own mock,
`design/mockups/server-share-card.html`, not the living mock. They are Abyssal surfaces seen by
people who have never opened the panel: the water column, the server's name as a tracked-caps
label over a lumen hairline, the game as the headline, a status chip, and an as-of stamp. A
running server keeps the light; a stopped or starting one loses it (Sand Secondary headline,
greyed art); an unreachable one takes Caution Violet on its chip, the house's word for a condition
rather than an outage. The page adds the join panel — one row per value with a copy control, the
password masked until revealed — and the card adds a rail of readings.

**The platform mark.** The server's operating system is set before its name on both surfaces: Tux
for Linux, the Windows glyph for `windows-native`. A `linux-wine` server takes Tux, because the
mark says what the server runs on, not what the game was built for; and Linux is always the
penguin, never a terminal glyph (PRODUCT.md). The artwork is Font Awesome Free's `linux` and
`windows` brand icons (CC BY 4.0), kept unmodified with their attribution in
`internal/panel/share/assets/`. It is filled Sand Secondary — an identifying fact, not a live
reading, so it never takes the light. On the page it is a 14px inline SVG with an accessible name,
inline with the text so a wrapped name keeps it on the first line; on the card it is 30px tall,
16px clear of the name, rasterised from the same path by `internal/panel/share/platform.go`.

**The Second Copy Rule.** These two surfaces carry their own copy of the Abyssal tokens, because
they are served without `house.css`: the `:root` block of `share.css` and the `c*` palette at the
top of `card.go`. `extract-design.mjs` does not generate either. A token change in the living mock
is not finished until both copies have moved with it. `share.css` is held to that by
`TestShareTokensMatchTheMock`, which fails when a token the page shares with the living mock
(`--d1`, `--d2`, `--lumen`, `--lumen-rgb`, `--ink`, `--ink-2`, `--ink-3`, `--ink-3-rgb`, `--edge`, `--ui`, `--mono`)
drifts from it; the page's own names (`--void`, `--ember`, `--teal`, `--violet`, `--lit-ink`) and
`card.go`'s palette are checked by eye against the same values.

### Filter Chips
Tracked-caps chips that filter a list in place, with no script: a visually-hidden radio inside each label, the chip lit via `:has(:checked)` (lumen text, 0.5 lumen border, lumen-soft fill) and focusable via `:has(:focus-visible)`. The list itself hides non-matching rows with `:has()` on its body. A chip filters, it never re-sorts and never paginates — and when a filter empties a group, the group heading and its count go with it rather than being left behind as a heading over nothing.

### Form Field
Mono 13px on a `rgba(5,13,20,0.6)` well — darker than the panel it sits on, so a field reads as cut into the surface rather than laid on it — with a 1px Edge hairline and 4px radius. Focus warms the border to `rgba(--lumen-rgb, 0.45)` and removes the UA outline. A disabled field drops to Sand Faint and switches its border to **dashed**: the house mark for "this value is real but not yours to change here", the same dashed edge an env-managed setting and a websocket route wear. A disabled `select` also dims its picker icon to 0.4 — the dashed border already says the value is fixed, and a chevron that still looks live argues with it. That is how a spec offering one option locks the control rather than hiding it: the choice stays visible and stays unavailable. A **read-only box** (`.cfg-ro`) wears the same dashed edge and is mono on the same well, but it is `nowrap` with `overflow-x: auto` because it exists to hold one opaque machine value — a DSN, an invite URL — at full measure. It is the wrong control for a value that is really *several facts* in a narrow slot: `nowrap` plus `overflow-x` hides the tail behind a sideways drag, and a summary you have to drag is not a summary. Either give that value a control it fits — the new-server sheet ended up making its OS fact a `select` — or let it wrap with each fact marked `nowrap`, so the separators are the only places a break can land.

**Inline-editable value** (`.dns-ed`): a third answer for a value that is usually *read* and only
occasionally *set* — the network box's hostname and srv service. It is a **borderless input**
wearing the row's value voice (`.kv b`: mono, 500, Ink, casing undone): it reads as plain text in
the row; hovering washes it `--lumen-soft`; focusing puts the house field well under it
(`rgba(5,13,20,0.6)` ground, a 1px lumen-0.45 ring via box-shadow); blurring returns it to text.
No pencil icon, no edit mode, no visible input box — a fact you can touch, not a form you must
operate. It is a real `<input>` rather than a contenteditable because an empty fact must still be
findable: the input keeps a floor width (`field-sizing: content` with an 11ch minimum; a 22ch
fixed fallback) and shows a dim Ink-3 placeholder, where an empty contenteditable collapsed to a
zero-width target nothing could click. Reserve it for single mono facts inside composed rows;
anything with validation, options, or consequence stays a real Form Field.

**The Head-Not-Edge Rule.** The chosen row in a picker is marked at its head, not its edge. With `appearance: base-select` the
option list is ours, and selection there is a leading indicator column: every option reserves a
15px ring in Sand Faint at 0.6, and the chosen one fills its ring with the house tick in Sodium
Lumen. Both marks are `mask` layers over a `background-color` — the ring and the tick are black
SVGs in custom properties on the select, so the shape comes from the mask and the colour from the
token, and neither hex is written a second time. Because the mark is a fixed 15px slot at
`order: -1`, all eight labels align on one axis and the list reads as a roster you scan down. The
checked row gives up both of the things it used to carry — the inset lumen bar and the lumen
label — and goes back to Sand: **the filled ring is the one lit thing in the row.** The trailing
`::checkmark` glyph the browser supplies is not restyled, it is replaced: `content: ''` empties
it, and it is `display: none` on every row that is not checked so the reserved ring shows
through instead.

### Toggle Switch
A 34x18 pill with a 12px knob, mono 13px label to its right, and the whole thing a `<label>`
around a visually-hidden checkbox — the same no-script pattern as the filter chips. Off: a
`rgba(--ink-3-rgb, 0.25)` ground on an Edge hairline with a Sand Faint knob. On: the ground warms
to `rgba(--lumen-rgb, 0.25)`, the border to 0.5 lumen, and the knob slides 16px and becomes the
lit thing — solid Sodium Lumen with a `0 0 8px rgba(--lumen-rgb, 0.7)` glow. **The knob carries
the light, not the track.** That is the One Light Rule at control scale: a switch that is on has
one small bright thing in it, and a switch that is off has none, so a column of them scans as a
count of what is live without reading a single label. Only the ground, border, knob position and
knob colour move; the pill never changes size.

### Settings Sections (a spec's settings groups on the Settings tab)
A Game Spec's settings groups render as **chapters of the two-column form** (`.cfg-sec`). Each
section spans both columns (`grid-column: 1 / -1`) and re-declares the panel's own grid inside
itself — two `minmax(0, 1fr)` columns on the same `14px 28px` gap — so its fields sit exactly where
loose fields would, and a forty-field game reads as five titled blocks instead of one
undifferentiated list. A section opens on a solid 1px Edge hairline with 18px above its fields;
the first section in the form drops both, because the panel's own top edge is already the rule.
The head (`.cfg-sec-head`) is a wrapping flex row at a 10px gap holding the label — an `h4` at 12px,
600, `0.28em` tracking, uppercase, Sand Secondary — and anything that qualifies the section, such
as a badge. The label is the section's name, not ornament: it is the one heading the block has.

The section **description is its own row**, across both columns, under the head (`.cfg-sec >
.cfg-desc`, `margin-top: -6px` to tuck it toward the label it explains). Left as a flex item in the
head it sat beside a short label and read as a caption to it. Keep it to one sentence; the label
already says what the block is. Fields inside a section take `align-content: start`, so a field
whose neighbour carries help text does not stretch its input away from its own label.

A **sub-section** (`.cfg-sec.sub`, a group with a `parent`) hangs off its parent on a left rail
rather than starting a new chapter: no top rule, `padding: 2px 0 4px 16px`, and a 1px border-left
in Ink-3 at 0.5. Its label steps down to 10px, `0.22em`, Sand Faint, so the eye files it under the
chapter above. Sibling sub-sections part on a **dashed** rule (`border-top: 1px dashed`, Ink-3 at
0.3, 16px above, 4px margin) — quieter than the solid rule between chapters, so the hierarchy reads
at a glance: solid parts chapters, dashed parts the rooms inside one. Under 640px a section
collapses to one column, the same as the form.

A **bool with help text** travels as `.cfg-tgl-row`: the Toggle Switch and its `.cfg-help` sentence
in one grid cell (`gap: 4px`, `align-self: end`, the toggle's own bottom padding removed), so the
sentence stays attached to its switch instead of wrapping into the next column.

**The Locked Says Why Rule.** A section whose `enabled_when` condition is unmet is locked
(`.cfg-sec.is-locked`), and a locked section keeps its values on screen — disabled fields in Form
Field's dashed "real but not yours to change here" idiom, locked toggles at `.tgl.is-locked` —
with its labels and toggle text at Ink-3 0.8 and its help at 0.6 opacity. Its head then carries a
dashed `.cfg-badge.env` saying what unlocks it: `locked until difficulty is custom`. Greyed out with
no reason given reads as broken, and hiding the section would hide the values the server is
actually running on. The dashed edge already says *fixed*; the badge says *by what*, and the
control that lifts the lock sits in the parent section directly above it.

### Command Block
A `<pre>` of mono 300 at 12px on the deepest well in the house (`rgba(2,9,14,0.6)`), holding an
install command you are expected to copy. Every `<b>` inside goes Sodium Lumen: those are the
parts you must substitute — the enrollment token, the CA fingerprint — so the one lit thing in the
block is the thing that is not done yet.

**It wraps, and that is the opposite of what `.cfg-ro` does on purpose.** A read-only box holds one
opaque value and stays `nowrap` with `overflow-x: auto`; a command is several lines that must be
read in full before anyone runs it, so hiding the tail behind a sideways drag would hide the flags.
Continuation lines fold with a **hanging indent** instead — `white-space: pre-wrap` plus
`text-indent: -3ch` against a `calc(14px + 3ch)` left padding — so a folded line is visibly a
continuation rather than a new argument. Two controls, two answers, chosen by whether the value is
one fact or a sequence.

### Destructive Control
Crisis Magenta, at one of three weights chosen by the control’s size, all off the same tokens. A **table-row pill** (`.mini-act.del`) carries the colour on its text and a 0.45 border with no ground — eight washed pills in a list would read as a warning about the table rather than about a row. A **full-size button** (`.cfg-btn.danger`) and a **drill-in control** (`.ctl-delete`) both take text, a 0.35 border and a 0.08 crisis ground. Those last two stay separate rules on purpose: the `.ctl-*` family hovers with `filter: brightness(1.3)` and `.cfg-btn` controls move their own values, so one shared selector would force one base’s idiom onto the other.

Anything that destroys a live world is gated by the typed confirmation, never by a second button alone: the dialog names the thing, states what is lost *and what is kept*, and keeps its confirm disabled until the word is typed — `retire` for a server (`CD_WORD`), compared after trim and lower-case, so `RETIRE` works. The dialog takes its **noun** from whatever opened it (`[data-confirm-open]`), and so does its warning, because "this stops the server, takes a final backup, then removes its world and config" is true of a server and false of a spec. A confirmation that describes the wrong thing is worse than none: it teaches people to click through.

**The Revealed Pill Rule.** The pills on a row in a list whose length the operator does not
control — the drill-in's file listing (`.f-row .f-acts`), where a Steam install tree runs to
hundreds of rows — are present in the markup but held at `opacity: 0` until their row is pointed
at or holds focus (`:hover`, `:focus-within`), because two hundred rows of pills are a statement
about the pane, not about a row. Where there is no hover to reveal them with (`@media (hover:
none)`, the phone scene) they stay visible, since a control that can only be found by pointing is
not a control there. The row they live in is one open cell and a cluster of pills, never a
button holding a button: the `.f-open` cell carries the name, size and date and opens a folder (a
file's cell does nothing yet, and keeps the default cursor rather than promising a viewer), and
the `.f-acts` cluster takes the trailing cell in **read-then-destroy order** — `download` first,
`delete` at the far end, the same order the backup rows keep `restore` and `delete` in. The
download pill is a plain `.mini-act` (`.f-dl`): a download is a read, so it sits in Sand Faint and
only lifts to Sand on hover, never into the light (the Verb-Risk Rule applied to a control rather
than a method label); a folder's download is the zip the Panel builds for it, and its tooltip
says so. The row lifts on hover in the light (`--lumen` at 0.06), not in crisis — the row is a
fact about the server; only the delete pill is a threat to it. Each delete pill opens the typed
confirmation with its own noun: a **folder** takes everything inside it, a **file** does not, and
neither has a trash to come back from, which is what its warning says. Backup and schedule rows
keep their pills always visible: those lists are short by construction (retention caps one at
five), so there is nothing to protect the pane from.

**The Opposite Ends Rule.** A destructive control that shares a row with the surface's committing
one takes the **far end** of it, on `margin-right: auto`, with a hairline
(`rgba(--ink-3-rgb, 0.22)`) between it and the safe cluster: the row's own geometry is what says
these two are not the same kind of thing. It is opt-in per row (`.cfg-actions.acts-split`) and
never the default, because a delete that drifted into the plain `.cfg-actions` would sit one
mis-click from `save & apply` on every sheet in the house. The node-settings footer is the first
member — `delete node · … · close · save & apply` — and its warning is the pattern for writing a
new noun's: everything in it is true of a node and false of a server (the agent keeps running, the
containers keep running, nothing on the host is stopped or deleted, the servers placed here lose
their node, and re-adding needs a fresh enrollment token because the old identity is orphaned).

### Retire Block (the drill-in's danger block)
The danger block (`.danger-block`, `aria-label="Retire server"`, a crisis-tinted 0.22 border with
its `pane-label` at 0.8 crisis) no longer deletes a server: it **retires** it. The note
(`.danger-note`, clamp(11–13px) at 1.55 in Sand Faint) says it in twenty-one words — `final backup,
then the world and config leave the node. the backups stay and any of them can bring it back.` —
what goes, in the order it goes, then what stays and what that buys. It used to run to thirty-one
(`retiring stops this server, takes a final backup, …`); the full order, the stop included, is the
typed confirmation's to spell out, and the note is the short form beside the control.
Between the note and the control sits the one choice the retire offers, `take a final backup
first`: the house Toggle Switch as `.tgl.retire-final`, at the note's size (clamp(11–13px), Sand
Secondary, `margin: 10px 0 12px`, no padding), **on by default** because revive needs something to
restore. The control beneath is still `.ctl-delete` and still Crisis — glyph, then `retire server`
— because the live world is destroyed either way; the backups are what make it reversible, not the
colour. Its typed confirmation is titled `retire <name>` and says it in full, in the order the Panel
does it — `this stops the server, takes a final backup, then removes its world and config from the
node. its backups are kept, and it can be revived later from the retired list.` — adding where the
server goes. What the body no longer says is *it cannot be undone*, because
it can.

**The Cannot-Be-Undone Rule.** The sentence "it cannot be undone" is spent only where it is true. A retire keeps every backup and can be revived, so neither its note nor its confirmation says it; of the two lifecycle controls a server has, only the retired group's `delete for good` may. Every other typed confirmation in the house — node, spec, folder, file — says it because it is true there, and the moment a reversible act borrows the phrase the irreversible ones stop being believed.

### Retired Row (the fleet's last section)
The retired group (`section.retired`) sits at the foot of the deck below the last server card,
`margin-top: clamp(18px, 2.2vw, 34px)`. Its head is a `.pane-label` with border and padding
stripped (`retired · 2`) and, on the same baseline, a mono 300/11px Sand Faint `.retired-note` in
the specs sheet's footnote voice: *taken off their nodes; their backups are kept until they are
deleted for good*. A retired server is not a card — a card is a live thing with vitals — but a
**ledger row in the specs sheet's voice**, because what is left of it is a record: name, game,
where it was, when it went, what it kept. `.spec-list` and `.spec-row` are reused whole — art
(`.spec-art`, the pulled-back duotone at 0.42), shade, id (`.spec-name` over a `.spec-slug`
reading `runescape dragonwilds · was on behemoth`), actions — and `.retired-row` changes only the
tracks, to `minmax(0, 1fr) auto auto auto`, to seat two readings between the id and the actions.
Both are mono 300/11px in Sand Faint like the slug, `nowrap`: `.rt-when` (`retired sep 21 · 3d
ago`) and `.rt-keep` (`4 backups · 9.6G kept`). No lamp and no status chip: a retired server is
neither running nor stopped, it is off its node.

The one coloured thing a row may carry is an `.rt-note` in Caution Violet at the head of `.rt-keep`
— `final backup skipped`, its reason in the title (the node was unreachable when it was retired;
the removal is queued there). Something *was* prevented — the archive the retire meant to take —
and revive should know that before it restores, which is the closed-port test coming out the same
way once more. Two controls per row, in read-then-destroy order: the plain ghost `revive`
(`.cfg-btn.ghost.spec-go`, warming on row hover exactly as a spec row's control does) and the
Crisis full-size `.cfg-btn.danger` `delete for good` — the one place "cannot be undone" still holds.

### Split Read-Only Field (a value you also have to act on)
A `.cfg-ro` that carries an action becomes two cells rather than a control floated over the value
(`.cfg-ro.tok-split`): the value keeps its own `overflow-x` and the action takes a fixed-width
gutter, so a long machine value scrolls *under* a control that stays put. A control that scrolls
out of its own field is worse than no control, which is the whole reason for the split.

The gutter carries **no tint and no seam at rest** — the value is the field's only permanent ink,
and the control claims its cell on hover (`rgba(--lumen-rgb, 0.09)` wash, Sand Faint warming to
Sodium Lumen). That is the Ghost Button rule applied to a cell: an affordance the operator uses
once per token does not get to spend light while it waits. Three details are load-bearing: the
button **fills the cell** (`width/height: 100%`, `min-height: 38px`), so the target is the gutter
rather than an island inside it; the focus ring is **inset** (`outline-offset: -2px`), because the
well is `overflow: hidden` and clips an outset one away entirely; and a glyph-only control drops
`.ns-w`'s `-0.18em` and `letter-spacing`, because that cancel exists for a *text* pill's trailing
space and skews a lone glyph off centre. First member: the enrollment token's refresh
(`.tok-new`), a 17px rotate arc at the house 1.5px stroke.

### Revive Sheet (the deploy sheet's twin)
`#reviveForm` is the new-server sheet with everything the server already knows filled in — same
`.ns-body`, `.ns-grid` and legends, the same one solid control (`revive server`) — plus one choice
the deploy sheet never had: which backup to restore before the first start. Its head says where the
values came from once, in two badges: `config kept from before it was retired` (the dashed
`.cfg-badge.env`) and `old ports free` (`.cfg-badge.ok`). Three marks below are its own:

- **A badge inside a select** (`select.cfg-in.has-badge`): the node picker's closed button carries
  a dashed `.cfg-badge.env` reading `previous` after the selected name. The select drops to
  `padding-block: 3px` and the badge to 1px with `line-height: 1`, so the control lands back on the
  35px every other field in the grid holds. Its old node is offered first; any node that can host
  the spec follows.
- **A badge inside the read-only well** (`.cfg-ro.has-badge`): the reused ports are a value the
  sheet *states* rather than asks for, so they sit in the house dashed mono well (`28010 · 28011`,
  `role="status"`) and the same `previous` badge rides at its far edge — `display: flex;
  justify-content: space-between; gap: 8px; overflow: hidden`. Dashed edge and dashed badge say the
  same thing twice on purpose: not yours to change here, and carried from before.
- **A row that takes the whole track** (`.ns-grid > .cfg-row.ns-wide`, `grid-column: 1 / -1` from
  640px up): `from backup` is a select whose options are sentences — `sep 21 03:00 ·
  final-before-retire · 2.4G — latest`, down to `none — a fresh world` — and a reading that long
  needs the room; the sheet has it.

The sections run in the order the Panel does the work — **placement, restore, operations**: place,
install, restore, start — and the `.ns-alloc` footer adds a `restore 2.4G` readout beside memory
and download, so the cost of the choice is read where the other costs are.

### Step Rail (first run)
Four stops on one line — database, secure, connect a node, deploy — and the light travels down it. The current step carries a lumen ring and
the house dot-glow; steps behind it are **solid lumen discs with a `--d0` check and no glow**;
steps ahead are a Sand Faint numeral on a 0.28 ink ring. The connector *after* a step lights to
`rgba(--lumen-rgb, 0.4)` when that step is done and stays 0.18 ink otherwise, so the lit run of
the line is exactly how far you have got. The connector is offset by half the dot (`margin-top:
15px`) to sit on the dot's centre line rather than the centre of the dot-plus-label stack.

**Done is a class, never a positional selector.** A sibling combinator would be cheaper —
"this step is behind whichever one is checked" — and it would be a lie: rotating the bootstrap
password finishes step 2 while step 1 is still the current one, so completion does not follow
document order. Reachability is separate again: the rail's own buttons are live only for steps
that are done, current, or the immediate next one, because a step you have not got to is not a
place to jump to. Under 1100px the labels drop and only the current step keeps its name.

### Strength Meter
Four discrete segments, not a bar with a percentage. A bar invites the reader to optimise a
number; four states say "this is a floor to clear", which is what a password rule is. Segments are
0.18 ink until earned and solid lumen once earned — a strength reading is advice, not a status, so
it never reaches for the caution or crisis bands however weak it is. The **gate and the meter are
deliberately different questions**: twelve characters is the only thing that unlocks the button,
and the four segments are commentary above it. One word per segment (`weak`, `fair`, `good`,
`strong`) and no fallback in the lookup — an empty string for a real score is falsy, so a `||`
default reported the *best* reading for the worst passwords that cleared the floor.

### Interstitial
A full-screen surface for the moments the panel is not running — the restart onto Postgres. Its
own layer at `z-index: 55`, above even the login screen, on the same water column; a 520px centred
card on the resting panel shadow. Motion is **three dots dimming in sequence on the meter band's
2600ms cadence**, not a spinner: the panel is busy, not broken, and the house already says "working"
with rhythm rather than rotation. It gets its own surface rather than being a state of the thing it
interrupts, because the thing it interrupts is exactly what is not running.

### Login Screen
The one screen that is not the single pane, because it is what comes before it. A 408px card centred on its own copy of the water column — the app’s ambient backdrop lives below the pane and cannot show through an overlay above it, so the screen paints the same gradient, surface light and rays for itself. Identity block centred, form left-aligned, one full-measure solid button, and no links at all: a self-hosted panel has no public registration and nothing to recover a password with. Nothing on the screen is alive yet, so the wordmark is the only thing that gets light. **The refusal says one thing for both halves** — "that username and password do not match" — because naming which half was wrong answers "does this account exist" for anyone who asks; both fields then carry the same Caution Violet bar the audit log will give the attempt a second later. Escape does not dismiss it, which is why it is deliberately not a member of the sheet family.

### Endpoint Row (api reference)
A `<details>` with no script behind it. Closed: a Wire Token pill, then the route in mono with every `{placeholder}` dimmed to Sand Faint so the fixed part of the path scans first, then the summary set against the right edge, then any `no auth` or `loopback` mark. Open: the detail block indents to the *route’s* left edge rather than the pill’s, because it belongs to the route — parameters, request body, responses, and the lowest role that may call it. Hover and open share one treatment, a 5% lumen wash, per the Light-Not-Lift Rule. Groups are filtered in place by the chip row, and a group with nothing left to show is removed with its rows rather than left as an empty heading.

### Event Stream
Single mono line per event: time in Sand Faint, actor in Sand, description in Sand Secondary; caution violet only when the event itself is a warning. Synthetic data carries a dashed-border tag.

The floor is a **ticker**, not a list: the events sit on a `.ev-rail` (`width: max-content`) inside the `overflow: hidden` `.events` window and travel right-to-left forever at `evTicker 46s linear infinite`. The easing is the load-bearing choice — `linear`, because a feed that has no beginning and no end must have no acceleration either; any ease would imply a start and a stop that the data does not have. 46s is slow enough that a line crossing the window can be read without chasing it.

**The Doubled Set Rule.** A continuous ticker duplicates its content in the DOM and translates the rail by exactly `-50%`. The seam then lands on an identical frame and the loop is invisible; animating a single set to `-100%` walks the content off one edge and leaves the window empty until it re-enters, which is a gap the eye reads as a stall. The consequences are not optional: the two sets must be **the same set** (in production, one array rendered twice — never two hand-written copies, which drift the moment the data is live), the duplicate carries `aria-hidden="true"` so every event is announced once, and the rail's halves must measure equal or `-50%` misses the seam. Measuring both `.ev-set` widths is the acceptance test, not reading the CSS.

Motion yields twice. `.events:hover` and `:focus-within` set `animation-play-state: paused`, so a line can be held still and read without losing the floor's click-through to the audit log — parking is not the same as cancelling the gesture. `prefers-reduced-motion` pauses the same way rather than with `animation: none`, which matches `.tick-lane .tk` and `.pk` and leaves the events legible in place instead of collapsing the rail.

### Charts (signature)
Every chart is an area chart in the gold family: faint grid lines at rgba(255,194,102,0.09), glowing line, gradient fill to transparent, emphasized endpoint. Charts animate by appending points (2s cadence), respecting `prefers-reduced-motion`.

## Do's and Don'ts

### Do:
- **Do** keep one full-bleed pane: drill-ins are full-screen overlays over the same page, opened from the element itself.
- **Do** give every live value a mono, tabular, generously sized numeral — the 10ft read is the acceptance test.
- **Do** tint every neutral with the blue-green hue (text, borders, grounds).
- **Do** show data staleness ("last ping Ns") and label all mock data synthetic.
- **Do** theme browser surfaces: selection (gold on abyss), focus-visible (2px gold outline), thin scrollbars in gold-tint.
- **Do** scroll the deck, never the page: pin the ends as `auto` grid rows around a `1fr` scroller.
- **Do** declare a table's columns once on the container and inherit them into every head and row with `grid-template-columns: subgrid`.
- **Do** make a multi-step flow's outcome the app's actual state: the node the wizard brings online is the node the fleet then shows, and the specs setup auto-imports are the ones the spec sheet lists. A setup that ends somewhere the rest of the product never mentions is describing a different install.
- **Do** centre a capped single-column view with `margin-inline: auto`, and leave the title bar above it full-bleed — chrome holds one position across every page; only content narrows.

### Don't:
- **Don't** use Tailwind — plain CSS only (user-pinned).
- **Don't** add a sidebar, top navigation, or content routes (user-pinned).
- **Don't** introduce sea imagery — creatures, bubbles, portholes, waves. The world is light and depth only. The one exception is the brand mark: Kraken's glyph is an identity, not decoration, and it appears only in the lockup (header and login) at the wordmark's own scale. A creature anywhere else — an empty state, a loading spinner, a background — is still out.
- **Don't** use pure gray, pure white, or pure black anywhere.
- **Don't** reach for a **dashed** border as decoration. It is a semantic mark here — "this value is real but not yours to change" (a disabled field, an env-managed setting) and "different in kind" (a websocket route, a synthetic-data tag). A dashed *divider* inside a `.cfg-ro` was the reason the token field read as unclean: it said something false one pixel from a border that said it honestly. Structural seams take solid `var(--edge)`, the divider every `.cfg-head` already uses.
- **Don't** borrow `.ns-stack` without adding the control's own un-hide rule. `.ns-w` is `visibility: hidden` by default and only `.copy-act` and the net-state radio pair ever reverse it, so a new control that reuses the stack renders a **blank box** — the token refresh shipped exactly that in its first draft. Copy `.copy-act`'s three lines (`.on` visible, `.did` flips to the off-state) and check the glyph actually paints, since geometry and colour both measure fine on an invisible element.
- **Don't** spend magenta or violet outside true semantics; never color a stopped server crisis-magenta.
- **Don't** pulse in gold to ask for something. Gold motion is the house's word for *alive*, so an errand that blinks in the light makes "this is running" and "attend to me" the same signal. An attention pulse takes the semantic colour, moves light across a fixed silhouette rather than resizing one, settles on hover, and survives `prefers-reduced-motion` as a held lit state — see The Violet Pulse Rule.
- **Don't** ship a meter whose sample band sits entirely inside one zone. `--lvl` drives height *and* color, so a track that never crosses a threshold is a solid block of one color at one height — a slab wearing a dot matrix, and in the worst case the loudest color in the palette spent on a resting state. Check the band, not the stylesheet.
- **Don't** sweep for a bare `button` inside any surface that holds a customizable `select`. With `appearance: base-select` the select owns a **real `<button>` in the DOM**, and it is usually first in document order — so `container.querySelector('button')` returns the select's internal button, and calling `.focus()` on it does nothing at all. The wizard opened with focus stranded on `<body>` for exactly this reason. Ask for one of ours (`.cfg-btn`) or for a field, never for a tag.
- **Don't** hand-write the second half of a ticker. The `-50%` loop is only seamless while both halves are byte-identical and equal in width, so the duplicate must be the same source rendered twice and marked `aria-hidden`. Two literal copies survive exactly until the feed is live.
- **Don't** judge a veil by arithmetic on the backdrop colour. The grounds are already near-black and barely move; what carries the separation is every lit panel and control dimming at once. Open the surface it will really sit over and look at the buttons.
- **Don't** put a property that appears in a `transition` list on the receiving end of an *ancestor's* `:has()` toggle. Chrome never schedules the transition, so the value stays pinned at its old computed value however specific the rule — `!important` does not help. Mark the state with an untransitioned property instead. (A `:has()` on the styled element itself, as the filter chips use, is fine.)
