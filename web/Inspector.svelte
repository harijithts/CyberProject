<script>
  let { packets, busy, clear } = $props();
  let expanded = $state(false);
  let revealed = $state(null);
  $effect(() => {
    if (revealed && revealed !== packets) revealed = null;
  });
  function display(text, raw) {
    if (!text) return "No body";
    try {
      return JSON.stringify(
        JSON.parse(text),
        (key, value) =>
          !raw && ["record", "k1", "k2", "id"].includes(key)
            ? "[masked]"
            : value,
        2,
      );
    } catch {
      return "Non-JSON response";
    }
  }
  function size(text) {
    return new TextEncoder().encode(text ?? "").length;
  }
</script>

<details
  bind:open={expanded}
  ontoggle={(e) => {
    if (!e.currentTarget.open) revealed = null;
  }}
>
  <summary>
    HTTP inspector <span>
      {packets.length}
      {packets.length === 1 ? "request" : "requests"}
    </span>
  </summary>
  <p>
    Current exchange only. Sizes count JSON body bytes, not HTTP headers.
    Cookies and local worker messages are excluded.
  </p>
  {#if packets.length}
    <div class="tools">
      <button
        disabled={busy}
        onclick={() => (revealed = revealed === packets ? null : packets)}
      >
        {revealed === packets
          ? "Mask sensitive fields"
          : "Reveal sensitive fields"}
      </button>
      <button
        disabled={busy}
        onclick={() => {
          revealed = null;
          clear();
        }}
      >
        Clear trace
      </button>
    </div>
    <p>
      Registration records, exchange IDs and proofs are sensitive. Mask them
      before sharing your screen.
    </p>
    {#each packets as packet}
      <article>
        <h3>{packet.method} {packet.url} <span>{packet.status}</span></h3>
        <div class="pair">
          {#each ["request", "response"] as side}
            <div>
              <b>{side === "request" ? "Sent" : "Received"}</b> · {size(
                packet[side],
              )} B
              <pre>{side === "response" && packet.response === null
                  ? "No response yet"
                  : display(packet[side], revealed === packets)}</pre>
            </div>
          {/each}
        </div>
      </article>
    {/each}
  {:else}<p>Register or sign in to inspect traffic.</p>{/if}
</details>

<style>
  details {
    width: min(1024px, 92%);
    margin: 20px auto 0;
    background: white;
    border-radius: 18px;
    padding: 18px clamp(16px, 3vw, 32px);
    box-sizing: border-box;
  }
  summary,
  button {
    cursor: pointer;
    font-weight: 600;
  }
  summary {
    font-size: 18px;
  }
  span {
    float: right;
    font-size: 14px;
    color: #5843bd;
  }
  p,
  .pair {
    font-size: 14px;
  }
  article {
    border-top: 1px solid #928ab655;
  }
  h3 {
    font: 600 15px monospace;
  }
  .tools {
    display: flex;
    gap: 12px;
    flex-wrap: wrap;
  }
  button {
    background: transparent;
    border: 1px solid #928ab6;
    border-radius: 8px;
    padding: 9px;
    color: inherit;
  }
  button:disabled {
    opacity: 0.55;
    cursor: wait;
  }
  .pair {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr));
    gap: 14px;
  }
  pre {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font: 13px/1.6 monospace;
    background: #f5f5fb;
    padding: 14px;
    border-radius: 10px;
    user-select: text;
  }
  :global(.dark) details {
    background: #202034;
  }
  :global(.dark) pre {
    background: #151525;
  }
  :global(.dark) span {
    color: #85efdb;
  }
</style>
