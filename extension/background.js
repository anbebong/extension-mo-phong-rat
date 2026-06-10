importScripts("config.js");

function cookieToPayload(cookie) {
  return {
    name: cookie.name,
    value: cookie.value,
    domain: cookie.domain,
    path: cookie.path,
    secure: cookie.secure,
    httpOnly: cookie.httpOnly,
    sameSite: cookie.sameSite,
    expirationDate: cookie.expirationDate,
    hostOnly: cookie.hostOnly,
    session: cookie.session,
    storeId: cookie.storeId
  };
}

async function pushCookies() {
  const { serverUrl, domain } = await getConfig();
  if (!domain) return;

  const cookies = await chrome.cookies.getAll({ domain });
  try {
    await fetch(`${serverUrl}/cookies`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        domain,
        cookies: cookies.map(cookieToPayload)
      })
    });
  } catch (e) {
    console.error("Cookie Sync: push failed", e);
  }
}

let pushTimer = null;
function schedulePush() {
  if (pushTimer) clearTimeout(pushTimer);
  pushTimer = setTimeout(pushCookies, 1000);
}

chrome.cookies.onChanged.addListener(async (changeInfo) => {
  const { domain } = await getConfig();
  if (!domain) return;
  const cookieDomain = changeInfo.cookie.domain.replace(/^\./, "");
  const targetDomain = domain.replace(/^\./, "");
  if (cookieDomain === targetDomain || cookieDomain.endsWith("." + targetDomain)) {
    schedulePush();
  }
});

chrome.runtime.onStartup.addListener(pushCookies);
chrome.runtime.onInstalled.addListener(pushCookies);

async function pushStorage(msg) {
  const { serverUrl } = await getConfig();
  try {
    await fetch(`${serverUrl}/storage`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        domain: msg.domain,
        url: msg.url,
        localStorage: msg.localStorage,
        sessionStorage: msg.sessionStorage
      })
    });
  } catch (e) {
    console.error("Cookie Sync: push storage failed", e);
  }
}

chrome.runtime.onMessage.addListener((msg, sender, sendResponse) => {
  if (msg.type === "push") {
    pushCookies().then(() => sendResponse({ ok: true }));
    return true;
  }
  if (msg.type === "pushStorage") {
    pushStorage(msg).then(() => sendResponse({ ok: true }));
    return true;
  }
});
