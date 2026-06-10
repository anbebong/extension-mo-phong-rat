// Cau hinh mac dinh - co the chinh sua trong popup
const DEFAULT_CONFIG = {
  serverUrl: "http://127.0.0.1:8787",
  domain: "" // vd: "example.com" - de trong se khong sync
};

async function getConfig() {
  const stored = await chrome.storage.local.get(["serverUrl", "domain"]);
  return {
    serverUrl: stored.serverUrl || DEFAULT_CONFIG.serverUrl,
    domain: stored.domain || DEFAULT_CONFIG.domain
  };
}

async function setConfig(cfg) {
  await chrome.storage.local.set(cfg);
}
