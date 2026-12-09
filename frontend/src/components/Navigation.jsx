import { useState, useEffect } from 'react';
import { NavLink } from 'react-router-dom';
import { useFeatures } from '../FeatureContext.jsx';
import { ParityToggle } from './FeatureSwitch.jsx';
import './Navigation.css';

// Nav items are tagged with a feature flag (see ../features.js) so the "parity default /
// superiority on a switch" model drives what is shown. Items are ordered so the
// category-archetype (parity) destinations lead, and bobmania's advanced/unique modules
// follow (hidden until Superiority Mode is enabled). Ordering is the reference layout the
// mobile and whitelabel surfaces mirror.
const NAV_ITEMS = [
    // Parity tier — the rhythm-dance category core (default visible)
    { to: '/',          icon: '🎮', label: 'HOME',        flag: 'home' },
    { to: '/songs',     icon: '🎵', label: 'SONGS',       flag: 'songSelect' },
    { to: '/results',   icon: '🏆', label: 'RESULTS',     flag: 'results' },
    { to: '/trophies',  icon: '🏆', label: 'PROGRESS',    flag: 'progression' },
    { to: '/system',    icon: '🖥️', label: 'SYSTEM',      flag: 'systemStatus' },
    { to: '/mobile',    icon: '📱', label: 'MOBILE',      flag: 'mobile' },
    { to: '/manual',    icon: '📖', label: 'MANUAL',      flag: 'manual' },

    // Superior tier — bobmania-unique / beyond the category (hidden in Parity Mode)
    { to: '/wallet',     icon: '🔒', label: 'WALLET',     flag: 'advancedEconomy' },
    { to: '/vault',      icon: '📦', label: 'VAULT',      flag: 'advancedEconomy' },
    { to: '/dex',        icon: '📈', label: 'DEX',        flag: 'advancedEconomy' },
    { to: '/swap',       icon: '💱', label: 'SWAP',       flag: 'advancedEconomy' },
    { to: '/staking',    icon: '🥩', label: 'STAKING',    flag: 'advancedEconomy' },
    { to: '/casino',     icon: '🎰', label: 'CASINO',     flag: 'advancedEconomy' },
    { to: '/multisig',   icon: '🤝', label: 'MULTISIG',   flag: 'advancedEconomy' },
    { to: '/explorer',   icon: '🔍', label: 'EXPLORER',   flag: 'advancedEconomy' },
    { to: '/supernode',  icon: '💾', label: 'SUPERNODE',  flag: 'decentralizedInfra' },
    { to: '/market',     icon: '📦', label: 'MARKET',     flag: 'decentralizedInfra' },
    { to: '/governance', icon: '⚖️', label: 'GOVERNANCE', flag: 'governance' },
];

export function Navigation() {
    const { isFeatureActive } = useFeatures();
    const [isMobile, setIsMobile] = useState(window.innerWidth < 768);
    const [deferredPrompt, setDeferredPrompt] = useState(null);

    useEffect(() => {
        const handleResize = () => setIsMobile(window.innerWidth < 768);
        window.addEventListener('resize', handleResize);

        const handlePrompt = (e) => {
            e.preventDefault();
            setDeferredPrompt(e);
        };
        window.addEventListener('beforeinstallprompt', handlePrompt);

        return () => {
            window.removeEventListener('resize', handleResize);
            window.removeEventListener('beforeinstallprompt', handlePrompt);
        };
    }, []);

    const handleInstall = async () => {
        if (!deferredPrompt) {
            return;
        }
        deferredPrompt.prompt();
        const { outcome } = await deferredPrompt.userChoice;
        if (outcome === 'accepted') {
            setDeferredPrompt(null);
            // Achievement trigger would happen here
        }
    };

    // Keep only the currently-active features (parity visible, superior gated).
    const visibleItems = NAV_ITEMS.filter((item) => isFeatureActive(item.flag));

    if (isMobile) {
        // Mobile: a compact icon bar — the same destinations, parity-first.
        const mobileItems = visibleItems.slice(0, 5);
        return (
            <nav className="mobile-nav">
                {mobileItems.map((item) => (
                    <NavLink key={item.to} to={item.to} className="mobile-item">
                        <span className="icon">{item.icon}</span>
                    </NavLink>
                ))}
                {deferredPrompt && (
                    <button type="button" onClick={handleInstall} className="mobile-item" style={{ background: 'none', border: 'none', padding: 0 }}>
                        <span className="icon">📲</span>
                    </button>
                )}
                <div className="mobile-item"><ParityToggle /></div>
            </nav>
        );
    }

    return (
        <nav className="cyber-nav">
            <div className="nav-brand">BOBCOIN_NET</div>
            <div className="nav-links">
                {deferredPrompt && (
                    <button type="button" className="nav-item active" onClick={handleInstall} style={{ color: '#f0f', borderColor: '#f0f', background: 'rgba(255, 0, 255, 0.1)' }}>
                        <span className="icon">📲</span> INSTALL APP
                    </button>
                )}
                {visibleItems.map((item) => (
                    <NavLink key={item.to} to={item.to} className={({ isActive }) => isActive ? "nav-item active" : "nav-item"}>
                        <span className="icon">{item.icon}</span> {item.label}
                    </NavLink>
                ))}
                <ParityToggle />
            </div>
            <div className="nav-status">ONLINE</div>
        </nav>
    );
}
