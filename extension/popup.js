const serverUrlInput = document.getElementById("serverUrl");
const domainInput = document.getElementById("domain");
const statusEl = document.getElementById("status");

function showStatus(text) {
  statusEl.textContent = text;
  setTimeout(() => (statusEl.textContent = ""), 2000);
}

(async () => {
  const stored = await chrome.storage.local.get(["serverUrl", "domain"]);
  serverUrlInput.value = stored.serverUrl || "http://127.0.0.1:8787";
  domainInput.value = stored.domain || "";
})();

document.getElementById("save").addEventListener("click", async () => {
  await chrome.storage.local.set({
    serverUrl: serverUrlInput.value.trim(),
    domain: domainInput.value.trim()
  });
  showStatus("Da luu");
});

document.getElementById("pushNow").addEventListener("click", () => {
  chrome.runtime.sendMessage({ type: "push" }, () => showStatus("Da push"));
});
