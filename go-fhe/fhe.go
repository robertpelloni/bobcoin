// Package gofhe provides a NATIVE Go fully-homomorphic-encryption (FHE)
// blind-scoring engine built on lattigo v6 (BGV scheme).
//
// WHY THIS EXISTS
// ---------------
// The production blind-score path is *intentionally bridged*: the browser
// encrypts scores with node-seal (Microsoft SEAL) WASM and the Go game server
// forwards the ciphertext to a node-seal oracle for evaluation, because SEAL's
// BFV/CKKS serialization is wire-incompatible with Go's lattigo (see
// TODO.md "FHE Architecture"). This module is the first real step toward a true
// Go-native port: it implements the SAME homomorphic score transform in pure Go
// (encrypt -> add bonus -> multiply factor -> decrypt) with lattigo, proving the
// crypto works end-to-end in Go with no JavaScript in the loop.
//
// It is deliberately ISOLATED in its own module so it can never regress the
// working node-seal bridge. The remaining work to fully retire the bridge is a
// single agreed serialization (idea #11 in IDEAS.md) so the browser and this
// engine speak the same ciphertext format.
//
// SEMANTICS MIRRORED FROM THE NODE-SEAL ORACLE
// --------------------------------------------
// evaluateFHEOracle computes:  result = (score + bonus) * factor   (on ciphertext)
// We replicate that exactly:   bonus = 10, factor = 2  =>  (score + 10) * 2.
// BGV performs exact integer arithmetic, so no rescale step is needed (unlike
// the CKKS variant the oracle uses for approximate arithmetic).
package gofhe

import (
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/bgv"
)

// BlindScorer holds the lattigo BGV parameters and a key pair for one scoring
// session. A real deployment would hand the public key to the client (to
// encrypt) and keep the secret key on the decrypting authority; the evaluating
// party (the "oracle") only ever sees ciphertexts plus the public evaluation
// key material. We keep it simple here: one struct owns the whole round-trip.
type BlindScorer struct {
	params    bgv.Parameters
	sk        *rlwe.SecretKey
	pk        *rlwe.PublicKey
	encoder   *bgv.Encoder
	encryptor *rlwe.Encryptor
	decryptor *rlwe.Decryptor
	evaluator *bgv.Evaluator
}

// NewBlindScorer builds a BGV blind scorer with production-shaped parameters.
//
// Parameter notes (the "why" behind these numbers):
//   - LogN=14 -> 2^14 = 16384 plaintext slots (plenty for score vectors).
//   - LogQ/LogP are the ciphertext modulus chain; 56-bit limbs keep the noise
//     budget comfortable for a handful of add/mul ops without bootstrapping.
//   - PlaintextModulus=0x3ee0001 is a 26-bit prime NTT-friendly modulus, giving
//     exact integer arithmetic with a large enough range for scores.
//
// These mirror the shape of the ride-hailing example shipped with lattigo v6
// and are far larger than this PoC needs — headroom is intentional.
func NewBlindScorer() (*BlindScorer, error) {
	params, err := defaultParameters()
	if err != nil {
		return nil, err
	}

	kgen := bgv.NewKeyGenerator(params)
	sk, pk := kgen.GenKeyPairNew()

	return &BlindScorer{
		params:    params,
		sk:        sk,
		pk:        pk,
		encoder:   bgv.NewEncoder(params),
		encryptor: bgv.NewEncryptor(params, pk),
		decryptor: bgv.NewDecryptor(params, sk),
		// A nil EvaluationKeySet is fine for AddNew/MulNew without
		// relinearization; decrypting a degree-2 ciphertext is valid. A full
		// port would pass a relinearization key here to keep ciphertexts small.
		evaluator: bgv.NewEvaluator(params, nil),
	}, nil
}

// EncryptScore encrypts a single score into a BGV ciphertext at slot 0.
//
// The plaintext vector is [score, 0, 0, ...]: lattigo zero-pads the slice to the
// full slot count. Because every downstream constant we multiply/add is also
// non-zero only at slot 0, the zero padding stays zero and slot 0 carries the
// transformed score — no slot-math surprises.
func (b *BlindScorer) EncryptScore(score uint64) (*rlwe.Ciphertext, error) {
	pt := bgv.NewPlaintext(b.params, b.params.MaxLevel())
	if err := b.encoder.Encode([]uint64{score}, pt); err != nil {
		return nil, fmt.Errorf("encode score: %w", err)
	}
	ct, err := b.encryptor.EncryptNew(pt)
	if err != nil {
		return nil, fmt.Errorf("encrypt score: %w", err)
	}
	return ct, nil
}

// EvaluateBlindScore applies the homomorphic transform (score + bonus) * factor
// directly on a ciphertext, mirroring the node-seal oracle. The evaluator never
// learns the score.
//
// We encode the scalar constants as single-slot plaintexts ([bonus,0,...] and
// [factor,0,...]) and use AddNew/MulNew. This is the honest, portable way to do
// scalar arithmetic across lattigo versions; a production port could use the
// dedicated MulScalar/AddScalar helpers for a smaller constant footprint.
func (b *BlindScorer) EvaluateBlindScore(ct *rlwe.Ciphertext, bonus, factor uint64) (*rlwe.Ciphertext, error) {
	return evaluateCore(b.params, b.encoder, b.evaluator, ct, bonus, factor)
}

// DecryptScore decrypts a ciphertext and returns the value at slot 0. The
// caller (the decrypting authority) holds the secret key; the evaluating oracle
// never calls this.
func (b *BlindScorer) DecryptScore(ct *rlwe.Ciphertext) (uint64, error) {
	pt := b.decryptor.DecryptNew(ct)
	out := make([]uint64, 1)
	if err := b.encoder.Decode(pt, out); err != nil {
		return 0, fmt.Errorf("decode score: %w", err)
	}
	return out[0], nil
}

// ---- Wire serialization (the enabler for a Go-native FHE *service*) ----
//
// These make ciphertexts and keys portable across the process boundary: a client
// encrypts a score, sends the bytes over HTTP/WebSocket, an evaluating service
// deserializes and computes on it WITHOUT learning the value, and a decrypting
// authority recovers the result. This is the missing piece that turns the
// in-process PoC into a real network service. (The remaining idea-#11 gap is a
// *browser*-compatible format so the JS client can produce these same bytes.)

// MarshalCiphertext serializes a ciphertext to a compact binary form for the wire.
func MarshalCiphertext(ct *rlwe.Ciphertext) ([]byte, error) {
	return ct.MarshalBinary()
}

// UnmarshalCiphertext reconstructs a ciphertext from wire bytes. The producing
// and consuming sides must share the same BGV parameters (our fixed parameter
// literal in NewBlindScorer guarantees this deterministically).
func UnmarshalCiphertext(data []byte) (*rlwe.Ciphertext, error) {
	ct := &rlwe.Ciphertext{}
	if err := ct.UnmarshalBinary(data); err != nil {
		return nil, fmt.Errorf("unmarshal ciphertext: %w", err)
	}
	return ct, nil
}

// MarshalSecretKey exports the secret key (for a separate decrypting authority).
// NOTE: private key material — in production this must only ever reach the trusted
// decryptor, never the evaluating oracle or an open channel.
func (b *BlindScorer) MarshalSecretKey() ([]byte, error) {
	return b.sk.MarshalBinary()
}

// MarshalPublicKey exports the public key (safe to hand to any encrypting client).
func (b *BlindScorer) MarshalPublicKey() ([]byte, error) {
	return b.pk.MarshalBinary()
}

// defaultParameters is the SINGLE source of truth for the BGV parameter set.
// Every party (client, oracle, authority) MUST use these exact parameters or
// ciphertexts will not be interchangeable — kept in one place so they cannot drift.
func defaultParameters() (bgv.Parameters, error) {
	params, err := bgv.NewParametersFromLiteral(bgv.ParametersLiteral{
		LogN:             14,
		LogQ:             []int{56, 55, 55, 54, 54, 54},
		LogP:             []int{55, 55},
		PlaintextModulus: 0x3ee0001,
	})
	if err != nil {
		return bgv.Parameters{}, fmt.Errorf("bgv parameters: %w", err)
	}
	return params, nil
}

// evaluateCore is the shared homomorphic transform ((score + bonus) * factor).
// Used by BOTH BlindScorer (client/authority) and Oracle (blind service) so the
// two can never drift apart. Scalar constants are single-slot plaintexts
// ([bonus,0,...], [factor,0,...]); zero padding stays zero under add/mul.
func evaluateCore(params bgv.Parameters, encoder *bgv.Encoder, evaluator *bgv.Evaluator, ct *rlwe.Ciphertext, bonus, factor uint64) (*rlwe.Ciphertext, error) {
	bonusPt := bgv.NewPlaintext(params, params.MaxLevel())
	if err := encoder.Encode([]uint64{bonus}, bonusPt); err != nil {
		return nil, fmt.Errorf("encode bonus: %w", err)
	}
	added, err := evaluator.AddNew(ct, bonusPt) // (score + bonus)
	if err != nil {
		return nil, fmt.Errorf("homomorphic add: %w", err)
	}
	factorPt := bgv.NewPlaintext(params, params.MaxLevel())
	if err := encoder.Encode([]uint64{factor}, factorPt); err != nil {
		return nil, fmt.Errorf("encode factor: %w", err)
	}
	multiplied, err := evaluator.MulNew(added, factorPt) // ((score + bonus) * factor)
	if err != nil {
		return nil, fmt.Errorf("homomorphic multiply: %w", err)
	}
	return multiplied, nil
}

// Oracle is the BLIND-EVALUATION party in the FHE trust topology. It holds only
// public parameters and an evaluator — NO secret key — so it can compute on
// ciphertexts without ever being able to learn the plaintext. This is exactly
// what a real game/scoring service runs: clients encrypt, the oracle evaluates,
// and only the client-side authority decrypts. This is the piece that lets us
// retire the node-seal bridge for Go-native clients today.
type Oracle struct {
	params    bgv.Parameters
	encoder   *bgv.Encoder
	evaluator *bgv.Evaluator
}

// NewOracle builds a blind evaluator on the shared deterministic parameters. It
// deliberately does NOT generate or hold a secret key.
func NewOracle() (*Oracle, error) {
	params, err := defaultParameters()
	if err != nil {
		return nil, err
	}
	return &Oracle{
		params:    params,
		encoder:   bgv.NewEncoder(params),
		evaluator: bgv.NewEvaluator(params, nil),
	}, nil
}

// Evaluate applies the blind transform to a ciphertext without learning the score.
func (o *Oracle) Evaluate(ct *rlwe.Ciphertext, bonus, factor uint64) (*rlwe.Ciphertext, error) {
	return evaluateCore(o.params, o.encoder, o.evaluator, ct, bonus, factor)
}
