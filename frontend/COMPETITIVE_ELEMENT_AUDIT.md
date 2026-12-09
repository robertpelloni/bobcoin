# Competitive Element Audit — Song Select (PARITY.md §2.2)

Per Section 3A: map each screen element's user intent, visual placement, descriptive copy,
functional behavior, and **parity-vs-advanced** mapping. Reference archetype: the category
baseline (DDR / StepMania song-select), the mental model users arrive with.

**Progressive disclosure model** (`src/features.js`):
- **Standard view (`parityOnly: true`, default)** = category archetype. Zero-friction match to competitors.
- **Advanced view (`parityOnly: false`, Superiority Mode)** = standard + bobmania's unique/added layer.

Element-level gating is done with `<FeatureSwitch flag="...">` from `src/components/FeatureSwitch.jsx`.

## Element-by-Element Mapping

| # | Element | Placement | Copy | Behavior | Class | Gate |
|---|---------|-----------|------|----------|-------|------|
| 1 | Search box | toolbar left | (placeholder) | live title/artist filter | **Parity** | — |
| 2 | Sort select | toolbar | `SORT: <mode>` | 8 modes (group/title/BPM/artist/length/difficulty/plays/score) | **Parity** | — |
| 3 | Difficulty filter | toolbar | `ALL DIFFICULTIES` → per level | filters by chart level | **Parity** | — |
| 4 | Played filter | toolbar | `ALL SONGS/PLAYED/UNPLAYED` | filters by play history | **Advanced** | `songSelectOrganize` |
| 5 | Song counter | toolbar right | `n / n SONGS` | live count vs catalog | **Parity** | — |
| 6 | Group wheel (tabs) | toolbar row 2 | `ALL MUSIC/ORIGINALS/CLASSICS/ANIME/ELECTRONICA` | folder/group filter tabs | **Advanced** | `songSelectOrganize` |
| 7 | Jacket banner | info panel | title + artist over art | selected-song hero | **Parity** | — |
| 8 | Metadata (BPM/LENGTH) | info panel | `BPM`, `LENGTH` | core song facts | **Parity** | — |
| 9 | Metadata (GENRE/GROUP) | info panel | `GENRE`, `GROUP` | extended taxonomy | **Parity** (thin) | — |
| 10 | Clear badge | info panel | clear tier label | player's clear lamp | **Parity** | — |
| 11 | Difficulty picker | info panel | `SELECT DIFFICULTY` + meters | pick chart, shows meter | **Parity** | — |
| 12 | Groove Radar | info panel | `GROOVE RADAR` | 5-axis skill breakdown | **Parity** (DDR has it) | — |
| 13 | Personal best | info panel | `PERSONAL BEST` + score/grade | top score for chart | **Parity** | — |
| 14 | Play button | info panel | `PLAY` | launches gameplay | **Parity** | — |
| 15 | Song browser list | main | song rows | selectable catalog | **Parity** | — |

## Competitive Rationale

**Parity (Standard) — matches DDR/StepMania:** song list, jacket/title/artist, BPM + length,
difficulty selection with meters, Groove Radar, clear lamp, personal best/high score, sort, search,
play. A DDR player lands here and everything is where they expect it — zero friction.

**Advanced (Superiority) — bobmania's added organizational layer:**
- **Group wheel** (custom ORIGINALS/CLASSICS/ANIME/ELECTRONICA folders) — competitors have generic
  sorting but not bobmania's curated grouping taxonomy.
- **Played filter** (PLAYED/UNPLAYED) — a practice/completion-oriented filter competitors don't foreground.

These two are wrapped in `<FeatureSwitch flag="songSelectOrganize">`, so they appear **only** in
Superiority Mode (or when a per-feature override forces `songSelectOrganize` on). Toggling the
Parity⇄Superiority switch live-proves the per-element battle-test: flip to Parity and the two
controls disappear cleanly; flip to Superiority and they return — with no regression to the
parity elements.

## Zero-Ambiguity Affordance Notes (Section 3A)
- Sort/played/difficulty selects use `aria-label` and explicit `SORT:`/filter copy (no bare icons).
- Group tabs expose `role="tab"` + `aria-selected`.
- The Parity⇄Superiority toggle carries a `title` explaining exactly what it reveals (see `ParityToggle`).
- All controls execute truthfully (no dead links / stub handlers): sort/filter/search drive the
  visible list, difficulty picker drives the chart + radar + best, Play routes to gameplay.

## Deferred / Next
- Competitive-element audit for the remaining archetypes (results, gameplay, multiplayer, …).
- Consider an inline hint on hidden advanced controls (e.g. a "more filters in Advanced" affordance)
  so users in Standard mode know the capability exists behind the toggle.
