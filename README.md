# Relay · HTTP authentication with SPAKE2+

> **License:** This project’s original materials are licensed under [Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International (CC BY-NC-SA 4.0)](https://creativecommons.org/licenses/by-nc-sa/4.0/). See [`LICENSE`](LICENSE) for the license text. Third-party dependencies remain under their respective licenses.

Relay is a local cybersecurity lab for observing registration, mutual authentication and cookie-based access to a protected HTTP resource. A Svelte interface runs Go in a WebAssembly worker. The Go/Gin server receives a registration record or authentication messages, **not the plaintext password**.

Use disposable credentials. This is a teaching project, not a production authentication service. The [spake2p package guide](spake2p/README.md) documents the supplied variant, algorithms, Go API, binary encodings and tests.

## Quick start

Install Go 1.25+, Node.js 22.12+ with npm, and Make. Use a browser with WebAssembly and Web Worker support. From the repository root:

```sh
make run
```

Open **http://127.0.0.1:8080**. Use that exact address: Gin checks the host and POST origin, so `localhost` is not interchangeable. The first build needs network access to download dependencies.

## Public deployment

The public deployment serves the website from `https://cyberproject.0003600.xyz` and the API from `https://cyberprojectbackend.0003600.xyz`. Both hostnames route through the `cyberprojectbackend` Cloudflare Tunnel to the local Gin process on `127.0.0.1:8080`. The page probes `/healthz` every 30 seconds and shows backend availability; health probes are separate from the HTTP inspector, and Gin has no per-request access logger. Session cookies are Secure and HttpOnly. The tunnel and server must both be running for the public site to work.

`make build` compiles the browser worker, copies the matching Go runtime, installs locked npm dependencies and builds the Svelte site. `make run` also starts Gin, which serves the UI and API together. Stop with Ctrl+C. Restarting clears accounts, pending exchanges and sessions.

## Demonstration walkthrough

1. **Create account.** Choose a username of 3–32 ASCII letters, digits, underscores or hyphens. The form accepts passwords of 8–128 characters. Inspect the registration request and confirm there is no password field.
2. **Try a wrong password.** The verification trace stops at server confirmation for an existing account. The browser does not submit the final proof.
3. **Sign in correctly.** Follow the timing diagram, expand the algorithm log and replay the exchange. The signed-in view displays the identity and expiration returned by the protected endpoint.
4. **Refresh, then sign out.** Refreshing restores a valid session. Signing out revokes it. Reload again to observe an unauthenticated session check.

## Timing diagram

Read down the browser and Gin lifelines. A short loop is local computation; paired arrows represent one HTTP round trip. Expand **Algorithm log** to see the supplied variant’s formulas, phase status and timings. A failed step stops the trace. The registration result stays visible until you begin verification or change modes.

- `timed` measures each operation with `performance.now()` and records only status and elapsed milliseconds. The total sums the phases, including worker startup and HTTP processing, not separate server CPU or one-way network times.
- `ms` formats elapsed time for display.
- `replay` highlights recorded steps at 1.4 seconds each without repeating authentication or sending requests. `stop` clears playback on cancellation, completion or component destruction. Reduced-motion preferences disable moving beams.

## Theme and HTTP inspection

`toggleTheme` switches the system-derived default and saves only the theme preference in local storage. Expand **HTTP inspector** below the diagram to see the method, endpoint, status, and formatted request and response bodies for the current attempt. The initial session check can return 401 before sign-in; this is expected.

`call` captures API JSON in page memory. `size` counts original UTF-8 body bytes; `display` formats JSON and masks the registration record, exchange ID and confirmation values by default. **Reveal sensitive fields** is for private demonstrations with disposable credentials only. Closing the inspector masks them again. **Clear trace**, switching modes, signing out, starting another attempt or reloading discards the prior capture. This is not a network sniffer: headers, cookies, passwords and worker messages are not captured.

## HTTP API

POST requests use `application/json` from the demo origin. Binary fields use padded standard Base64. This is an application-level exchange, not HTTP Basic authentication. The session cookie is independent of the protocol key.

| Method and route | Request fields | Success |
| --- | --- | --- |
| `POST /api/register` | `name`, `salt`, `record` | 204, account created |
| `POST /api/parameters` | `name` | 200, `salt`, `a` |
| `POST /api/start` | `name`, `u` | 200, `id`, `v`, `k1` |
| `POST /api/finish` | `id`, `k2` | 204, sets session cookie |
| `GET /api/session` | Browser cookie | 200, `name`, `expires` |
| `POST /api/logout` | `{}` and browser cookie | 204, expires cookie |

Common responses: `400` invalid input, `401` failed authentication or missing session, `403` disallowed host, origin or content type, `409` duplicate name, `429` rate limit and `503` account capacity reached.

## Application function guide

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

The [Gin server](main.go) serves the [Svelte app](web/App.svelte), [timing diagram](web/Timing.svelte) and [HTTP inspector](web/Inspector.svelte). The [worker loader](web/public/worker.js) hosts the [Go browser bridge](client/main.go). See the [Makefile](Makefile) for build commands.

## Security boundaries

- Exchanges expire after 60 seconds. Sessions last 15 minutes and use an opaque `HttpOnly`, `SameSite=Strict` cookie. Expired entries are pruned on API requests.
- Accounts are in memory, capped at 1,000. Requests share a process-wide rate limit. Account existence is observable. There is no password recovery.
- Loopback HTTP does not provide transport encryption. Registration records and session cookies are sensitive. Deployment would require authenticated HTTPS, `Secure` cookies, trusted origin configuration, protected persistent storage, per-account abuse controls and independent security review.
