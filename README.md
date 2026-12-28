# Relay · SPAKE2+ HTTP lab

A loopback demonstration using the supplied kc-SPAKE2+ variant, not a claim of RFC interoperability or a security audit. The browser runs Go via WebAssembly in a worker. Gin never receives the password. Use throwaway credentials.

## Function guide

### Supplied spake2p package
- `RandomSecret` samples a scalar from cryptographic randomness.
- `DerivePublicParameter` creates the shared public point for a server run.
- `DeriveSecrets` derives two browser scalars from password, identities and salt with Argon2id (64 MiB, three passes).
- `DeriveVerifier` converts the second scalar to a verifier point.
- `DeriveServerSecrets` builds the sensitive registration record from the first scalar and verifier.
- `ClientInitSpake2p` creates fresh browser state and the first public message U.
- `ServerInitSpake2p` processes U and the stored record to derive V and confirmation material.
- `ClientValidateK1` checks the server confirmation before enabling the client response.
- `ServerValidateK2` checks the browser confirmation in constant time.

### Transport adapters
- `Point` accepts canonical, nonidentity prime-subgroup points.
- `Record` exports the registration record; `ParseRecord` validates and imports it.
- `U`, `V`, `K1` and `K2` return the corresponding outbound message bytes, never the shared session key.

### Browser
- Worker `main` installs `exchange`, the Go bridge for enrollment, login initiation and server confirmation. State lives only for that worker's lifetime.
- `load` starts the Go runtime. `onmessage` dispatches operations and returns results to Svelte.
- `call` sends JSON to Gin and handles errors. `compute` awaits one worker response. `authenticate` runs registration or mutual confirmation and records progress. `session` reads the protected resource. `logout` revokes the cookie. `switchMode` resets the form and trace.

### Gin
- `main` serves the built UI and API on loopback with timeouts and request limits.
- `guard` restricts mutations to JSON requests from the demo origin and bounds request size and rate.
- `register` stores a unique account's salt and record. `parameters` returns its salt and public point.
- `start` accepts U and returns V, K1 and a short-lived random exchange ID.
- `finish` consumes that ID once, checks K2 and issues a fresh opaque HttpOnly SameSite=Strict cookie.
- `session` returns the authenticated username. `logout` deletes the session and expires the cookie. `prune` removes expired exchanges and sessions.

## Run

With Go 1.25+ and Node 22.12+ and npm, run from this directory:

```sh
make run
```

Open http://127.0.0.1:8080, create an account, then sign in. Refresh to read the protected session again; sign out to revoke it. Try an incorrect password to see confirmation stop. Restarting clears all accounts and sessions.

Binary fields use standard padded Base64 in JSON. Registration sends a fresh browser salt and sensitive record, not a password. Login sends only the name, public messages, exchange ID and confirmations. The cookie is independent of the protocol key. This is not HTTP Basic or a custom Authorization scheme.

Local HTTP is for loopback only. Real deployment requires authenticated HTTPS for code delivery, registration and session protection, Secure cookies, trusted origin configuration, reviewed protocol and storage, and per-user abuse controls. Account existence is visible; limits are process-wide. No persistence or recovery.

## Timing diagram

Read down the browser and Gin lifelines. A short loop is local computation; paired arrows represent one HTTP round trip. Expand **Algorithm log** to see the supplied variant’s formulas, phase status and timings. A failed step stops the trace. The registration result stays visible until you begin verification or change modes.

- `timed` measures each operation with `performance.now()` and records only status and elapsed milliseconds. The total sums the phases, including worker startup and HTTP processing, not separate server CPU or one-way network times.
- `ms` formats elapsed time for display.
- `replay` highlights recorded steps at 1.4 seconds each without repeating authentication or sending requests. `stop` clears playback on cancellation, completion or component destruction. Reduced-motion preferences disable moving beams.

## Theme and HTTP inspection

`toggleTheme` switches the system-derived default and saves only the theme preference in local storage. Expand **HTTP inspector** below the diagram to see the method, endpoint, status, and formatted request and response bodies for the current attempt. The initial session check can return 401 before sign-in; this is expected.

`call` captures API JSON in page memory. `size` counts original UTF-8 body bytes; `display` formats JSON and masks the registration record, exchange ID and confirmation values by default. **Reveal sensitive fields** is for private demonstrations with disposable credentials only. Closing the inspector masks them again. **Clear trace**, switching modes, signing out, starting another attempt or reloading discards the prior capture. This is not a network sniffer: headers, cookies, passwords and worker messages are not captured.
