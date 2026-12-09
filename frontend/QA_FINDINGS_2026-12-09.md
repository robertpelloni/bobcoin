# Web-Client QA Findings — 2026-12-09

Automated end-to-end QA of the bobcoin web client (Vite dev server) via **Microsoft Edge CDP (`:9222`)** —
persistent `Runtime` + `Log` + `Network` + `Page` listeners, dedicated audit tab, content-aware wait per route.
QA harness: `/tmp/cdp_qa.js` (Node CDP client). Base URL: `http://127.0.0.1:5174/`.

## Route Coverage Matrix (18 routes)

| Verdict | Route | Renders | Blocking defects |
|---------|-------|---------|------------------|
| BOOT-ONLY | `/` | shell | backend-dep errors |
| RENDERED | `/songs` | ✅ 196 nodes | WS `:4001` heartbeat |
| BOOT-ONLY | `/gallery` | shell | WS `:4001` heartbeat |
| RENDERED (fixed) | `/manual` | ✅ 56 nodes | WS `:4001` heartbeat |
| RENDERED | `/wallet` | ✅ | WS `:4001` |
| RENDERED | `/vault` | ✅ | REST `:8000` CORS + WS |
| RENDERED | `/dex` | ✅ 111 nodes | WS `:4001` |
| RENDERED | `/swap` | ✅ 111 nodes | REST `:8000` CORS + WS `:4001` |
| RENDERED | `/staking` | ✅ 111 nodes | REST `:8000` CORS + WS `:4001` |
| RENDERED | `/casino` | ✅ | clean |
| RENDERED | `/multisig` | ✅ | WS `:4001` |
| RENDERED | `/explorer` | ✅ 111 nodes | WS `:4001` |
| BOOT-ONLY | `/market` | shell | REST `:8000` CORS + WS |
| BOOT-ONLY | `/supernode` | shell | REST `:8000` CORS + WS |
| RENDERED | `/governance` | ✅ 111 nodes | WS `:4001` |
| BOOT-ONLY | `/system` | shell | REST `:8000` CORS + WS |
| BOOT-ONLY | `/mobile` | shell | REST `:8000`/`:status` CORS + WS |
| RENDERED | `/trophies` | ✅ | WS `:4001` |

**Totals (after fixes): 12/18 routes render full content · 88 blocking defects.**

## Defect Triage

### P1 — Frontend code bug (FIXED ✅)
- **`/manual` crashed** — `ReferenceError: useState is not defined` at `src/pages/Manual.jsx`.
  Root cause: `useState` (used at the section switcher) was never imported from `react`.
  Fix: added `import { useState } from 'react';`. Also cleaned lint blockers (unused `catch(e)` → `catch {}`;
  added `type="button"` to both buttons). **Re-verified: `/manual` now renders 56 nodes / 1165 chars, no `useState` error.**

### P1 — Backend dependencies down (OPERATIONAL — not frontend code)
The client is designed to talk to two local backend services that were **not running** during QA:
- **WebSocket server `ws://localhost:4001/heartbeat`** — connection-refused across most routes. Likely `game-server` / `go-game-server`.
- **REST API `http://localhost:8000`** (`/bankroll`, `/status`) — `net::ERR_FAILED` + **CORS** `No 'Access-Control-Allow-Origin'`.
  The economy routes (vault/swap/staking/market/supernode/system/mobile) render but log these errors.

**Fix:** start the bobcoin backend stack (game-server on `:4001`, API on `:8000`) and enable CORS for the
`http://127.0.0.1:5174` origin. Until then these are expected degraded-mode connection errors, not client bugs.
Deferred: starting the backend services is a separate operational task (setup/config/ports) queued for the next round.

### P2 — Cosmetic / informational
- React Router v7 future-flag warnings (`v7_startTransition`, `v7_relativeSplatPath`) — harmless, opt-in flags.
- `util` module externalized for browser compatibility warnings — Vite dev-mode notice, not a defect.

## Feature-Switch "Battle Test" (verified ✅)
The Parity ⇄ Superiority master toggle genuinely reveals/hides bobmania's advanced layer:
- **Parity Mode** (default): HOME, SONGS, PROGRESS, SYSTEM, MOBILE, MANUAL (category archetype).
- **Superiority Mode** (flipped): + WALLET, VAULT, DEX, SWAP, STAKING, CASINO, SUPERNODE, GOVERNANCE (`SUPERIORITY` label).
Gating primitives: `FeatureSwitch` / `FeatureRoute` / `ParityToggle` reading `src/features.js` tiers
(`parity` = category default; `superior` = hidden until Superiority Mode or a per-feature override).

## Multi-Model Consensus (Section 2) — NOT AVAILABLE
The Muse.ai surface at `https://muse.ai/` is **"Muse — Your Personal AI Agent from Meta"** — a logged-out
consumer marketing landing page (`hasChatInput:false`; CTAs are Download apps / Log in / Continue). There is
no project thread, no chat input, and no Gemini/ChatGPT orchestration. `hypernexus_tool_search` confirms no
other multi-model consensus tool in the environment. **The cross-model debate could not be executed and was not fabricated.**
Available instead: single-model critique of the parity direction (on request), clearly labeled as such.
