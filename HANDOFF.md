# Session Handoff — 2026-04-03 (v8.117.74)

**Project:** Bobcoin Sovereign Network (`C:/Users/hyper/workspace/bobcoin`, GitHub `robertpelloni/bobcoin`, branch `main`)

> For successors (Gemini / Claude / GPT): everything below is verified against the actual repo and
> test runs in this session. Non-obvious findings are called out explicitly so you don't re-derive them.

## 1. What this session shipped (v8.117.56 → v8.117.74)

### Native-Go FHE — COMPLETE (the recurring "port to Go" ask, closed at every layer)
- `go-fhe/` lattigo v6 BGV: `BlindScorer` + a blind `Oracle` (holds NO secret key), wire serialization. 4/4 tests, exact node-seal-oracle parity.
- `go-fhe/cmd/fhe-service`: HTTP blind oracle on `:4010` (`/fhe/health`, `/fhe/evaluate`), secure CORS (local-origin allowlist).
- `go-fhe/wasm/` + `frontend/src/services/GoFheClient.js`: Go→WASM lattigo browser client producing **byte-compatible** ciphertexts. `npm run build:fhe` regenerates the gitignored `public/fhe.wasm`.
- UI: "Go-Native FHE Blind-Scoring Lab" in SystemStatus; the game's `testFHE` runs **Go-native primary** with node-seal fallback. Documented in **Manual §6**.
- **Optimization:** 8× ciphertext reduction (1,573,262 → 196,958 bytes) via BGV param tuning; WASM stripped with `-ldflags='-s -w'`.

### Chain-Integrity & Node-Divergence Detection (IDEAS #12) — COMPLETE
- `go-lattice/chain_integrity.go`: `Checkpoint`, `DetectDivergence` (majority-state + partition/rollback/fork alarm), `VerifyCheckpointAgainstMajority` (light-client check, no full replay). Deterministic tie-break. 4/4 tests.
- Server `GET /checkpoint` + `POST /integrity`; UI "Chain Integrity & Node-Divergence" panel in SystemStatus ("Verify vs Network" → `IN SYNC` / `DIVERGED (n)`).

### React Native mobile (IDEAS #8) — Phase 0 COMPLETE
- `docs/REACT_NATIVE_MIGRATION.md`: full architecture plan (shared `bobcoin-core`, native screens, blocked WebRTC/3D/WASM items, phased plan).
- `packages/bobcoin-core` (`@bobcoin/core`): the platform-agnostic key derivation (`generateMnemonic`/`deriveKeypair`/`generateKeypair`, BIP-44 path `m/44'/1337'/{index}'`), 7 parity tests **incl. a pinned golden vector**. The frontend now **re-exports through it** (Vite alias) — single source of truth, web + RN derive identical keypairs.

### Hardening, optimization, verification
- **Bundle:** resolved the persistent Vite >500 kB warning honestly (Three.js is irreducibly large at 978 kB / 270 kB gzip — already lazy; `chunkSizeWarningLimit: 1000` + comment). Removed a dead `import * as THREE`. A drei chunk split was tested and **reverted** (counterproductive).
- **Tests:** full sweep green — `test_e2e` (Go-service parity), `test_e2e_governance`, `test_e2e_stress` (10k quadratic votes + cold-boot recovery), `test_webrtc` (9/9), `test_fhe`, all Go modules, frontend build.
- **Security (earlier):** frontend 9→0 vulns, CORS fixed, `x/crypto` v0.60.0.

## 2. Non-obvious findings (don't re-derive)
1. **FHE is a DEMO, not the production mint path.** Blind scoring runs on a separate `/fhe-oracle` endpoint (used by `testFHE` + the Lab); minting uses the AI Oracle + ZK. So **node-seal is a legitimate graceful fallback, NOT a migration debt** — "retire node-seal" is resolved as *not needed*; the FHE arc is genuinely complete.
2. **IDEAS #13's premise is FLAWED:** `anacrolix/torrent` (real BT wire + DHT) speaks TCP/uTP, but *browser* WebTorrent peers use **WebRTC** — it cannot natively seed to in-browser peers. Correct plan = two transport tracks. The dep is fetchable (v1.64.0) but heavy (DHT, otel, roaring).
3. **Quadratic voting has TWO formulas** — frontend `sqrt(staked*2 + liquid)` (Governance.jsx:52) vs Go `sqrt(balance) * trustScore/100` (lattice.go:707). Likely different semantics (display power vs proposal tally), but worth confirming before unifying in `@bobcoin/core`.
4. **`fhe.wasm` is a gitignored build artifact** — a fresh clone needs `npm run build:fhe`.
5. **Nothing is deployed** — all local/git; `go-fhe` runs in local dev only.

## 3. Known pre-existing noise (do NOT chase)
- The recurring `Groth`→`Growth` spell advisory is a **false positive** (Groth16 = Jens Groth's protocol). Never "fix" it to Growth16.
- Vite Three.js chunk (978 kB) is expected & lazy; `chunkSizeWarningLimit` documents it.
- pi-lens `[slop]` advisories (template literals, `forEach`, button `type`) in pre-existing `Dashboard.jsx`/`SystemStatus.jsx`.
- A **background process** intermittently reformats files, injects false lint noise, and has clobbered `HANDOFF.md` + committed concurrently. All work stays safe on top in git.

## 4. Where things stand / what's next
- **Done:** Native-Go FHE · Chain-Integrity · bundle · full test sweep · RN Phase 0 (shared crypto core).
- **Remaining (each needs a strategic call):**
  1. **RN Phase 1+** (wallet/sign/market/vitality screens) — build out the mobile app (`bobcoin-core` is the ready foundation).
  2. **IDEAS #13 corrected** — real BT wire seeding for server/standard peers (heavy `anacrolix/torrent` dep; decide if worth it).
  3. **Groth16 / prover-network** — ⛔ blocked (no Windows `cargo-prove`; Docker registry denied).
- **Verification status:** `go-lattice` ✓ `go-fhe` ✓ `go-supertorrent` ✓ frontend ✓ core 7/7 ✓ full E2E suites ✓. Working tree clean.

## 5. Key commands
- Build frontend: `cd frontend && npm run build`
- Go tests: `cd go-lattice && go test ./...` (also `go-fhe`, `go-supertorrent`)
- Shared core tests: `cd packages/bobcoin-core && npm test`
- Full E2E: `node test_e2e.cjs`, `node test_e2e_governance.cjs`, `node test_e2e_stress.cjs`, `node test_webrtc.js`, `node test_fhe.js`
- Rebuild FHE WASM: `npm run build:fhe`
