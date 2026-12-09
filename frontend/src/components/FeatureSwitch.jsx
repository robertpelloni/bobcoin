// Gating primitives for the "parity default / superiority on a switch" model.

import { Navigate } from 'react-router-dom';
import { useFeatures } from '../FeatureContext.jsx';

/**
 * Render children only when `flag` is active; otherwise render `fallback` (default nothing).
 * Used to show/hide individual modules, nav items, and UI blocks per feature tier.
 */
export function FeatureSwitch({ flag, children, fallback = null }) {
  const { isFeatureActive } = useFeatures();
  return isFeatureActive(flag) ? children : fallback;
}

/**
 * Route guard: if `flag` is inactive, redirect to `to` (default home) instead of rendering.
 * This keeps superior pages unreachable in Parity Mode even if a URL is typed directly.
 */
export function FeatureRoute({ flag, to = '/', children }) {
  const { isFeatureActive } = useFeatures();
  if (!isFeatureActive(flag)) {
    return <Navigate to={to} replace />;
  }
  return children;
}

/**
 * The Parity ⇄ Superiority master switch. In Parity Mode the surface shows only the
 * category-archetype feature set; flipping to Superiority Mode reveals bobmania's
 * advanced/unique layer. This is the single control that proves "we match, and when we
 * flip a switch we do much more."
 */
export function ParityToggle({ className = '' }) {
  const { flags, toggleParity } = useFeatures();
  const superiority = !flags.parityOnly;
  return (
    <button
      type="button"
      onClick={toggleParity}
      className={`parity-toggle ${className}`}
      aria-pressed={superiority}
      title={
        superiority
          ? 'Superiority Mode: showing bobmania advanced features. Click to return to Parity Mode.'
          : 'Parity Mode: matching the category archetype. Click to reveal bobmania superior features.'
      }
    >
      <span className="parity-toggle-label">{superiority ? 'SUPERIORITY' : 'PARITY'}</span>
      <span className="parity-toggle-switch" data-on={superiority} />
    </button>
  );
}
