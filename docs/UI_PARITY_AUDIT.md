# UI Parity Audit — Competitive Element Mapping

> Master Directive §3A — "Before building or refactoring screens, map each element's user intent,
> visual placement, descriptive copy, functional behavior, and parity-vs-advanced mapping."

**Goal:** Customer-facing surfaces (web, mobile, white-label) are **visually and functionally identical
in layout to comparable competing products** by default (`standard` mode), while every capability that
exceeds or is unique to Bobcoin is preserved but **hidden by default**, revealed by the global
`Standard ⇄ Advanced` switch. This gives us (a) instantly recognizable parity with competitors,
(b) a demonstrable "we match them — and with one switch, we do much more," and (c) a framework to try
interface variations toward maximum intuitiveness.

**Presentation system (built):** `frontend/src/featureTiers.js` (registry) +
`frontend/src/PresentationModeContext.jsx` (the switch) + `Navigation.jsx` (mode-aware nav).
Default = `standard`. Persisted to localStorage. **Nothing advanced is deleted — only gated.**

---

## 1. Element taxonomy (how each element is analyzed)

For every competitor element we record: **Intent** (why it exists), **Placement** (where it sits),
**Copy** (label/affordance), **Function** (what it does), **Tier** (`standard` = parity / `advanced` =
our extra), **Our equivalent + status**.

## 2. Wallet surface — anchor: MetaMask / Phantom (the `standard` baseline)

| # | Competitor element | Intent | Placement | Copy / affordance | Function | Our equivalent | Tier | Status |
|---|--------------------|--------|-----------|-------------------|----------|----------------|------|--------|
| 1 | Account switcher / avatar | Manage identities | Top bar | Account name + truncated address, dropdown | Create/switch/import accounts | HD account selector (indices 0–19) | standard | ✅ Match (superset: HD derivation) |
| 2 | Total balance | See net worth | Top hero | Fiat + token total | Aggregate holdings | Portfolio net-worth aggregator | standard | ✅ Match |
| 3 | Token / asset list | See holdings | Main column | Token icon, ticker, balance | Per-asset rows | Asset list | standard | ✅ Match |
| 4 | Receive (QR + address) | Get paid | Action row | "Receive", QR, copy | Show address/QR | Receive panel | standard | ✅ Match |
| 5 | Send | Pay someone | Action row | "Send", to/amount/confirm | Build + sign tx | Send flow + **Lattice Guardian** pre-sign manifest | standard | ✅ Match (superset: manifest + simulate) |
| 6 | Activity / transaction list | Audit history | Lower column | Timestamp, type, amount | Past txs | Activity feed | standard | ✅ Match |
| 7 | Network / chain selector | Choose chain | Settings | Network dropdown | Switch RPC | (single sovereign chain) | standard | ️ N/A (single-chain) |
| 8 | Settings / gear | Configure | Top corner | Gear icon | Preferences | Settings + **mode switch** | standard | ✅ Match |
| 9 | Buy / sell on-ramp | Fiat in/out | Action row | "Buy" | Fiat on-ramp | — | standard | ❌ Gap (third-party on-ramp) |

**Parity verdict (wallet):** 7/9 exact match, 2 supersets (HD accounts, pre-sign manifest +
`/simulate` dry-run), 1 N/A (single chain), 1 real gap (fiat on-ramp — external provider, out of scope).

## 3. Surface tier map (what `standard` shows vs `advanced` reveals)

| Surface | Competitor it matches | Tier | Revealed only in `advanced` |
|---------|----------------------|------|------------------------------|
| **Wallet** | MetaMask / Phantom | `standard` | Encrypted Cyber-Vault, cloaked file storage |
| **Swap** | Uniswap / Jupiter | `standard` | — |
| **Explorer** | Etherscan / Solscan | `standard` | Chain-Integrity & divergence detection |
| **Help (Manual)** | Any product FAQ | `standard` | — |
| **Arcade → Mint** | *(none — unique)* | `advanced` | "Play is Work" ZK-mint gameplay |
| **Lattice DEX** | Uniswap (extended) | `advanced` | FHE limit orderbook, on-chain pools |
| **Staking** | Common staking | `advanced` | Proof-of-Useful-Stake, demurrage-aware yields |
| **Multi-Sig** | Gnosis Safe | `advanced` | M-of-N sovereign vaults |
| **SPoRA Storage** | *(none — unique)* | `advanced` | "Data is the Currency. Seeding is Mining." |
| **Supernode** | *(none — unique)* | `advanced` | WebTorrent SPoRA seeding mesh |
| **Casino AMM** | *(none — unique)* | `advanced` | Autonomous on-chain casino market-maker |
| **Quadratic DAO** | Snapshot (extended) | `advanced` | Quadratic voting + neural risk audits |
| **Node Ops** | *(none — unique)* | `advanced` | 3D Consensus Matrix, FHE Blind-Scoring Lab, benchmarks |
| **Trophies / Gallery / Mobile** | *(none — unique)* | `advanced` | On-chain achievements, NFT gallery, PWA |

**`standard` mode** therefore renders a clean, MetaMask/Phantom-familiar wallet + swap + explorer + help.
**`advanced` mode** reveals the entire sovereign stack. The switch flips instantly (Navigation toggle).

## 4. Iteration framework (for interface variations)

Because the presentation layer is centralized (`featureTiers.js` + `PresentationModeContext`), we can:
- Add `compact` / `guided` / `command-driven` layout variants behind the same switch.
- Re-order navigation by frequency-of-use and task criticality without touching feature code.
- A/B two layouts of the same module (as the directive asks — "implement the same elements in
  multiple ways") to converge on the most intuitive arrangement.

## 5. Open gaps / next actions
1. **Fiat on-ramp parity** (wallet #9): optional third-party provider, `standard` tier.
2. **Route-level gating:** hide advanced *routes* (not just nav) in `standard` mode for strict parity.
3. **White-label theming:** verify layout/spacing/contrast holds across themed tenants.
4. **Mobile/WebView parity:** mirror the `standard`/`advanced` split on the mobile nav.