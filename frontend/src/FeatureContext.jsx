// React context that exposes the feature-flag state (see ./features.js) to the tree.
//
// State is persisted to localStorage so a player's "Parity Mode ⇄ Superiority Mode"
// choice and any per-feature overrides survive reloads and apply consistently across
// the web client, mobile wrapper, and whitelabel surfaces.

import { createContext, useContext, useEffect, useMemo, useState, useCallback } from 'react';
import { FEATURES, DEFAULT_FLAGS, isFeatureActive } from './features.js';

const STORAGE_KEY = 'bobmania.featureFlags.v1';

const FeatureContext = createContext(null);

function loadFlags() {
  if (typeof window === 'undefined') {
    return DEFAULT_FLAGS;
  }
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return DEFAULT_FLAGS;
    }
    const parsed = JSON.parse(raw);
    return {
      parityOnly: parsed.parityOnly ?? DEFAULT_FLAGS.parityOnly,
      enabled: parsed.enabled ?? {},
    };
  } catch {
    return DEFAULT_FLAGS;
  }
}

export function FeatureProvider({ children }) {
  const [flags, setFlags] = useState(loadFlags);

  useEffect(() => {
    try {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(flags));
    } catch {
      /* storage unavailable (private mode / SSR) — flags stay in memory */
    }
  }, [flags]);

  const isFeatureActiveMemo = useCallback((flag) => isFeatureActive(flag, flags), [flags]);

  const setFeature = useCallback((flag, value) => {
    setFlags((prev) => ({ ...prev, enabled: { ...prev.enabled, [flag]: value } }));
  }, []);

  // Master toggle between Parity Mode and Superiority Mode.
  const toggleParity = useCallback(() => {
    setFlags((prev) => ({ ...prev, parityOnly: !prev.parityOnly }));
  }, []);

  const setParityOnly = useCallback((value) => {
    setFlags((prev) => ({ ...prev, parityOnly: !!value }));
  }, []);

  const value = useMemo(
    () => ({ flags, isFeatureActive: isFeatureActiveMemo, setFeature, toggleParity, setParityOnly, FEATURES }),
    [flags, isFeatureActiveMemo, setFeature, toggleParity, setParityOnly]
  );

  return <FeatureContext.Provider value={value}>{children}</FeatureContext.Provider>;
}

export function useFeatures() {
  const ctx = useContext(FeatureContext);
  if (!ctx) {
    throw new Error('useFeatures must be used within a <FeatureProvider>');
  }
  return ctx;
}

/** Shorthand for a single feature's active state. */
export function useFeature(flag) {
  return useFeatures().isFeatureActive(flag);
}
