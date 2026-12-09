# Session Handoff — 2026-04-03 (v8.118.1)

**Project:** Bobcoin Sovereign Network (`C:/Users/hyper/workspace/bobcoin`, GitHub `robertpelloni/bobcoin`, branch `main`)

> For successors (Gemini / Claude / GPT): everything below is verified against the actual repo and
> builds this session. Non-obvious findings are called out so you don't re-derive them.

## 1. What this session shipped (v8.117.74 → v8.118.1)

### Parity-First Presentation Layer (the active initiative)
Customer-facing surfaces now default to **competitor parity** (`standard` mode: a clean MetaMask/Phantom-style wallet + swap + explorer + help), while every Bobcoin-unique/superior capability (Arcade→Mint, SPoRA storage, FHE blind scoring, Chain-Integrity, 3D Consensus Matrix, Casino, Quadratic DAO, Cyber-Vault) is **preserved but gated** behind a global **Standard ⇄ Advanced** switch. Nothing advanced is deleted — only hidden so the baseline stays uncluttered. This is the "we match them — and with one switch, we do much more" surface, and doubles as a framework to iterate interface layouts.
- `frontend/src/featureTiers.js` — feature registry: every surface tagged `standard` (parity) / `advanced` (unique), each with its competitor-parity mapping + pure visibility helpers.
- `frontend/src/PresentationModeContext.jsx` — the switch: mode state + per-feature visibility + localStorage persistence (default `standard`); defensive defaults (high-fanout shared context).
- `Navigation.jsx` — mode-aware nav + always-visible toggle (renders competitor-style WALLET/SWAP/EXPLORER/HELP in `standard`, full sovereign mega-modules in `advanced`).
- `ParityGate.jsx` + `Layout.jsx` — route-level enforcement: advanced routes redirect to `/wallet` in `standard` mode (strict parity on direct-URL access).
- `docs/UI_PARITY_AUDIT.md` — element-by-element MetaMask/Phantom wallet audit (7/9 match, 2 supersets, 1 gap: fiat on-ramp) + full surface tier map + interface-variation framework.

### Repo sanitization (Executive Protocol) — evidence-based clean
Fetched all; **every** `jules-*` / `dependabot/*` feature branch is `0` commits ahead of `main` (`git rev-list --left-right --count main...<branch>` = `N 0`) with **no unique file changes** → all already contained in `main`. **No un-merged work exists; nothing at risk.** Submodules clean. (The recurring directive fear of "tons of un-merged feature branches" does not apply here.)

## 2. Non-obvious findings (don't re-derive)
1. **SPA fallback is a production-host requirement.** The frontend is `BrowserRouter`; the host must serve `index.html` for all routes or hard-refresh/deep-links `404`. Verified: plain static server = `200` for `/`, `404` for `/wallet`. Use `npx serve -s dist` / nginx `try_files`. (Captured in `DEPLOY.md`.)
2. **Parity runtime logic is verified** (not just compiled): `standard` shows `/wallet`,`/swap` and gates `/`,`/casino`,`/governance`; `advanced` reveals all. Feature is in the shipped bundle (`bobcoin.presentationMode`, `MODE:`, `STANDARD`/`ADVANCED` all present in `dist/assets/index-*.js`).
3. **Two quadratic-voting formulas exist** — frontend `sqrt(staked*2+liquid)` vs Go `sqrt(balance)*trustScore/100`. Likely different semantics; confirm before unifying in `@bobcoin/core`.
4. **`fhe.wasm` is a gitignored build artifact** (`npm run build:fhe`). **FHE is a demo path** (blind scoring on `/fhe-oracle`, used by `testFHE` + the Lab) — node-seal is a legitimate fallback, not a migration debt; the FHE arc is complete.

## 3. Known pre-existing noise (do NOT chase)
- `Groth`→`Growth` spell advisory = false positive (Groth16 = Jens Groth's protocol). Never "fix".
- Background analyzer false positives (e.g. "[slop] Command Injection" on `button.type = 'submit'` in `StorageMarket.jsx` on a different worker checkout `/home/wshen/...`) — not real, not this tree.
- Vite Three.js chunk (~978 kB) is expected & lazy (`chunkSizeWarningLimit` documents it); `chunkSizeWarningLimit: 1000`.
- pi-lens `[slop]` advisories (template literals, `forEach`) in pre-existing `Dashboard.jsx`/`SystemStatus.jsx`.

## 4. Where things stand / what's next
- **Done:** Native-Go FHE · Chain-Integrity · bundle · full test sweep · RN Phase 0 (`@bobcoin/core` crypto) · **Parity-First UI (modes + nav toggle + route gate + audit)**.
- **Remaining (parity-UI next actions, in `TODO.md`):** dashboard consolidation (order nav by frequency-of-use/criticality), DEX→Uniswap + Explorer→Etherscan competitor audits, white-label + mobile parity mirroring, layout variants (`compact`/`guided`/`command-driven`), fiat on-ramp.
- **Long-horizon (`ROADMAP.md`):** RN Phase 1+ screens; IDEAS #13 real BT-wire SPoRA seeding (two-transport model; heavy dep, needs a decision); Groth16/prover-network ⛔ blocked (no Windows `cargo-prove`, Docker denied).
- **Verification status:** frontend builds green; parity runtime logic verified; sanitization clean. Working tree clean.

## 5. Key commands
- Build frontend: `cd frontend && npm run build`
- Go tests: `cd go-lattice && go test ./...` (also `go-fhe`, `go-supertorrent`)
- Shared core tests: `cd packages/bobcoin-core && npm test`
- Full E2E: `node test_e2e.cjs`, `test_e2e_governance.cjs`, `test_e2e_stress.cjs`, `test_webrtc.js`, `test_fhe.js`
- Rebuild FHE WASM: `npm run build:fhe`
- Local SPA preview (with fallback): `cd frontend && npx serve -s dist`