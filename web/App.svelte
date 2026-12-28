<script>
  import { preventDefault } from "svelte/legacy";

  import { onMount } from "svelte";
  import Inspector from "./Inspector.svelte";
  const backendBase =
    location.hostname === "cyberproject.0003600.xyz"
      ? "https://cyberprojectbackend.0003600.xyz"
      : location.origin;
  let packets = $state([]);
  let backendAlive = $state(false);
  let dark = $state(matchMedia("(prefers-color-scheme: dark)").matches);
  try {
    const saved = localStorage.getItem("relay-theme");
    if (saved) dark = saved === "dark";
  } catch {
    /* Storage may be disabled. */
  }
  $effect(() => {
    document.documentElement.classList.toggle("dark", dark);
  });
  function toggleTheme() {
    dark = !dark;
    try {
      localStorage.setItem("relay-theme", dark ? "dark" : "light");
    } catch {
      /* Session only. */
    }
  }
  let signup = $state(true),
    name = $state(""),
    password = $state(""),
    busy = $state(true),
    user = $state(null),
    message = $state(""),
    error = $state(""),
    events = $state([]),
    show = $state(false);
  let open = $state(false);
  let enrolling = $state(true);
  import Timing from "./Timing.svelte";
  async function timed(operation) {
    const start = performance.now();
    const index = events.length;
    events.push({ state: "running" });
    try {
      const result = await operation();
      events[index] = { state: "complete", ms: performance.now() - start };
      return result;
    } catch (e) {
      events[index] = { state: "failed", ms: performance.now() - start };
      throw e;
    }
  }
  async function call(path, body) {
    const url = backendBase + "/api/" + path;
    const method = body ? "POST" : "GET";
    const wire = JSON.stringify(body);
    packets.push({
      url,
      method,
      request: wire,
      status: "Pending",
      response: null,
    });
    const packet = packets.at(-1);
    let response;
    try {
      response = await fetch(url, {
        method,
        credentials: "include",
        headers: body ? { "Content-Type": "application/json" } : {},
        body: wire,
      });
      packet.status = response.status;
      packet.response = await response.text();
    } catch (e) {
      packet.status = "Network error";
      throw e;
    }
    if (!response.ok)
      throw new Error(
        {
          401: "Sign-in failed. Check your username and password.",
          409: "Username taken. Choose another or sign in.",
          429: "Too many requests. Wait a moment and retry.",
        }[response.status] ||
          "Request failed. Check the local server and retry.",
      );
    if (response.status !== 204) return JSON.parse(packet.response);
  }
  function compute(worker, ...args) {
    return new Promise((resolve, reject) => {
      worker.onerror = () =>
        reject(new Error("Browser client unavailable. Reload to retry."));
      worker.onmessage = ({ data }) =>
        data.value
          ? resolve(data.value)
          : reject(
              new Error(
                data.error
                  ? "Unable to load WebAssembly. Rebuild the demo."
                  : "Server confirmation failed. Check your password.",
              ),
            );
      worker.postMessage(args);
    });
  }
  function switchMode(value) {
    signup = enrolling = value;
    password = message = error = "";
    show = false;
    events = [];
    packets = [];
  }
  async function session() {
    user = await call("session");
  }
  async function checkBackend() {
    try {
      const response = await fetch(backendBase + "/healthz", {
        cache: "no-store",
      });
      backendAlive = response.status === 204;
    } catch {
      backendAlive = false;
    }
  }
  onMount(() => {
    checkBackend();
    const healthTimer = setInterval(checkBackend, 30000);
    void (async () => {
      try {
        await session();
        enrolling = false;
        message = "Existing session restored.";
      } catch (e) {
        if (!e.message.startsWith("Sign-in")) error = e.message;
      } finally {
        busy = false;
      }
    })();
    return () => clearInterval(healthTimer);
  });
  async function authenticate() {
    if (busy) return;
    busy = true;
    events = [];
    packets = [];
    error = message = "";
    enrolling = signup;
    let worker;
    try {
      worker = new Worker("/worker.js");
      if (signup) {
        const { salt, record } = await timed(async () => {
          const salt = btoa(
            String.fromCharCode(...crypto.getRandomValues(new Uint8Array(16))),
          );
          const record = await compute(
            worker,
            "register",
            name,
            password,
            salt,
          );
          return { salt, record };
        });
        await timed(() => call("register", { name, salt, record }));
        signup = false;
        message = "Account created. Enter your password again to sign in.";
      } else {
        const { salt, a } = await timed(() => call("parameters", { name }));
        const u = await timed(() =>
          compute(worker, "login", name, password, salt, a),
        );
        const { id, v, k1 } = await timed(() => call("start", { name, u }));
        const k2 = await timed(() => compute(worker, "confirm", v, k1));
        await timed(() => call("finish", { id, k2 }));
        await timed(session);
      }
    } catch (e) {
      error = e.message;
    } finally {
      worker?.terminate();
      busy = false;
      password = "";
      show = false;
    }
  }
  async function logout() {
    busy = true;
    try {
      packets = [];
      await call("logout", {});
      user = null;
      const signedOut = packets;
      switchMode(false);
      packets = signedOut;
      message = "Signed out.";
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }
</script>

<header>
  <strong>
    <svg width="36" height="32" viewBox="0 0 36 32" aria-hidden="true">
      <path d="M2 22L14 6h10L12 22zM14 26L26 10h9L23 26z" fill="#5942da" />
    </svg>Relay
  </strong>
  SPAKE2+ lab
  <button
    class="theme"
    onclick={toggleTheme}
    aria-label="Dark mode"
    aria-pressed={dark}
  >
    {dark ? "☀ Light" : "☾ Dark"}
  </button>
</header>
<main>
  <section>
    {#if user}
      <h1>Signed in</h1>
      <p>
        The protected endpoint returned <b>{user.name}</b>. Your session expires
        at {new Date(user.expires).toLocaleTimeString()}.
      </p>
      <button class="primary" disabled={busy} onclick={logout}>Sign out</button>
    {:else}
      <nav>
        {#each [true, false] as mode}<button
            disabled={busy}
            aria-pressed={signup === mode}
            onclick={() => switchMode(mode)}
          >
            {mode ? "Create account" : "Sign in"}
          </button>{/each}
      </nav>
      <h1>{signup ? "Create account" : "Sign in"}</h1>
      <p>
        {signup
          ? "Use a test password. It stays in this browser."
          : "Prove you know your password without sending it."}
      </p>
      <form onsubmit={preventDefault(authenticate)}>
        <label>
          Username<input
            required
            disabled={busy}
            bind:value={name}
            autocomplete="username"
            pattern="[a-zA-Z0-9_\-]{'{3,32}'}"
            title="3–32 letters, numbers, underscores or hyphens"
            placeholder="e.g. alex_01"
          />
        </label>
        <label for="pw">Password</label>
        <div class="pw">
          <input
            id="pw"
            disabled={busy}
            required
            minlength="8"
            maxlength="128"
            autocomplete={signup ? "new-password" : "current-password"}
            type={show ? "text" : "password"}
            value={password}
            oninput={(e) => (password = e.target.value)}
            placeholder="At least 8 characters"
          /><button type="button" onclick={() => (show = !show)}>
            {show ? "Hide" : "Show"}
          </button>
        </div>
        <button class="primary" disabled={busy}>
          {busy ? "Working…" : signup ? "Create account" : "Sign in"}
        </button>
      </form>
    {/if}
    <p role="status" class={error ? "failure" : ""}>{error || message}</p>
  </section>
  <aside>
    {#key events}
      <Timing bind:open {events} {enrolling} />
    {/key}
  </aside>
</main>
<Inspector {packets} {busy} clear={() => (packets = [])} />
<footer>
  <span class={{ "health-dot": true, alive: backendAlive }}></span>
  Backend {backendAlive ? "online" : "unavailable"} · Accounts reset when the server restarts.
</footer>

<style>
  .theme {
    margin-left: auto;
    padding: 7px 12px;
    border-radius: 20px;
    border: 1px solid #928ab6;
    white-space: nowrap;
    color: inherit;
    box-shadow: none !important;
  }
  header {
    flex-wrap: wrap;
  }
  :global(html.dark) {
    color-scheme: dark;
  }
  :global(html.dark body) {
    background: #12121f;
    color: #f4f1ff;
  }
  :global(.dark) main {
    background: #202034;
  }
  :global(.dark) aside {
    background: #292356;
  }
  :global(.dark) strong {
    color: #f4f1ff;
  }
  :global(.dark) :is(header, footer, p, button:not(.primary)) {
    color: #cbc7e0;
  }
  :global(.dark) nav {
    border-color: #504d69;
  }
  :global(.dark) input {
    background: #151525;
    color: #fff;
    border-color: #66617e;
  }
  :global(.dark) input::placeholder {
    color: #aaa7c0;
  }
  :global(.dark) nav button[aria-pressed="true"],
  :global(.dark) .pw button {
    color: #b8aaff;
  }
  :global(.dark) p[role] {
    color: #85efdb;
  }
  :global(.dark) p.failure {
    color: #ffb6b9;
  }
  :global(.dark) header path {
    fill: #b8aaff;
  }

  :global(body) {
    margin: 0;
    background: #f5f5fb;
    color: #201b40;
    font:
      16px/1.5 system-ui,
      sans-serif;
  }
  header,
  main,
  footer {
    width: min(1024px, 92%);
    margin: auto;
  }
  header,
  strong,
  nav {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  header {
    padding: 5vh 0;
    color: #645f79;
  }
  strong {
    font-size: 26px;
    letter-spacing: -1px;
    color: #201b40;
    gap: 5px;
  }
  main {
    display: grid;
    grid-template-columns: 1fr 1fr;
    background: white;
    border-radius: 24px;
    overflow: hidden;
    box-shadow: 0 20px 70px #32267712;
  }
  section,
  aside {
    padding: clamp(26px, 5vw, 64px);
  }
  aside {
    min-width: 0;
    padding: clamp(20px, 3vw, 38px);
    background: #302764;
    color: white;
  }
  nav {
    gap: 24px;
    border-bottom: 1px solid #dddce9;
  }
  button,
  input {
    font: inherit;
  }
  button {
    background: none;
    color: #625d78;
    border: 0;
    padding: 10px 0;
    cursor: pointer;
    font-weight: 600;
    font-size: 15px;
  }
  button:disabled {
    cursor: wait;
  }
  nav button[aria-pressed="true"] {
    color: #5942da;
    box-shadow: 0 2px #5942da;
  }
  h1 {
    font-size: clamp(30px, 4vw, 40px);
    letter-spacing: -1.6px;
    margin: 28px 0 4px;
  }
  p,
  footer {
    color: #656078;
    margin: 0 0 25px;
  }
  .health-dot {
    display: inline-block;
    width: 9px;
    height: 9px;
    margin-right: 8px;
    border-radius: 50%;
    background: #bf3444;
    vertical-align: 1px;
  }
  .health-dot.alive {
    background: #16836f;
  }
  label {
    font-size: 14px;
    font-weight: 600;
  }
  input {
    display: block;
    box-sizing: border-box;
    width: 100%;
    border: 1px solid #ccc9dc;
    border-radius: 9px;
    padding: 13px;
    margin: 6px 0 18px;
    font-size: 16px;
    font-weight: 400;
  }
  .pw {
    position: relative;
  }
  .pw input {
    padding-right: 68px;
  }
  .pw button {
    position: absolute;
    right: 14px;
    top: 3px;
    color: #5942da;
  }
  .primary {
    background: #5942da;
    color: white;
    width: 100%;
    border-radius: 9px;
    padding: 15px;
    margin-top: 8px;
  }
  .primary:hover {
    background: #4630bd;
  }
  p[role] {
    font-size: 14px;
    margin: 14px 0 0;
    color: #147065;
  }
  p.failure {
    color: #a12938;
  }
  footer {
    margin: 22px auto;
    font-size: 14px;
  }
  @media (max-width: 760px) {
    main {
      grid-template-columns: 1fr;
    }
    header {
      padding: 20px 0;
    }
    nav {
      gap: 18px;
    }
  }
</style>
