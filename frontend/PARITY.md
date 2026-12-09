# bobmania — Customer-Facing UI Parity Program

**Status:** v0.1 (foundation) · **Owner:** United Beats LLC · **Product:** bobmania (StepMania fork) customer-facing UI
**Surfaces in scope:** web client (first), mobile app, whitelabeled branded pages, native game dashboard
**Parity target:** the **rhythm-dance-game category archetype** (DDR / StepMania / ITGmania / Just Dance / Beat Saber class)
**Fidelity:** **functionally identical** — match every capability and flow; adapt visuals per surface (not a pixel clone)

---

## 1. Why this document exists

The goal is that bobmania's customer-facing technology — web interface, web client, mobile app (web wrapper or native), and all whitelabeled branded pages — is **functionally identical** in layout and behavior to what a player expects from a comparable rhythm-dance product. Every element competitors ship, we ship with equivalent ability and effect.

Two principles shape everything below:

1. **Parity is the default.** Out of the box, bobmania does everything the category does, laid out the way players already understand. No competitor capability is missing.
2. **Our superiority is real but quiet.** Where bobmania already exceeds the category (or is unique — e.g. the Bobcoin on-chain economy, FHE vaults, P2P swarm, VR/ghost tooling), we **keep all of it** but **hide it behind a feature switch**, on by default to *parity*. Flip the switch and the superior layer appears. This proves we match *and* exceed, gives us a clean way to organize interface evolution, lets us A/B layout variations, and lets us learn across implementations by building the same element multiple ways.

This document is the single source of truth for: the archetype element catalog, the bobmania parity matrix, the superior/unique inventory, the toggle architecture, and the implementation roadmap.

---

## 2. The rhythm-dance-game category archetype

Each element below is what a comparable product ships, with its **meaning / purpose / appearance / function**. This is the checklist bobmania must meet.

### 2.1 Home & Onboarding
| Element | Purpose | Appearance | Function |
|---|---|---|---|
| **Home / landing** | Orient + entice the player | Hero area, featured content, tailored recommendations, "new" callouts | Personalized entry; jump into play, playlists, or new content |
| **Tabs / primary nav** | Structure the whole app | Persistent top/side tabs (e.g. Home · Playlists · Songs · Search · Profile) | Switch major areas without losing context |
| **Onboarding / first-run** | Reduce friction for new players | Guided steps, profile creation, tutorial prompt | Create profile, learn controls, pick first song |
| **Search** | Find content fast | Search field with live, categorized, incremental results | Filter songs/content as the player types |
| **Playlists / collections** | Curated, repeatable sessions | Rows of prefab lists ("Recommended", "Top", "Discovery") | Enter a themed set of songs |

### 2.2 Song Select (the heart of the genre)
| Element | Purpose | Appearance | Function |
|---|---|---|---|
| **Music wheel / song browser** | Browse + select songs | Scrollable wheel or row/grid of song jackets/covers | Navigate songs; expand/collapse section folders |
| **Section / folder grouping** | Organize large libraries | Collapsible group headers (by series, genre, difficulty, "All Music", beginner folder) | Enter/leave folders freely |
| **Sort orders** | Reorder the library | Sort-mode indicator + switcher | Sort by Group, Title, BPM, Artist, Genre, Length, Popularity, Recent, Best score/rank, Play count |
| **Filters** | Narrow the list | Filter controls (series range, difficulty, played/unplayed) | Restrict visible songs |
| **Song banner / jacket + CD art** | Identify a song at a glance | Large banner/jacket image + CD title, async-loaded | Show selected song identity |
| **Song info panel** | Inform selection | BPM, length, available difficulties, meter numbers, gimmick indicators | Show metadata for the highlighted song |
| **Difficulty select** | Choose challenge level | Beginner / Easy / Medium / Hard / Challenge with meter numbers | Two-part select (song, then difficulty); per-player difficulty in 2P |
| **High-score / personal-best display** | Motivate + orient | Best score, grade, clear lamp for the selected song+difficulty | Update on song/difficulty change |
| **Clear-lamp / status badges** | Show mastery at a glance | Color-coded border/lamp per song (unplayed → failed → clear → full-combo tiers) | Persist clear status |
| **Rival / target-score pane** | Competitive context | Rival list + target scores vs. the player's | Compare against rivals |
| **Groove-Radar / stat pane** | Show song characteristics | Radar chart of song stats (stream, voltage, air, freeze, chaos) | Communicate difficulty shape |

### 2.3 Gameplay HUD
| Element | Purpose | Appearance | Function |
|---|---|---|---|
| **Step zone / note field** | The core play surface | Arrows/notes (← ↓ ↑ →, plus mines, holds, rolls) scrolling to a receptor | Judge timing as notes cross the receptor |
| **Judgment text** | Instant per-note feedback | Big timing words (Miss / Boo / Good / Great / Perfect / Marvelous) with color/sound | Rate each note's timing |
| **Combo counter** | Reward consistency | Rising number, breaks on miss | Track current combo |
| **Life / dance gauge** | Risk + fail state | Colored meter (rainbow → green/blue → red "danger"), audio danger cues | Deplete on misses, refill on hits; empty = fail |
| **Score display** | Running performance | Numeric score (and percentage) | Accumulate score per judgment |
| **Song progress meter** | Orientation in the song | Time/progress bar | Show position through the track |
| **BPM / scroll-speed display** | Timing context | Current BPM + scroll-speed multiplier (x) | Show pacing settings |
| **Background / BGA + jacket** | Atmosphere | Dimmed video/image background, song jacket | Set mood; keep notes legible |
| **Modifier readout** | Transparency on active mods | Small list of active modifiers (scroll speed, perspective, etc.) | Show what's affecting the chart |

### 2.4 Results / Evaluation
| Element | Purpose | Appearance | Function |
|---|---|---|---|
| **Clear / fail banner** | Outcome first | "STAGE CLEARED" / "STAGE FAILED" headline | State the result |
| **Judgment tally** | Breakdown of performance | Count per timing tier (Marvelous→Miss) | Show how the score was built |
| **Max combo & score & grade** | Summary stats | Max combo, total score, letter grade (AAA→F) | Summarize performance |
| **Calories / effort** | Fitness value | Calories burned, session duration | Quantify exertion |
| **Detailed graph** | Deep analysis | Timing/score graph over the song | Inspect performance over time |
| **Personal-best comparison** | Progress | New record indicator vs. prior best | Highlight improvement |
| **Continue / retry / next** | Flow onward | Action buttons | Replay, pick next, or exit |

### 2.5 Progression, Profile & Meta
| Element | Purpose | Appearance | Function |
|---|---|---|---|
| **Profile / dancer card** | Identity | Avatar, nickname, title/alias, gender/age, stats | Create/edit profile; view history |
| **Level / XP / progression** | Retention | Level bar, XP, rank | Grow over time |
| **Unlocks / rewards** | Motivation | Unlockable songs, themes, modifiers, avatars, skins, titles | Earn + equip rewards |
| **Gift / reward machine** | Delight | Animated reward dispenser | Grant cosmetic rewards |
| **Trophies / achievements** | Long-term goals | Badge grid with earned/locked states | Track milestones |
| **Leaderboards** | Competition | Ranked score tables (global, regional, friends) | View + climb ranks |
| **Rivals** | Social competition | Named rivals with target scores | Compare against specific players |

### 2.6 Social, Multiplayer & Live
| Element | Purpose | Appearance | Function |
|---|---|---|---|
| **Multiplayer lobby / NetRoom** | Play together | Lobby list, room create/join, player slots | Match, ready up, play |
| **Skill-based matchmaking** | Fair competition | Match by level/rating (ELO) | Pair comparable players |
| **Co-op / team play** | Cooperative | Shared score/goal UI | Combine scores to win |
| **World dance floor / live events** | Global community | Live event feed, tournaments, dance battles with voting | Join global competition |
| **Spectator / watch** | Community + learning | Live match streams, spectator queue | Watch others; learn |
| **Friends challenges / share** | Viral loop | Challenge creation, shareable results | Challenge friends; share clips |
| **Replay / ghost** | Mastery | Replay playback, ghost race, millisecond timing | Review + race past performances |

### 2.7 Economy, Content & Fitness
| Element | Purpose | Appearance | Function |
|---|---|---|---|
| **Marketplace / shop** | Monetization + content | Song packs, themes, modifiers for sale | Browse + acquire content |
| **Currency / wallet** | Purchasing power | Balance, transaction history | Earn/spend currency |
| **DLC / subscriptions** | Ongoing content | Subscription tier (e.g. unlimited song access) | Gate catalog by plan |
| **Fitness / sweat mode** | Health tracking | Calorie/session/heart-rate dashboard, routines | Track workouts over time |
| **Missions / quests / dailies** | Engagement loops | Daily/weekly challenges with rewards | Complete for bonuses |

### 2.8 Settings & System
| Element | Purpose | Appearance | Function |
|---|---|---|---|
| **Options / settings** | Configuration | Grouped toggles (audio, video, controls, modifiers, FOV/VR) | Configure the experience |
| **Per-player options** | 2P customization | Modifiers per player | Set mods per player |
| **Accessibility** | Inclusivity | Contrast, size, input remap, audio cues | Make usable by all |
| **System status / diagnostics** | Trust + ops | Service health, connection state | Show backend status |

---

## 3. bobmania parity matrix (archetype → current state)

Legend: **✅ Present** · **🟡 Partial** · **❌ Gap** · **⭐ Superior/unique (keep, hide behind switch)**

### Web client (priority surface) — `bobcoin/frontend/`
| Archetype element | State | bobmania today | Note |
|---|---|---|---|
| Home / landing | 🟡 | `SplashScreen`, `Dashboard` | Needs archetype recommendation/home framing |
| Tabs / primary nav | ✅ | `Navigation` component | Present |
| Onboarding / first-run | 🟡 | `AccountSelector` | Crypto-account flow, not game onboarding |
| Search | ❌ | — | Add song/content search |
| Playlists / collections | ❌ | — | Add curated collections |
| Music wheel / song browser | 🟡 | `RhythmGame`, `Gallery` | Not an archetype song-select |
| Section / folder grouping | ❌ | — | Add group/folder browse |
| Sort orders | ❌ | — | Add sort modes |
| Filters | ❌ | — | Add filters |
| Song banner/jacket + info | 🟡 | `Gallery` | Needs BPM/difficulty/meter info |
| Difficulty select | ❌ | — | Add difficulty selection |
| High-score / clear lamp | 🟡 | `Leaderboard`, `Trophies` | Not per-song clear-lamp |
| Rival / target pane | 🟡 | `Leaderboard` | Partial |
| Groove-radar / stat pane | ❌ | — | Add song stat radar |
| Gameplay HUD (judgment/combo/life/score/progress) | 🟡 | `RhythmGame` | Must reach HUD parity (judgment tiers, life gauge, combo, score, progress) |
| Results / evaluation | 🟡 | `Trophies`, `Leaderboard` | Needs dedicated results screen (judgment tally, grade, graph) |
| Profile / dancer card | 🟡 | `AccountSelector` | Needs game profile/avatar |
| Level / XP / progression | ❌ | — | Add progression |
| Unlocks / rewards | 🟡 | `AchievementService`, `Trophies` | Extend to song/theme/modifier unlocks |
| Gift / reward machine | ❌ | — | Optional flavor |
| Trophies / achievements | ✅ | `Trophies`, `AchievementService` | Present |
| Leaderboards | ✅ | `Leaderboard` | Present |
| Rivals | 🟡 | `Leaderboard` | Partial |
| Multiplayer lobby / NetRoom | 🟡 | `LiveFeed`, `SupernodeControls` | Needs real lobby flow |
| Skill matchmaking | ❌ | — | Add ELO matchmaking |
| Co-op / team | ❌ | — | Add co-op |
| World dance floor / live events | 🟡 | `LiveFeed` | Needs event framing |
| Spectator / watch | 🟡 | `LiveFeed` | Partial |
| Friends challenges / share | ❌ | — | Add challenge/share |
| Replay / ghost | ❌ | — | Add replay |
| Marketplace / shop | ✅ | `Marketplace` | Present |
| Currency / wallet | ⭐ | `Vault`, `MultiSig` | Superior (on-chain) — hide behind switch |
| Fitness / sweat mode | ❌ | — | Add fitness dashboard |
| Missions / quests | 🟡 | `AchievementService` | Extend to daily/weekly quests |
| Settings / options | 🟡 | `SystemStatus`, `Manual` | Needs grouped game settings |
| System status | ✅ | `SystemStatus` | Present |

### Superior / unique to bobmania (keep, hide behind feature switch)
These already exceed the category and must remain, but **off by default** so the default experience is pure archetype parity:

- **On-chain economy:** `Vault`, `MultiSig`, `DEX`, `Swap`, `Staking`, `Casino` — Bobcoin blockchain game economy
- **FHE privacy:** `fheUtils`, `node-seal`, `StorageWasmWorkbench` — fully-homomorphic-encrypted vaults
- **P2P / decentralization:** `Supernode`, `SupernodeControls`, `StorageMarket`, supertorrent swarm
- **Explorers / governance:** `Explorer`, `Governance`
- **Advanced engine tooling:** `CyberGrid3D`, `SplineEditor`, VR/FOV/ghost-tapping modifiers, `AudioEngine` synthesis
- **Native dashboard extras:** `ScreenSplineEditor`, Discord RPC, heart-rate gym driver

### Native game dashboard (`ScreenUnifiedDashboard`)
Already strongly aligned with the archetype (Arcade=song select, Gym=fitness, Tournament=leaderboard/ELO, NetRoom=multiplayer, Marketplace, Wallet, Missions, Cloud, Spectator, Replay, P2P, Settings, Exit) with categorized nav, tooltips, and high-value placement. This is the reference for **layout ordering** the web client should mirror.

---

## 4. Toggle architecture — "Parity default, superiority on a switch"

A single feature-flag layer governs what the customer sees:

- **Default = Parity Mode.** Every surface renders the archetype feature set, laid out and worded the way the category does. Superior/unique modules are present in the code but **not shown**.
- **Superiority Mode (flip a switch).** Reveals bobmania's advanced/unique modules (crypto economy, FHE, P2P, VR/ghost tooling). Proves "we do the same, and when you flip a switch we do much more."
- **Variation harness.** Because every element is implemented behind the same flag surface, we can run A/B layout variations and multiple implementations of the same element (learn across approaches), selecting the most efficient/intuitive.

Implementation sketch (web client):
```
features: { parityOnly: true, ... }   // default
<FeatureSwitch flag="advancedEconomy"> <Vault/> <DEX/> ... </FeatureSwitch>
```
- One `<FeatureSwitch flag>` gate per superior module; absent = hidden.
- A single `parityOnly` master toggle plus per-feature overrides, persisted per user/brand.
- Whitelabel config sets brand tokens (colors, logo, copy) on top of the same parity layout.

---

## 5. Implementation roadmap (web client first)

1. **Parity skeleton on web** — primary nav + Home + Search + Song Select shell matching the archetype.
2. **Core rhythm flow** — song select (wheel/grouping/sort/filter/banner/info/difficulty), gameplay HUD (judgment tiers, combo, life gauge, score, progress), results (tally, grade, graph, PB comparison).
3. **Meta layer** — profile/dancer card, progression/XP, unlocks/rewards, trophies (exists), leaderboards (exists).
4. **Social/multiplayer** — NetRoom lobby, matchmaking, co-op, live events, spectator, challenges, replay/ghost.
5. **Content & fitness** — marketplace (exists), currency behind switch, fitness/sweat dashboard, missions/quests.
6. **Feature-switch + whitelabel** — wire `parityOnly` master toggle and per-feature gates; add brand-token theming for whitelabeled pages.
7. **Mobile + native parity** — carry the same layout to the mobile app and reconcile with the native dashboard ordering.

Each step is tracked against this matrix; done = the element reaches **functionally identical** parity with the archetype while superior modules remain switch-gated.

---

## 6. Next actions
- [ ] Turn §5 into concrete `ROADMAP.md` / `TODO.md` tickets.
- [ ] Build the web `FeatureSwitch` + `parityOnly` layer and a "Parity Mode ⇄ Superiority Mode" toggle in Settings.
- [ ] Implement the web Song Select shell to archetype parity (wheel, grouping, sort, filter, banner, info, difficulty).
- [ ] Implement the gameplay HUD + results screen to archetype parity.
- [ ] Verify each surface against §2 element-by-element.
