# spake2p · Key-confirmed SPAKE2+

This Go package implements an **unaudited, opinionated variant** of augmented password-authenticated key exchange. It uses Argon2id for password derivation and Edwards25519 group operations. It is not a claim of compatibility with RFC 9383. For the HTTP application and setup, see the [Relay project guide](../README.md).

[spake2p.go](spake2p.go) implements the exchange. [wire.go](wire.go) converts between package state and byte strings. Neither file handles HTTP, cookies or account storage.

## Registration and verification

Let `G` be the base point and `A` the public parameter shared for a server run. Both peers must agree on the prover identity, verifier identity and salt representation. Relay uses the username, `relay.local` and the padded Base64 salt **as text**. Callers supply a `sync.Pool` whose `New` returns a fresh `*edwards25519.Point`.

1. **Register.** Argon2id uses 64 MiB, three passes and four lanes. Reduce the two halves of its 128-byte output to scalars `w₀` and `w₁`. The server receives `w₀` and `L = w₁·G`, not `w₁` or the password. Protect this record as sensitive credential material.
2. **Initiate.** The client samples fresh `α` and sends `U = α·G + w₀·A`.
3. **Respond.** The server samples fresh `β`, computes `V = β·G`, `W = β·(U − w₀·A)` and `D = β·L`, then sends `V` and `K₁`.
4. **Confirm the server.** The client computes `W = α·V` and `D = w₁·V`. It checks `K₁` before returning `K₂`. On failure discard the attempt; do not use the returned nil state.
5. **Confirm the client.** The server checks `K₂` against the same attempt. Only success authenticates the client. Discard exchange state after use.

The HKDF-SHA512 input is `w₀ ∥ U ∥ V ∥ W ∥ D`. The transcript contains the salt followed by length-prefixed identities. The server derives a key with label `spake2+key`; confirmations use `spake2+key1` and `spake2+key2`. The client implementation derives the confirmations, not an application traffic key.

## Protocol functions
- `RandomSecret` samples a scalar from cryptographic randomness.
- `DerivePublicParameter` creates the shared public point for a server run.
- `DeriveSecrets` derives two browser scalars from password, identities and salt with Argon2id (64 MiB, three passes).
- `DeriveVerifier` converts the second scalar to a verifier point.
- `DeriveServerSecrets` builds the sensitive registration record from the first scalar and verifier.
- `ClientInitSpake2p` creates fresh browser state and the first public message U.
- `ServerInitSpake2p` processes U and the stored record to derive V and confirmation material.
- `ClientValidateK1` checks the server confirmation before enabling the client response.
- `ServerValidateK2` checks the browser confirmation in constant time.

## Transport adapters
- `Point` accepts canonical, nonidentity prime-subgroup points.
- `Record` exports the registration record; `ParseRecord` validates and imports it.
- `U`, `V`, `K1` and `K2` return the corresponding outbound message bytes, never the shared session key.

| Binary value | Encoding before HTTP serialization |
| --- | --- |
| A, U, V, L | 32-byte encoded point each |
| Registration record | 32-byte canonical nonzero scalar w₀ followed by 32-byte L |
| K₁, K₂ | 64 bytes each |

Validate untrusted encodings with `Point` or `ParseRecord` before passing them to the protocol functions. Check confirmation lengths before converting to fixed-size arrays.

## Tests and benchmarks

From the repository root:

```sh
go test ./spake2p
go test -run '^$' -bench . -benchmem ./spake2p
```

[spake2p_test.go](spake2p_test.go) covers the successful exchange (`TestFullHandshake`), password mismatch (`TestWrongPasswordFails`) and altered messages (`TestMalformedU`, `TestMalformedV`). `BenchmarkPasswordDerivation` and `BenchmarkFullHandShake` measure derivation and exchange costs. These checks are not a security audit.

## Design references

- [Victor Shoup, Security Analysis of SPAKE2+](https://eprint.iacr.org/2020/313)
- [RFC 9383: SPAKE2+, an Augmented Password-Authenticated Key Exchange Protocol](https://www.rfc-editor.org/rfc/rfc9383.html)
