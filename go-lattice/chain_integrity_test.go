package main

// chain_integrity_test.go — exercises Chain-Integrity & Node-Divergence Detection (IDEAS #12).
// The divergence functions are pure over Checkpoint maps, so we test them directly and drive
// Checkpoint() by setting the lattice digests (the same fields the real chain maintains).

import "testing"

// TestChainIntegrity_Checkpoint: Checkpoint() snapshots the lattice digests and block count.
func TestChainIntegrity_Checkpoint(t *testing.T) {
	l := NewLattice(NewDBManager(":memory:"))
	l.mu.Lock()
	l.Blocks["h1"] = &Block{Hash: "h1"}
	l.Blocks["h2"] = &Block{Hash: "h2"}
	l.StateHash = "state-A"
	l.MerkleRoot = "root-A"
	l.mu.Unlock()

	cp := l.Checkpoint()
	if cp.Height != 2 {
		t.Fatalf("checkpoint height should be total blocks=2, got %d", cp.Height)
	}
	if cp.StateHash != "state-A" || cp.MerkleRoot != "root-A" {
		t.Fatalf("checkpoint should carry the digests, got %+v", cp)
	}
	if cp.Timestamp == 0 {
		t.Fatalf("checkpoint should carry a timestamp")
	}
}

// TestChainIntegrity_InSync: nodes sharing the same digest are in sync, no divergence.
func TestChainIntegrity_InSync(t *testing.T) {
	local := Checkpoint{Height: 3, StateHash: "state-A", MerkleRoot: "root-A"}
	peers := map[string]Checkpoint{
		"node-b": {Height: 3, StateHash: "state-A", MerkleRoot: "root-A"},
		"node-c": {Height: 3, StateHash: "state-A", MerkleRoot: "root-A"},
	}

	report := DetectDivergence(local, peers)
	if !report.InSync {
		t.Fatalf("identical digests should be in sync: %+v", report)
	}
	if len(report.Diverged) != 0 {
		t.Fatalf("no node should diverge, got %v", report.Diverged)
	}
	if report.Agreed != report.Total {
		t.Fatalf("all should agree: agreed=%d total=%d", report.Agreed, report.Total)
	}

	ok, _ := VerifyCheckpointAgainstMajority(local, peers)
	if !ok {
		t.Fatalf("light-client verification should pass for a synced chain")
	}
}

// TestChainIntegrity_DivergenceDetected: a node on a different digest is flagged; the majority wins.
func TestChainIntegrity_DivergenceDetected(t *testing.T) {
	local := Checkpoint{Height: 3, StateHash: "state-A", MerkleRoot: "root-A"}
	peers := map[string]Checkpoint{
		"node-b": {Height: 3, StateHash: "state-A", MerkleRoot: "root-A"}, // agrees
		"node-c": {Height: 3, StateHash: "state-C", MerkleRoot: "root-C"}, // diverged fork
	}

	report := DetectDivergence(local, peers)
	if !report.InSync {
		t.Fatalf("local (majority) should be in sync: %+v", report)
	}
	if len(report.Diverged) != 1 || report.Diverged[0] != "node-c" {
		t.Fatalf("node-c should be the only diverged node, got %v", report.Diverged)
	}
	if report.Agreed != 2 { // local + node-b
		t.Fatalf("majority should be 2 nodes (local + node-b), got agreed=%d", report.Agreed)
	}
	if report.Majority.StateHash != "state-A" {
		t.Fatalf("majority should be the agreeing state-A, got %+v", report.Majority)
	}
}

// TestChainIntegrity_LightClientRejectsDivergence: a light client on a forked digest fails the
// majority check (its digest + Merkle root no longer match the network).
func TestChainIntegrity_LightClientRejectsDivergence(t *testing.T) {
	// Light client is on the forked state; the network majority is state-A.
	forked := Checkpoint{Height: 3, StateHash: "state-C", MerkleRoot: "root-C"}
	peers := map[string]Checkpoint{
		"node-a": {Height: 3, StateHash: "state-A", MerkleRoot: "root-A"},
		"node-b": {Height: 3, StateHash: "state-A", MerkleRoot: "root-A"},
	}

	ok, report := VerifyCheckpointAgainstMajority(forked, peers)
	if ok {
		t.Fatalf("a forked light client should NOT verify against the majority: %+v", report)
	}
	if report.InSync {
		t.Fatalf("forked light client should be reported out of sync")
	}
}
