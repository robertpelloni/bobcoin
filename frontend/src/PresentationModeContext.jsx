// PresentationModeContext.jsx — the global Standard ⇄ Advanced switch (Master Directive §3A).
//
// Provides the whole app with the active presentation mode and per-feature visibility.
// 'standard' (default) matches competitors and hides Bobcoin's superior/unique features;
// 'advanced' reveals them. Persisted to localStorage so the choice survives reloads.
// Consumers call usePresentationMode() and read isFeatureVisible(id) / isAdvanced.

import React, { createContext, useContext, useState, useEffect, useCallback } from 'react';
import { MODES, isFeatureVisible as featureVisible, visibleFeatureIds } from './featureTiers';

const PresentationModeContext = createContext({
    // Safe defaults if ever rendered outside the provider (defensive: high-fanout shared context).
    mode: MODES.STANDARD,
    isAdvanced: false,
    setMode: () => {},
    toggleMode: () => {},
    isFeatureVisible: () => true,
    visibleFeatureIds: () => [],
    MODES,
});
const STORAGE_KEY = 'bobcoin.presentationMode';

export function PresentationModeProvider({ children }) {
    // Default to STANDARD — parity with competitors is the resting state per the directive.
    const [mode, setModeState] = useState(() => {
        try {
            return localStorage.getItem(STORAGE_KEY) || MODES.STANDARD;
        } catch {
            return MODES.STANDARD;
        }
    });

    useEffect(() => {
        try {
            localStorage.setItem(STORAGE_KEY, mode);
        } catch { /* private mode / storage full — non-fatal */ }
    }, [mode]);

    const setMode = useCallback((next) => {
        setModeState(next === MODES.ADVANCED ? MODES.ADVANCED : MODES.STANDARD);
    }, []);

    const toggleMode = useCallback(() => {
        setModeState((m) => (m === MODES.ADVANCED ? MODES.STANDARD : MODES.ADVANCED));
    }, []);

    const isAdvanced = mode === MODES.ADVANCED;
    const isFeatureVisible = useCallback((id) => featureVisible(id, mode), [mode]);

    return (
        <PresentationModeContext.Provider
            value={{
                mode,
                isAdvanced,
                setMode,
                toggleMode,
                isFeatureVisible,
                visibleFeatureIds: () => visibleFeatureIds(mode),
                MODES,
            }}
        >
            {children}
        </PresentationModeContext.Provider>
    );
}

export function usePresentationMode() {
    return useContext(PresentationModeContext);
}