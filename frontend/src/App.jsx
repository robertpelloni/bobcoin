import { Suspense, lazy } from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { Layout } from './components/Layout';
import { NetworkProvider } from './NetworkContext';
import { FeatureProvider } from './FeatureContext.jsx';
import { FeatureRoute } from './components/FeatureSwitch.jsx';

const Dashboard = lazy(() => import('./pages/Dashboard').then(module => ({ default: module.Dashboard })));
const Wallet = lazy(() => import('./pages/Wallet').then(module => ({ default: module.Wallet })));
const Governance = lazy(() => import('./pages/Governance').then(module => ({ default: module.Governance })));
const Mobile = lazy(() => import('./pages/Mobile').then(module => ({ default: module.Mobile })));
const StorageMarket = lazy(() => import('./pages/StorageMarket').then(module => ({ default: module.StorageMarket })));
const Supernode = lazy(() => import('./pages/Supernode').then(module => ({ default: module.Supernode })));
const SystemStatus = lazy(() => import('./pages/SystemStatus').then(module => ({ default: module.SystemStatus })));
const Explorer = lazy(() => import('./pages/Explorer').then(module => ({ default: module.Explorer })));
const Trophies = lazy(() => import('./pages/Trophies').then(module => ({ default: module.Trophies })));
const Casino = lazy(() => import('./pages/Casino').then(module => ({ default: module.Casino })));
const Swap = lazy(() => import('./pages/Swap').then(module => ({ default: module.Swap })));
const Gallery = lazy(() => import('./pages/Gallery').then(module => ({ default: module.Gallery })));
const Staking = lazy(() => import('./pages/Staking').then(module => ({ default: module.Staking })));
const DEX = lazy(() => import('./pages/DEX').then(module => ({ default: module.DEX })));
const Vault = lazy(() => import('./pages/Vault').then(module => ({ default: module.Vault })));
const MultiSig = lazy(() => import('./pages/MultiSig').then(module => ({ default: module.MultiSig })));
const Manual = lazy(() => import('./pages/Manual').then(module => ({ default: module.Manual })));
const SongSelect = lazy(() => import('./pages/SongSelect').then(module => ({ default: module.SongSelect })));
const Results = lazy(() => import('./pages/Results').then(module => ({ default: module.Results })));

function RouteFallback() {
  return (
    <div style={{ padding: '2rem', textAlign: 'center', color: '#0ff', letterSpacing: '2px' }}>
      LOADING SOVEREIGN MODULE...
    </div>
  );
}

function App() {
  return (
    // FeatureProvider wraps the whole app so the "parity default / superiority on a switch"
    // flag state is available to every route, nav item, and UI module, and persists across
    // the web client, mobile wrapper, and whitelabel surfaces.
    <FeatureProvider>
      <NetworkProvider>
        <Router>
          <Suspense fallback={<RouteFallback />}>
            <Routes>
              <Route path="/" element={<Layout />}>
                {/* Parity tier (category-archetype) — always reachable */}
                <Route index element={<Dashboard />} />
                <Route path="mobile" element={<Mobile />} />
                <Route path="system" element={<SystemStatus />} />
                <Route path="trophies" element={<Trophies />} />
                <Route path="songs" element={<SongSelect />} />
                <Route path="results" element={<Results />} />
                <Route path="gallery" element={<Gallery />} />
                <Route path="manual" element={<Manual />} />

                {/* Superior tier (bobmania-unique) — gated; hidden in Parity Mode */}
                <Route path="wallet" element={<FeatureRoute flag="advancedEconomy"><Wallet /></FeatureRoute>} />
                <Route path="governance" element={<FeatureRoute flag="governance"><Governance /></FeatureRoute>} />
                <Route path="market" element={<FeatureRoute flag="decentralizedInfra"><StorageMarket /></FeatureRoute>} />
                <Route path="supernode" element={<FeatureRoute flag="decentralizedInfra"><Supernode /></FeatureRoute>} />
                <Route path="explorer" element={<FeatureRoute flag="advancedEconomy"><Explorer /></FeatureRoute>} />
                <Route path="casino" element={<FeatureRoute flag="advancedEconomy"><Casino /></FeatureRoute>} />
                <Route path="swap" element={<FeatureRoute flag="advancedEconomy"><Swap /></FeatureRoute>} />
                <Route path="staking" element={<FeatureRoute flag="advancedEconomy"><Staking /></FeatureRoute>} />
                <Route path="dex" element={<FeatureRoute flag="advancedEconomy"><DEX /></FeatureRoute>} />
                <Route path="vault" element={<FeatureRoute flag="advancedEconomy"><Vault /></FeatureRoute>} />
                <Route path="multisig" element={<FeatureRoute flag="advancedEconomy"><MultiSig /></FeatureRoute>} />
              </Route>
            </Routes>
          </Suspense>
        </Router>
      </NetworkProvider>
    </FeatureProvider>
  );
}

export default App;
