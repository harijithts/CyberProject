<script>
  import { onDestroy } from "svelte";
  let { events, enrolling, open = $bindable(false) } = $props();
  const derive =
    "Argon2id binds the password to both identities and the salt (64 MiB, 3 passes, 4 lanes). Reduce the two 64-byte halves to Edwards25519 scalars w₀ and w₁.";
  const registration = [
    [
      "Derive record",
      "Browser only",
      `Generate a 16-byte salt. ${derive} Compute L = w₁·G, where G is the base point. Keep w₁ local.`,
    ],
    [
      "Salt + record",
      "Registration result",
      "POST /api/register sends the name, salt and (w₀, L). Gin checks the scalar and point and stores the record only for a new username. Success returns HTTP 204.",
    ],
  ];
  const verification = [
    [
      "Username",
      "Salt + public point A",
      "POST /api/parameters looks up the account salt and returns the server’s public masking point A.",
    ],
    [
      "Build U",
      "Browser only",
      `${derive} Sample fresh α and mask its public point: U = α·G + w₀·A.`,
    ],
    [
      "Name + U",
      "ID, V + K₁",
      "POST /api/start validates U. Gin samples β, computes V = β·G, W = β·(U − w₀·A) and D = β·L. HKDF-SHA512 derives separate keys from w₀ ∥ U ∥ V ∥ W ∥ D using a salt and identity transcript. The exchange ID expires in 60 seconds.",
    ],
    [
      "Check K₁",
      "Browser only",
      "Validate V. Compute W = α·V and D = w₁·V. Repeat HKDF with label spake2+key1 and compare K₁ in constant time. Only a match permits deriving K₂ with label spake2+key2.",
    ],
    [
      "ID + K₂",
      "Session result",
      "POST /api/finish consumes the exchange ID once. Gin checks K₂ in constant time. Only success issues a fresh 15-minute HttpOnly, SameSite=Strict cookie.",
    ],
    [
      "Session request",
      "Protected profile",
      "GET /api/session sends the cookie automatically. Gin checks expiry and returns the username and expiration time for a valid session.",
    ],
  ];
  let rows = $derived(enrolling ? registration : verification);
  let cursor = $state(-1),
    timer;
  let lanes = $derived(
    rows.map(([send, receive], i) => {
      const event = events[i];
      return {
        send,
        receive,
        event,
        here: cursor === i || (cursor < 0 && event?.state === "running"),
        failed: event?.state === "failed",
        remote: receive !== "Browser only",
      };
    }),
  );
  function stop() {
    clearInterval(timer);
    cursor = -1;
  }
  function replay() {
    if (cursor >= 0) {
      stop();
      return;
    }
    cursor = 0;
    timer = setInterval(() => {
      if (++cursor >= events.length) stop();
    }, 1400);
  }
  onDestroy(stop);
  const ms = (value) => (value == null ? "…" : value.toFixed(1) + " ms");
  const out = "M 2 4 H 298",
    back = "M 298 20 H 2",
    local = "M 2 4 H 28 Q 38 4 38 12 Q 38 20 28 20 H 2";
</script>

<div class="top">
  <h2>{enrolling ? "Registration" : "Verification"}</h2>
  {#if events.length && events.at(-1).state !== "running"}<button
      onclick={replay}
    >
      {cursor >= 0 ? "Stop replay" : "↻ Replay"}
    </button>{/if}
</div>
<p aria-live="polite">
  {cursor >= 0
    ? "Slow replay · original timings"
    : events.length
      ? `${events.at(-1).state === "failed" ? "Stopped" : events.at(-1).state === "running" ? "In progress" : "Complete"} · ${ms(events.reduce((n, e) => n + (e.ms ?? 0), 0))} measured`
      : "Preview · time runs downward"}
</p>
<div class="actors"><b>Browser</b><b>Gin server</b></div>
<div class="lanes">
  {#each lanes as { send, receive, event, here, failed, remote }, i}
    <div
      class={[
        "row",
        here ? "active" : event?.state,
        failed ? "error" : "",
        cursor >= 0 && cursor < i ? "later" : "",
      ]}
    >
      <div class="label">
        {send}
        <small>{failed ? "Failed · " : ""}{event ? ms(event.ms) : "—"}</small>
      </div>
      <svg viewBox="0 0 300 24" preserveAspectRatio="none" aria-hidden="true">
        {#each remote ? [out, back] : [local] as path, j}
          <path d={path} />
          {#if here}<path
              class={["beam", j ? "return" : ""]}
              d={path}
              pathLength="100"
            />{/if}
        {/each}
        <path d="M9 15 L2 20 L9 25" />
        {#if remote}<path d="M291 0 L298 4 L291 9" />{/if}
      </svg>
      <div class="reply">{failed ? "Step failed" : receive}</div>
    </div>
  {/each}
</div>
<details bind:open>
  <summary>Algorithm log</summary>
  <p>
    Browser timings include worker startup on first use. HTTP times cover the
    full round trip. Beam speed is illustrative.
  </p>
  <ol>
    {#each rows as [label, , text], i}
      <li>
        <b>{label}</b> · {events[i]?.state ?? "not run"}
        {events[i] ? ms(events[i].ms) : ""}
        <p>{text}</p>
      </li>
    {/each}
  </ol>
</details>

<style>
  .top,
  .actors,
  .label {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }
  h2 {
    font-size: 24px;
    margin: 0;
    letter-spacing: -0.6px;
  }
  button,
  summary {
    cursor: pointer;
    color: #85efdb;
    font: inherit;
    font-weight: 600;
  }
  button {
    border: 1px solid #756da4;
    border-radius: 8px;
    background: none;
    padding: 6px 10px;
    font-size: 14px;
  }
  p {
    font-size: 14px;
    color: #d8d3f6;
    margin: 5px 0 20px;
    overflow-wrap: anywhere;
  }
  .actors {
    font-size: 14px;
    margin-bottom: 8px;
  }
  .lanes {
    margin: 0 8%;
    border-inline: 1px dashed #8981b4;
  }
  .row {
    color: #c3bdeb;
    position: relative;
    padding: 6px 0;
    text-align: center;
    font-size: 14px;
  }
  .label {
    justify-content: center;
    padding: 0 5px;
    line-height: 1.25;
  }
  small {
    font-variant-numeric: tabular-nums;
    font-size: 12px;
  }
  svg {
    display: block;
    width: 100%;
    height: 24px;
    overflow: visible;
    stroke: currentColor;
    fill: none;
    stroke-width: 1.4;
  }
  .reply {
    font-size: 12px;
    margin-top: -3px;
  }
  .complete {
    color: #82e9d5;
  }
  .active {
    color: white;
    background: #ffffff0a;
  }
  .error {
    color: #ffb6b9;
  }
  .later {
    opacity: 0.5;
  }
  .beam {
    stroke: #74e1d3;
    stroke-width: 3;
    stroke-linecap: round;
    stroke-dasharray: 16 110;
    filter: drop-shadow(0 0 3px #74e1d3);
    animation: travel 1.4s linear infinite;
  }
  .return {
    animation-delay: 0.7s;
    animation-fill-mode: backwards;
    stroke: #c2b6ff;
  }
  @keyframes travel {
    0% {
      stroke-dashoffset: 17;
    }
    48%,
    100% {
      stroke-dashoffset: -101;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .beam {
      animation: none;
      stroke-dasharray: none;
      filter: none;
    }
  }
  details {
    border-top: 1px solid #665d97;
    margin-top: 22px;
    padding-top: 15px;
  }
  summary {
    margin-bottom: 10px;
  }
  ol {
    padding-left: 20px;
    font-size: 14px;
  }
</style>
