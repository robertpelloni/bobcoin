//go:build js && wasm

// Package main is the BROWSER half of the native-Go FHE client (idea #11,
// option (a)): a Go→WASM lattigo module that lets a web page produce and consume
// lattigo-compatible ciphertexts. This is the piece that lets the frontend retire
// the node-seal bridge entirely — combined with the go-fhe blind-oracle service.
//
// TRUST SPLIT IN THE BROWSER:
//   - bobcoinEncryptScore  — the CLIENT encrypts its score (holds the key pair).
//   - the go-fhe service   — the blind ORACLE evaluates (score+bonus)*factor.
//   - bobcoinDecryptScore  — the same client decrypts the result.
//
// The oracle never holds the secret key; the browser client does.
//
// KEYS: one BlindScorer (key pair) is created ONCE at module init and kept for the
// page's lifetime, so a ciphertext produced now can be decrypted later. A fresh
// key pair per call would make results undecryptable.
package main

import (
	"encoding/base64"
	"syscall/js"

	gofhe "bobcoin-go-fhe"
)

// scorer holds a persistent key pair for the page session. Built once at init.
var scorer = func() *gofhe.BlindScorer {
	s, err := gofhe.NewBlindScorer()
	if err != nil {
		panic(err) // a parameter failure is not recoverable in the browser either
	}
	return s
}()

// encryptScore(score: number) -> { ciphertext: base64, bytes } | { error }
func encryptScore(this js.Value, args []js.Value) any {
	score := uint64(args[0].Int())
	ct, err := scorer.EncryptScore(score)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	wire, err := gofhe.MarshalCiphertext(ct)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"ciphertext": base64.StdEncoding.EncodeToString(wire), "bytes": len(wire)}
}

// decryptScore(ciphertextBase64: string) -> { score } | { error }
func decryptScore(this js.Value, args []js.Value) any {
	raw, err := base64.StdEncoding.DecodeString(args[0].String())
	if err != nil {
		return map[string]any{"error": "base64: " + err.Error()}
	}
	ct, err := gofhe.UnmarshalCiphertext(raw)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	score, err := scorer.DecryptScore(ct)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"score": score}
}

// publicKey() -> { publicKey: base64 } | { error }  (safe to publish to clients)
func publicKey(this js.Value, args []js.Value) any {
	pk, err := scorer.MarshalPublicKey()
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"publicKey": base64.StdEncoding.EncodeToString(pk)}
}

func main() {
	js.Global().Set("bobcoinEncryptScore", js.FuncOf(encryptScore))
	js.Global().Set("bobcoinDecryptScore", js.FuncOf(decryptScore))
	js.Global().Set("bobcoinPublicKey", js.FuncOf(publicKey))
	<-make(chan struct{}) // keep the module alive for JS calls
}
