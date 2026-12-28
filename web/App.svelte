<script>
  import { preventDefault } from "svelte/legacy";

  import { onMount } from "svelte";
  let signup = $state(true),
    name = $state(""),
    password = $state(""),
    busy = $state(true),
    user = $state(null),
    message = $state(""),
    error = $state(""),
    done = $state(0),
    show = $state(false);
  let enrolling = $state(true);
  let steps = $derived(
    enrolling
      ? [
          "Derive secrets in this browser",
          "Send salt and registration record",
          "Store verifier on server",
        ]
      : [
          "Receive salt and public point",
          "Send browser message U",
          "Verify server response V and K1",
          "Confirm K2 and open session",
        ],
  );
  async function call(path, body) {
    const response = await fetch(
      "/api/" + path,
      body
        ? {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(body),
          }
        : {},
    );
    if (!response.ok)
      throw new Error(
        {
          401: "Sign-in failed. Check your username and password.",
          409: "Username taken. Choose another or sign in.",
          429: "Too many requests. Wait a moment and retry.",
        }[response.status] ||
          "Request failed. Check the local server and retry.",
      );
    if (response.status !== 204) return response.json();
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
    done = 0;
  }
  async function session() {
    user = await call("session");
  }
  onMount(async () => {
    try {
      await session();
      enrolling = false;
      message = "Existing session restored.";
    } catch (e) {
      if (!e.message.startsWith("Sign-in")) error = e.message;
    } finally {
      busy = false;
    }
  });
  async function authenticate() {
    if (busy) return;
    busy = true;
    done = 0;
    error = message = "";
    enrolling = signup;
    let worker;
    try {
      worker = new Worker("/worker.js");
      if (signup) {
        const salt = btoa(
          String.fromCharCode(...crypto.getRandomValues(new Uint8Array(16))),
        );
        const record = await compute(worker, "register", name, password, salt);
        done = 1;
        const request = call("register", { name, salt, record });
        done = 2;
        await request;
        done = 3;
        signup = false;
        message = "Account created. Enter your password again to sign in.";
      } else {
        const { salt, a } = await call("parameters", { name });
        done = 1;
        const u = await compute(worker, "login", name, password, salt, a);
        const { id, v, k1 } = await call("start", { name, u });
        done = 2;
        const k2 = await compute(worker, "confirm", v, k1);
        done = 3;
        await call("finish", { id, k2 });
        done = 4;
        await session();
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
      await call("logout", {});
      user = null;
      switchMode(false);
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
  </strong> SPAKE2+ lab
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
    <h2>{enrolling ? "Registration" : "Authentication"} trace</h2>
    <svg
      viewBox="0 0 360 126"
      aria-label="Browser and server exchange"
      role="img"
    >
      <g fill="none" stroke-width="1.4">
        {#each Array(21) as _, i}<path
            stroke={i < 10 ? "#b4a7ff" : "#74e1d3"}
            d={`M45 62 C115 ${-65 + i * 10} 245 ${189 - i * 10} 315 62`}
          />{/each}
      </g>
      {#each [45, 315] as x}<circle
          cx={x}
          cy="62"
          r="33"
          fill="#302764"
          stroke="#aaa1ef"
        />{/each}
      <path
        d="M31 51h28v22H31zM31 57h28M302 50h26v10h-26zM302 64h26v10h-26zM306 55h4M306 69h4"
        fill="none"
        stroke="white"
        stroke-width="2"
      />
      <g fill="white" text-anchor="middle" font-size="13">
        <text x="45" y="118">Browser</text><text x="315" y="118">
          Gin server
        </text>
      </g>
    </svg>
    <ol aria-live="polite">
      {#each steps as step, i}<li class={done > i ? "complete" : ""}>
          <span>{done > i ? "✓" : i + 1}</span>{step}
        </li>{/each}
    </ol>
  </aside>
</main>
<footer>Local demo · Accounts reset when the server restarts.</footer>

<style>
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
  li,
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
  button[aria-pressed="true"] {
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
  h2 {
    font-size: 24px;
    letter-spacing: -0.6px;
    margin: 0 0 30px;
  }
  aside svg {
    width: 100%;
  }
  ol {
    padding: 0;
    margin: 32px 0 0;
  }
  li {
    margin: 17px 0;
    color: #e4dffa;
    font-size: 15px;
  }
  span {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border: 1px solid #968ecd;
    border-radius: 50%;
    flex-shrink: 0;
    font-size: 13px;
  }
  .complete span {
    background: #74e1d3;
    color: #201b40;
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
