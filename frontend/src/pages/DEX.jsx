import { useState, useEffect } from 'react';
import { submitLatticeBlock, getLatticeFrontier, LATTICE_URL } from '../api';
import { checkAndUnlock } from '../AchievementService';
import { Block } from '../Block';
import { AccountSelector } from '../components/AccountSelector';
import { SignConfirmModal } from '../components/SignConfirmModal';
import { deriveKeypair } from '../cryptoUtils';
import './DEX.css';

export function DEX() {
    const [balance, setBalance] = useState(0);
    const [balances, setBalances] = useState({});
    const [amount, setAmount] = useState(10);
    const [pools, setPools] = useState({});
    const [keypair, setKeypair] = useState(null);
    const [pendingBlock, setPendingBlock] = useState(null);
    const [onGuardianConfirm, setOnGuardianConfirm] = useState(null);
    const [loading, setLoading] = useState(false);
    const [tab, setTab] = useState('swap'); // 'swap' or 'liquidity'
    const [slippage, setSlippage] = useState(0.5); // % slippage tolerance (Uniswap parity)

    // Liquidity state
    const [amountA, setAmountA] = useState(10);
    const [amountB, setAmountB] = useState(0);
    const [sharesToRemove, setSharesToRemove] = useState(0);

    useEffect(() => {
        const storedKeys = localStorage.getItem('lattice_arcade_wallet');
        if (storedKeys) {
            const kp = JSON.parse(storedKeys);
            setKeypair(kp);
            fetchData(kp.publicKey);
        }
    }, []);

    const handleAccountChange = async (index) => {
        const stored = localStorage.getItem('lattice_arcade_wallet');
        if (!stored) return;
        const master = JSON.parse(stored);
        const newKp = await deriveKeypair(master.mnemonic, index);
        setKeypair(newKp);
        fetchData(newKp.publicKey);
        checkAndUnlock('LATTICE_TREASURER', newKp, []);
    };

    const fetchData = async (pubkey) => {
        try {
            const resFront = await getLatticeFrontier(pubkey);
            setBalance(resFront.balance || 0);
            setBalances(resFront.balances || {});

            const resPools = await fetch(`${LATTICE_URL}/pools`).then(r => r.json());
            setPools(resPools);
        } catch (e) {
            console.error("Fetch Error:", e);
        }
    };

    const calculateSwapReturn = () => {
        const pool = pools["BOB/sSOL"];
        if (!pool || !amount) return 0;
        const dy = (pool.reserveB * amount) / (pool.reserveA + amount);
        return dy;
    };

    // Price impact % for the constant-product quote (Uniswap parity). The trade consumes
    // amount/(reserveA+amount) of the pool; equivalently 1 - (executed rate / spot rate).
    // Color-coded red past 5% so users see large trades that move the pool.
    const calculatePriceImpact = () => {
        const pool = pools["BOB/sSOL"];
        if (!pool || !amount || pool.reserveA === 0) return 0;
        return (amount / (pool.reserveA + amount)) * 100;
    };

    const calculateLiquidityB = (valA) => {
        const pool = pools["BOB/sSOL"];
        if (!pool || pool.totalShares === 0) return 0;
        return (valA * pool.reserveB) / pool.reserveA;
    };

    const handleSwap = async () => {
        if (balance < amount) return alert("Insufficient BOB balance");
        setLoading(true);
        try {
            const frontier = await getLatticeFrontier(keypair.publicKey);
            const ret = calculateSwapReturn();
            
            const block = new Block({
                type: 'amm_swap',
                account: keypair.publicKey,
                previous: frontier.frontier,
                balance: balance - amount,
                staked_balance: frontier.staked_balance || 0,
                link: 'AMM_SWAP',
                payload: { 
                    pair: `BOB/sSOL`, 
                    amountIn: amount,
                    expectedOut: ret
                },
                height: frontier.frontier ? (frontier.height + 1) : 0
            });

            await block.signBlock(keypair.privateKey);
            setPendingBlock(block);
            setOnGuardianConfirm(() => async () => {
                const res = await submitLatticeBlock(block);
                if (res.success) {
                    alert(`Swap Executed! You received ~${ret.toFixed(6)} sSOL.`);
                    fetchData(keypair.publicKey);
                    checkAndUnlock('LIQUIDITY_PROVIDER', keypair, []);
                } else {
                    alert("Swap failed: " + res.error);
                }
                setPendingBlock(null);
            });
        } catch (e) { alert(e.message); }
        setLoading(false);
    };

    const handleAddLiquidity = async () => {
        if (balance < amountA) return alert("Insufficient BOB balance");
        if ((balances['sSOL'] || 0) < amountB) return alert("Insufficient sSOL balance");

        setLoading(true);
        try {
            const frontier = await getLatticeFrontier(keypair.publicKey);
            const block = new Block({
                type: 'amm_add_liquidity',
                account: keypair.publicKey,
                previous: frontier.frontier,
                balance: balance - amountA,
                staked_balance: frontier.staked_balance || 0,
                link: 'AMM_LIQUIDITY',
                payload: { pair: 'BOB/sSOL', amountA, amountB },
                height: frontier.frontier ? (frontier.height + 1) : 0
            });

            await block.signBlock(keypair.privateKey);
            setPendingBlock(block);
            setOnGuardianConfirm(() => async () => {
                const res = await submitLatticeBlock(block);
                if (res.success) {
                    alert("Liquidity Added Successfully!");
                    fetchData(keypair.publicKey);
                } else { alert("Failed: " + res.error); }
                setPendingBlock(null);
            });
        } catch (e) { alert(e.message); }
        setLoading(false);
    };

    const handleRemoveLiquidity = async () => {
        const lpToken = 'LP-BOB/sSOL';
        if ((balances[lpToken] || 0) < sharesToRemove) return alert("Insufficient LP tokens");

        setLoading(true);
        try {
            const frontier = await getLatticeFrontier(keypair.publicKey);
            const pool = pools['BOB/sSOL'];
            const reclaimedA = (sharesToRemove * pool.reserveA) / pool.totalShares;

            const block = new Block({
                type: 'amm_remove_liquidity',
                account: keypair.publicKey,
                previous: frontier.frontier,
                balance: balance + reclaimedA,
                staked_balance: frontier.staked_balance || 0,
                link: 'AMM_LIQUIDITY',
                payload: { pair: 'BOB/sSOL', shares: sharesToRemove },
                height: frontier.frontier ? (frontier.height + 1) : 0
            });

            await block.signBlock(keypair.privateKey);
            setPendingBlock(block);
            setOnGuardianConfirm(() => async () => {
                const res = await submitLatticeBlock(block);
                if (res.success) {
                    alert("Liquidity Removed Successfully!");
                    fetchData(keypair.publicKey);
                } else { alert("Failed: " + res.error); }
                setPendingBlock(null);
            });
        } catch (e) { alert(e.message); }
        setLoading(false);
    };

    return (
        <div className="dex-container">
            <h1 className="glitch" data-text="SOVEREIGN DEX">SOVEREIGN DEX</h1>

            <div className="dex-tabs">
                <button className={`tab-btn ${tab === 'swap' ? 'active' : ''}`} onClick={() => setTab('swap')} title="Swap tokens against the AMM pool">SWAP</button>
                <button className={`tab-btn ${tab === 'liquidity' ? 'active' : ''}`} onClick={() => setTab('liquidity')} title="Manage AMM liquidity positions and LP tokens">LIQUIDITY</button>
            </div>

            <div className="dex-card">
                <AccountSelector currentAccount={keypair} onAccountChange={handleAccountChange} />
                
                {tab === 'swap' ? (
                    <div className="swap-box">
                        <div className="token-input">
                            <label>FROM</label>
                            <div className="input-row">
                                <input type="number" value={amount} onChange={e => setAmount(Number(e.target.value))} className="cyber-input" />
                                <button type="button" className="cyber-button small" onClick={() => setAmount(Math.floor(balance * 100) / 100)} title="Swap the maximum BOB you hold (rounded down to 2 decimals).">MAX</button>
                                <span className="token-label">BOB</span>
                            </div>
                        </div>
                        <div className="swap-icon">⬇️</div>
                        <div className="token-input">
                            <label>TO (ESTIMATED)</label>
                            <div className="input-row">
                                <input type="text" value={calculateSwapReturn().toFixed(6)} readOnly className="cyber-input" />
                                <span className="token-label">sSOL</span>
                            </div>
                        </div>
                        <div className="price-info">
                            <div>POOL DEPTH: {pools["BOB/sSOL"]?.reserveA.toFixed(0)} BOB / {pools["BOB/sSOL"]?.reserveB.toFixed(2)} sSOL</div>
                            <div>PRICE IMPACT: <span style={{ color: calculatePriceImpact() > 5 ? '#f55' : '#0f0' }}>{calculatePriceImpact().toFixed(2)}%</span></div>
                            <div>MIN RECEIVED: {(calculateSwapReturn() * (1 - slippage / 100)).toFixed(6)} sSOL</div>
                            <div className="slippage-row">
                                <span>SLIPPAGE: </span>
                                {[0.1, 0.5, 1.0].map(s => (
                                    <button key={s} type="button" className={`cyber-button small ${slippage === s ? 'active' : ''}`} onClick={() => setSlippage(s)} title={`Set slippage tolerance to ${s}%`}>{s}%</button>
                                ))}
                            </div>
                        </div>
                        <button className="cyber-button large" onClick={handleSwap} disabled={loading || balance < amount} title="Execute the swap against the Automated Market Maker pool.">
                            {loading ? 'PROCESSING...' : 'SWAP ASSETS'}
                        </button>
                    </div>
                ) : (
                    <div className="liquidity-box">
                        <div className="liquidity-section">
                            <h3>ADD LIQUIDITY</h3>
                            <div className="token-input">
                                <label>AMOUNT BOB</label>
                                <input type="number" value={amountA} onChange={e => {
                                    setAmountA(Number(e.target.value));
                                    setAmountB(calculateLiquidityB(Number(e.target.value)));
                                }} className="cyber-input" />
                            </div>
                            <div className="token-input">
                                <label>AMOUNT sSOL (REQUIRED)</label>
                                <input type="number" value={amountB.toFixed(6)} readOnly className="cyber-input" />
                            </div>
                            <button className="cyber-button" onClick={handleAddLiquidity} disabled={loading} title="Provide tokens to the liquidity pool to earn protocol swap fees.">ADD LIQUIDITY</button>
                        </div>

                        <div className="liquidity-divider" />

                        <div className="liquidity-section">
                            <h3>REMOVE LIQUIDITY</h3>
                            <div className="token-input">
                                <label>YOUR LP TOKENS: {(balances['LP-BOB/sSOL'] || 0).toFixed(4)}</label>
                                <input type="number" value={sharesToRemove} onChange={e => setSharesToRemove(Number(e.target.value))} className="cyber-input" />
                            </div>
                            <button className="cyber-button secondary" onClick={handleRemoveLiquidity} disabled={loading} title="Burn LP tokens to reclaim underlying tokens and earned fees.">REMOVE LIQUIDITY</button>
                        </div>
                    </div>
                )}
            </div>

            <SignConfirmModal 
                block={pendingBlock} 
                onConfirm={onGuardianConfirm} 
                onCancel={() => setPendingBlock(null)} 
            />
        </div>
    );
}
