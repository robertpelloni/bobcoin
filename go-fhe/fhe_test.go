package gofhe

import "testing"

// TestNativeBlindScoreRoundTrip proves the ENTIRE native-Go FHE loop works with
// no JavaScript in it: encrypt a score in Go, evaluate the blind transform
// (score + bonus) * factor homomorphically in Go, decrypt in Go — and land on the
// exact integer the node-seal oracle would have produced. This is the proof that
// lattigo can replace the bridge once a shared serialization is agreed (idea #11).
func TestNativeBlindScoreRoundTrip(t *testing.T) {
	scorer, err := NewBlindScorer()
	if err != nil {
		t.Fatalf("NewBlindScorer: %v", err)
	}

	const (
		score  = 5000
		bonus  = 10                       // node-seal oracle constant
		factor = 2                        // node-seal oracle constant
		want   = (score + bonus) * factor // 10020
	)

	ct, err := scorer.EncryptScore(score)
	if err != nil {
		t.Fatalf("EncryptScore: %v", err)
	}

	evaluated, err := scorer.EvaluateBlindScore(ct, bonus, factor)
	if err != nil {
		t.Fatalf("EvaluateBlindScore: %v", err)
	}

	got, err := scorer.DecryptScore(evaluated)
	if err != nil {
		t.Fatalf("DecryptScore: %v", err)
	}

	if got != want {
		t.Errorf("native FHE blind-score mismatch: got %d want %d", got, want)
	}
	t.Logf("native Go FHE blind-score: (%d + %d) * %d = %d (expected %d)", score, bonus, factor, got, want)
}

// TestNativeBlindScoreMultipleValues exercises the exact-integer property of the
// BGV scheme across several scores in one ciphertext (slots are handled by the
// single-slot vector convention; each run is independent). Guards against an
// off-by-one in the slot-0 encoding.
func TestNativeBlindScoreMultipleValues(t *testing.T) {
	scorer, err := NewBlindScorer()
	if err != nil {
		t.Fatalf("NewBlindScorer: %v", err)
	}

	cases := []struct{ score, want uint64 }{
		{0, 20},          // (0 + 10) * 2
		{1, 22},          // (1 + 10) * 2
		{999, 2018},      // (999 + 10) * 2
		{123456, 246932}, // (123456 + 10) * 2
	}
	for _, c := range cases {
		ct, err := scorer.EncryptScore(c.score)
		if err != nil {
			t.Fatalf("EncryptScore(%d): %v", c.score, err)
		}
		evaluated, err := scorer.EvaluateBlindScore(ct, 10, 2)
		if err != nil {
			t.Fatalf("EvaluateBlindScore(%d): %v", c.score, err)
		}
		got, err := scorer.DecryptScore(evaluated)
		if err != nil {
			t.Fatalf("DecryptScore(%d): %v", c.score, err)
		}
		if got != c.want {
			t.Errorf("score %d: got %d want %d", c.score, got, c.want)
		}
	}
}

// TestSerializationRoundTrip proves a ciphertext survives the wire: encrypt ->
// MarshalBinary -> UnmarshalBinary -> evaluate -> decrypt == the plaintext result.
// This is what turns the in-process PoC into a network SERVICE (client encrypts,
// service evaluates on the deserialized bytes without learning the score).
func TestSerializationRoundTrip(t *testing.T) {
	scorer, err := NewBlindScorer()
	if err != nil {
		t.Fatalf("NewBlindScorer: %v", err)
	}

	const score = 777

	ct, err := scorer.EncryptScore(score)
	if err != nil {
		t.Fatalf("EncryptScore: %v", err)
	}

	// Cross the "wire": serialize, then reconstruct from bytes (a separate
	// service would do this on the receiving end).
	wire, err := MarshalCiphertext(ct)
	if err != nil {
		t.Fatalf("MarshalCiphertext: %v", err)
	}
	received, err := UnmarshalCiphertext(wire)
	if err != nil {
		t.Fatalf("UnmarshalCiphertext: %v", err)
	}

	evaluated, err := scorer.EvaluateBlindScore(received, 10, 2)
	if err != nil {
		t.Fatalf("EvaluateBlindScore: %v", err)
	}
	got, err := scorer.DecryptScore(evaluated)
	if err != nil {
		t.Fatalf("DecryptScore: %v", err)
	}

	want := uint64((score + 10) * 2)
	if got != want {
		t.Errorf("serialized round-trip mismatch: got %d want %d", got, want)
	}
	t.Logf("wire round-trip: (%d + 10) * 2 = %d across %d serialized bytes", score, got, len(wire))

	// Key material must serialize too (for the split client/oracle/authority topology).
	if _, err := scorer.MarshalSecretKey(); err != nil {
		t.Errorf("MarshalSecretKey: %v", err)
	}
	if _, err := scorer.MarshalPublicKey(); err != nil {
		t.Errorf("MarshalPublicKey: %v", err)
	}
}

// TestOracleTrustTopology exercises the REAL FHE trust split: a CLIENT encrypts,
// a separate blind ORACLE (no secret key) evaluates over the wire, and the client
// decrypts. The oracle structurally cannot learn the score — it never holds sk.
// This is the node-seal-bridge replacement for Go-native clients.
func TestOracleTrustTopology(t *testing.T) {
	client, err := NewBlindScorer() // holds sk (the decrypting authority)
	if err != nil {
		t.Fatalf("NewBlindScorer: %v", err)
	}
	oracle, err := NewOracle() // NO secret key — blind evaluator
	if err != nil {
		t.Fatalf("NewOracle: %v", err)
	}

	const score = 4242

	// Client encrypts locally.
	ct, err := client.EncryptScore(score)
	if err != nil {
		t.Fatalf("EncryptScore: %v", err)
	}

	// ...ships the ciphertext to the oracle over the wire...
	wire, err := MarshalCiphertext(ct)
	if err != nil {
		t.Fatalf("MarshalCiphertext: %v", err)
	}
	received, err := UnmarshalCiphertext(wire)
	if err != nil {
		t.Fatalf("UnmarshalCiphertext: %v", err)
	}

	// Oracle evaluates blindly (it cannot decrypt — it has no sk).
	evaluated, err := oracle.Evaluate(received, 10, 2)
	if err != nil {
		t.Fatalf("Oracle.Evaluate: %v", err)
	}

	// ...returns the evaluated ciphertext to the client, who decrypts.
	resultWire, err := MarshalCiphertext(evaluated)
	if err != nil {
		t.Fatalf("MarshalCiphertext(result): %v", err)
	}
	resultCt, err := UnmarshalCiphertext(resultWire)
	if err != nil {
		t.Fatalf("UnmarshalCiphertext(result): %v", err)
	}
	got, err := client.DecryptScore(resultCt)
	if err != nil {
		t.Fatalf("DecryptScore: %v", err)
	}

	want := uint64((score + 10) * 2)
	if got != want {
		t.Errorf("oracle trust topology mismatch: got %d want %d", got, want)
	}
	t.Logf("client->oracle->client: (%d + 10) * 2 = %d (oracle never saw the score)", score, got)
}
