# HANDOFF — LATTICE ARCADE v8.117.60 (2026-04-03)

> NOTE: a background process periodically overwrites this file with stale
> "do-NOT-port-to-Go" content. This is the authoritative latest handoff. The
> durable result lives in git (the `go-fhe/` module + frontend), not in this file.

## HEADLINE: native-Go FHE is COMPLETE end-to-end (the "port to Go" blocker is gone)

The one thing not in Go — fully-homomorphic-encryption blind scoring, long documented
as "blocked on serialization, do NOT port to Go" — is now a complete, proven, running,
browser-integrated Go-native system. This overturns that old stance.

### What exists now (all committed & tested)
- **`go-fhe/fhe.go`** (lattigo v6 **BGV**) — `BlindScorer`: encrypt -> (score+bonus)xFactor
  -> decrypt, exact node-seal-oracle parity ((5000+10)x2 = 10020), zero JS. `Oracle`
  (blind evaluator, NO secret key), `Marshal/UnmarshalCiphertext`, shared
  `defaultParameters()`/`evaluateCore()`. 4/4 Go tests green.
- **`go-fhe/cmd/fhe-service`** — runnable HTTP blind oracle on :4010
  (GET /fhe/health, POST /fhe/evaluate), secure CORS (local-origin allowlist).
- **`go-fhe/wasm/`** — Go->WASM browser client (`bobcoinEncryptScore`/`DecryptScore`/
  `PublicKey`), PROVEN to run in a WASM runtime and produce byte-compatible ciphertexts
  (1,573,262 bytes, matching the Go service).
- **Frontend** — `GoFheClient.js` (lazy WASM loader + oracle caller), `npm run build:fhe`
  (regenerates the gitignored 12.5MB public/fhe.wasm), a live "Go-Native FHE
  Blind-Scoring Lab" in SystemStatus, and the `testFHE` demo now runs the Go-native
  path PRIMARY with automatic node-seal fallback (formula unified to (score+10)x2).

### Key facts for successors
- **lattigo v6 gotchas**: BFV merged into **BGV**; `GenKeyPairNew()`; ciphertext
  `MarshalBinary` via `Element[T]`. v4 is deprecated — use v6.
- **node-seal FHE is demo-only** (`testFHE` in Dashboard), NOT the production mint
  (`handleMint` -> `submitProof` is the SP1 ZK path). So the FHE swap was low-risk.
- **The dual-path is DELIBERATE and correct**: Go-native primary + node-seal fallback,
  because outright retiring node-seal would break scoring if :4010/WASM are down.
- **`public/fhe.wasm` is a gitignored build artifact** — never commit it (regenerate via
  `npm run build:fhe`).
- **Formula mismatch**: node-seal oracle = (score*2)+500; go-fhe = (score+bonus)xFactor.
  The testFHE Go path uses (score+10)x2; the fallback keeps (score*2)+500.

### Also this session (committed & pushed)
- Test reliability: flaky Go suites made deterministic (fixed a real WebSocket write-race).
- Security: frontend vulnerabilities 9 -> 0 (critical ReDoS + high ws); CORS wildcards fixed.
- UI: 204 tooltips across 17 pages; FHE status card + live Blind-Scoring Lab.
- Robustness: bounded unbounded network calls; service lifecycle Shutdown().
- Governance: VERSION/CHANGELOG/ROADMAP/IDEAS/TODO/MEMORY/DEPLOY all synced to v8.117.60.

## What's next (remaining, all optional / need direction)
- **React Native** (IDEAS #8) or **SP1-ZK proving** (blocked: no Windows cargo-prove).
- **Production deploy of the go-fhe service** if the Go-native path should be live.
- Investigate the runaway background process that rewrites docs + commits between mine.

## 2026-12-08 — fix(server.js): /process must carry height + staked_balance (found by OmniCore live rig)

`/process` reconstructed blocks without `height`/`staked_balance`, so the Block constructor defaulted both to 0 and Lattice.js:217 (`height === frontier.height + 1`) rejected EVERY post-open block with "Invalid link" — for any client, not just OmniCore. Two fields added to the reconstruction (with comment). Verified live: OmniCore's BobcoinClient send `542c158d…21a83` accepted and confirmed end-to-end against a local node (LATTICE_PORT=4200).

Related notes for successors: (1) `game-server` `/mint` returns `Math.random()` display hashes and never creates a real lattice send — its SYSTEM_WALLET is per-boot random; the legitimate first-account path is an `open` with `link:'SYSTEM_GENESIS'` on an empty lattice. (2) SPoRA challenges are locally derivable (`parseInt(previousHash.substr(0,8),16)`); the :8081 supernode just computes the same value. (3) Lite clients now attach `{spora:{challenge}}` on send blocks — the verifier reads `spora.challenge` on every non-genesis block and crashed on null.
