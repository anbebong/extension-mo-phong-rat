(async () => {
  const { domain } = await chrome.storage.local.get(["domain"]);
  if (!domain) return;

  const host = location.hostname.replace(/^www\./, "");
  const targetDomain = domain.replace(/^\./, "").replace(/^www\./, "");
  if (host !== targetDomain && !host.endsWith("." + targetDomain)) return;

  const dump = (storage) => {
    const out = {};
    for (let i = 0; i < storage.length; i++) {
      const key = storage.key(i);
      out[key] = storage.getItem(key);
    }
    return out;
  };

  chrome.runtime.sendMessage({
    type: "pushStorage",
    domain,
    url: location.href,
    localStorage: dump(window.localStorage),
    sessionStorage: dump(window.sessionStorage)
  });
})();
