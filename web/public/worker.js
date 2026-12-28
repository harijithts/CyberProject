async function load() {
  importScripts("/wasm_exec.js");
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(
    fetch("/client.wasm"),
    go.importObject,
  );
  go.run(instance);
}
let ready;
self.onmessage = async ({ data }) => {
  try {
    await (ready ??= load());
    postMessage({ value: self.exchange(...data) });
  } catch {
    postMessage({ error: true });
  }
};
