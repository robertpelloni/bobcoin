// Feature registry for bobmania's "Parity by default, superiority on a switch" model.
//
// Every customer-facing module is tagged with a tier:
//   'parity'   -> what a rhythm-dance game in the category ships. Visible by default.
//   'superior' -> bobmania-unique or beyond-category capability. Kept in full, but
//                 HIDDEN by default (parity mode) and revealed only in Superiority Mode
//                 (or when a per-feature override forces it on).
//
// This is the single source of truth for what a given surface shows. The web client,
// mobile app, and whitelabel pages all read these flags so parity and superiority stay
// consistent across surfaces, and so we can A/B layout variants behind the same gates.

export const FEATURES = {
  // ---- Parity tier: the category-archetype feature set (default visible) ----
  home:          { tier: 'parity',   label: 'Home / Onboarding' },
  songSelect:    { tier: 'parity',   label: 'Song Select' },
  gameplay:      { tier: 'parity',   label: 'Gameplay HUD' },
  results:       { tier: 'parity',   label: 'Results / Evaluation' },
  profile:       { tier: 'parity',   label: 'Profile / Dancer Card' },
  progression:   { tier: 'parity',   label: 'Progression / Unlocks' },
  leaderboard:   { tier: 'parity',   label: 'Leaderboards' },
  gallery:       { tier: 'parity',   label: 'Gallery / Songs' },
  marketplace:   { tier: 'parity',   label: 'Marketplace' },
  fitness:       { tier: 'parity',   label: 'Fitness / Sweat' },
  multiplayer:   { tier: 'parity',   label: 'Multiplayer / NetRoom' },
  search:        { tier: 'parity',   label: 'Search / Playlists' },
  settings:      { tier: 'parity',   label: 'Settings' },
  systemStatus:  { tier: 'parity',   label: 'System Status' },
  mobile:        { tier: 'parity',   label: 'Mobile Companion' },
  manual:        { tier: 'parity',   label: 'Manual' },

  // ---- Superior tier: bobmania-unique / beyond the category (hidden in parity mode) ----
  advancedEconomy:    { tier: 'superior', label: 'On-chain Economy (Wallet/Vault/DEX/Swap/Staking/Casino/MultiSig/Mint/Explorer)' },
  decentralizedInfra: { tier: 'superior', label: 'Decentralized Infra (Supernode/Storage/Swarm)' },
  governance:         { tier: 'superior', label: 'Governance' },
  vrTooling:          { tier: 'superior', label: 'Advanced Engine / VR / Ghost Tooling' },
  // Sub-feature within the song-select surface: bobmania's added organizational layer
  // (custom group wheel + played/unplayed filter) beyond competitor song-select.
  songSelectOrganize: { tier: 'superior', label: 'Song-Select Power Organization (Group Wheel + Played Filter)' },
  // Sub-feature within the results surface: bobmania's added deep-analysis graph.
  resultsAnalysis:   { tier: 'superior', label: 'Results Deep-Analysis Graph' },
};

// Default flag state. `parityOnly` is the master switch:
//   true  = Parity Mode (category parity; superior features hidden)
//   false = Superiority Mode (parity + bobmania's advanced/unique layer)
export const DEFAULT_FLAGS = {
  parityOnly: true,
  enabled: {}, // per-feature overrides: { [flag]: true|false }
};

/**
 * Resolve whether a feature should be active given the current flag state.
 * - Parity features are on by default (unless explicitly disabled).
 * - Superior features are hidden in parity mode and shown in Superiority Mode,
 *   with per-feature overrides able to force either way.
 */
export function isFeatureActive(flag, flags = DEFAULT_FLAGS) {
  const feature = FEATURES[flag];
  if (!feature) return true; // unknown flag: don't hide anything

  const override = flags.enabled?.[flag];

  if (feature.tier === 'parity') {
    return override !== false;
  }

  // superior tier
  if (override === true) return true;
  if (override === false) return false;
  return !flags.parityOnly;
}

/** Convenience: list of active flags, useful for debugging / diagnostics panels. */
export function activeFeatureList(flags = DEFAULT_FLAGS) {
  return Object.keys(FEATURES).filter((f) => isFeatureActive(f, flags));
}
