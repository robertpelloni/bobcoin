# React Native Mobile Migration — Architecture Plan (IDEAS #8)

> **Status:** Tier-3 warm-keeping spike (per the "every project gets love" baseline-slice rule).
> This is an architecture + feasibility plan, **not** a half-built app. It keeps the mobile
> initiative coherent and ready to execute when its window opens. Scope: map the existing
> React web wallet to React Native, identify what shares / what is native / what is blocked,
> and lay out a phased build plan with the real risks named up front.

## 1. Why mobile (the product goal)

The web PWA already delivers the full Sovereign Network (wallet, market/governance, storage,
casino, explorer). Mobile adds the one thing the browser cannot: **native Proof-of-Vitality
hardware access** — camera, GPS, motion sensors, Bluetooth, background/foreground services, and
push notifications. That unlocks the IDEAS #5 "Physical Mining / wearables" vision and makes
"Proof-of-Vitality" (steps, movement, real-world activity) a first-class consensus input.

## 2. Target stack

| Concern | Choice | Rationale |
|---|---|---|
| Framework | **React Native + Expo** (managed, EAS builds) | Fastest path to iOS + Android from one codebase; over-the-air JS updates; no Xcode/Android Studio ceremony to start. |
| Language | TypeScript (migrate shared JS) | Type-safety across the shared core. |
| Navigation | `expo-router` or `@react-navigation` | Mirrors the existing 17-route dashboard as tab + stack navigators. |
| Local storage | `expo-secure-store` / `react-native-keychain` | Replaces `localStorage` for the AES-256-GCM vault + seed material (hardware-backed where available). |
| Crypto | `react-native-quick-crypto` (or `expo-crypto` + TweetNaCl JS) | Ed25519 signing (TweetNaCl is pure JS and runs as-is); AES-GCM vault needs a native Web-Crypto shim. |

## 3. What is SHARED (write once — extract into a `bobcoin-core` package)

These are platform-agnostic today and move to a shared module consumed by both web and RN:

- **API client** — `frontend/src/api.js` (`submitLatticeBlock`, `getLatticeFrontier`,
  `getLatticeChain`, `getLatticeAnchors`, market/governance/HTLC calls). Plain `fetch`; runs
  unchanged in RN.
- **Consensus types & hashing** — block shapes, deterministic Merkle/leaf hashing, state-root
  computation. Pure functions; port directly.
- **HD wallet / key derivation** — `cryptoUtils.js` (`generateMnemonic`, `deriveKeypair`, the
  BIP-44-style path `m/44'/1337'/{index}`). TweetNaCl `sign.keyPair.fromSeed` is pure JS →
  identical keypairs on web and RN (verified cross-runtime parity already holds).
- **Achievement logic** — `AchievementService.js` rules (the UI trigger layer differs, the rules
  are shared).
- **Business logic** — AMM math (`x*y=k`), demurrage, quadratic-voting weight, staking/multi-sig
  validation, HTLC secret/hash checks.

> Extraction step 0: lift these into `packages/bobcoin-core` (or `shared/`) with unit tests, so
> web and RN both import them. This is the single highest-value prerequisite.

## 4. What is NATIVE (re-implement in RN)

- **UI screens** — the 17 dashboard routes become RN screens. Reuse the *layout* and CSS-in-JS
  tokens, but rebuild with RN components (`View`/`Text`/`Pressable`). The cyberpunk styling maps
  to `StyleSheet` + `nativewind` (Tailwind for RN) if desired.
- **Navigation** — route table in `App.jsx` → React Navigation navigators.
- **Forms & modals** — `SignConfirmModal` (Lattice Guardian) → RN modal with the same raw-block
  manifest + "Authorize & Sign." Critical security surface — keep the exact manifest semantics.
- **Camera / sensors / GPS / Bluetooth** — the new Proof-of-Vitality capture layer (the whole
  point of mobile). `expo-camera`, `expo-sensors`, `expo-location`.
- **Push notifications** — `expo-notifications` for governance quorum / market fills / challenge
  windows.
- **Secure storage** — vault + seed → SecureStore/Keychain (never AsyncStorage for secrets).

## 5. What is BLOCKED / needs a decision (name the risks now)

1. **WebTorrent / WebRTC seeding (SPoRA).** The web supernode seeds via WebTorrent over WebRTC.
   RN has **no browser WebRTC**; `react-native-webrtc` exists but bridging a full BitTorrent
   client in RN is a large, separate project. **Decision:** mobile v1 treats seeding as a
   server-mediated capability (the Go supernode seeds on the user's behalf; the phone reports
   proof-of-storage attestations), OR mobile ships read/wallet-only and defers on-device seeding.
   This mirrors the IDEAS #13 finding: WebRTC is the hard transport, not the crypto.
2. **Three.js 3D views** (Consensus Matrix, CyberGrid3D). RN has no DOM/WebGL. Options:
   `expo-three` + `expo-gl` (possible but heavy) or **drop 3D on mobile** (render the consensus
   state as 2D lists/charts). Recommendation: drop 3D for v1; it is visual sugar, not function.
3. **WASM FHE (go-fhe browser client).** RN's WASM support is limited and the lattigo WASM is
   12 MB. Recommendation: route mobile blind-scoring through the **`go-fhe` HTTP service
   (`:4010`)** instead of in-browser WASM — the phone encrypts with a native lib or asks the
   service, keeping node-seal/go-fhe as the oracle. (Reuses the existing trust split.)
4. **node-seal (Microsoft SEAL WASM).** Same as above — use the HTTP oracle, not local WASM.

## 6. Phased plan (when the window opens)

- **Phase 0 — Extract `bobcoin-core`.** Shared API + crypto + consensus + business logic, unit
  tested, consumed by the existing web app (no behavior change). Prerequisite for everything.
- **Phase 1 — Expo scaffold + wallet.** Read-only wallet: derive accounts from the mnemonic,
  show balances/history via `bobcoin-core`, secure seed storage. Proves crypto + API in RN.
- **Phase 2 — Sign & submit.** Lattice Guardian manifest modal + block signing/submission. The
  security-critical path — port the pre-sign manifest semantics exactly.
- **Phase 3 — Market / governance / explorer** screens (read + the core write actions).
- **Phase 4 — Proof-of-Vitality hardware.** Camera/sensor/GPS capture → vitality attestations →
  the ZK/oracle pipeline. The mobile-native payoff.
- **Phase 5 — (optional) on-device seeding** via `react-native-webrtc` + a BT client, if the
  server-mediated storage model is not sufficient.

## 7. Open questions for the product owner
- Expo managed workflow vs bare RN (managed is faster; bare needed for exotic native modules)?
- Is **on-device WebTorrent seeding** a v1 requirement, or is server-mediated storage acceptable
  (this is the single biggest scope lever — see §5.1)?
- Target platforms: iOS + Android, or Android-first (hardware/wearables skew Android)?
- Do we drop 3D on mobile (recommended) or invest in `expo-three`?

> **Bottom line:** the web app is the reference implementation; `bobcoin-core` extraction is the
> real prerequisite. Crypto and API already port cleanly. The genuinely hard, mobile-specific work
> is **WebRTC seeding** (defer via server-mediated storage) and **Proof-of-Vitality hardware
> capture** (the new value). Keep this warm with Phase 0 so the migration is a re-skin + native
> capture, not a rewrite.
