// ParityGate.jsx — route-level enforcement of the parity-first presentation (Master Directive §3A).
//
// Navigation filtering alone leaves advanced *routes* reachable by direct URL, which breaks
// strict competitor parity (MetaMask has no /casino or /governance). This guard wraps the router
// Outlet: if the current path belongs to an 'advanced' feature and we are in 'standard' mode,
// it redirects to the competitor-standard home (/wallet). Advanced features are NEVER deleted —
// only gated until the Standard ⇄ Advanced switch is flipped.
//
// The route→feature map lives here (not in featureTiers.js) to keep routing knowledge in one
// routing-adjacent place; featureTiers.js owns the tier policy.

import { Navigate, useLocation } from 'react-router-dom';
import { usePresentationMode } from '../PresentationModeContext';

// Maps each app route to its feature id in featureTiers.FEATURES. Anything unmapped passes through.
const ROUTE_FEATURES = {
    '/': 'arcade',        // index = Arcade → Mint hub
    '/wallet': 'wallet',
    '/governance': 'governance',
    '/mobile': 'mobile',
    '/market': 'storage',
    '/supernode': 'supernode',
    '/system': 'system',
    '/explorer': 'explorer',
    '/trophies': 'trophies',
    '/casino': 'casino',
    '/swap': 'swap',
    '/gallery': 'gallery',
    '/staking': 'staking',
    '/dex': 'dex',
    '/vault': 'vault',
    '/multisig': 'multisig',
    '/manual': 'manual',
};

// The competitor-standard home surface (MetaMask/Phantom parity lands on the wallet).
const STANDARD_HOME = '/wallet';

export function ParityGate({ children }) {
    const { isFeatureVisible } = usePresentationMode();
    const location = useLocation();
    const featureId = ROUTE_FEATURES[location.pathname];

    // Gate only known advanced routes in standard mode; unknown/matching routes pass through.
    if (featureId && !isFeatureVisible(featureId)) {
        return <Navigate to={STANDARD_HOME} replace />;
    }
    return children;
}