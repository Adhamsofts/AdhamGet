// AdhamGet browser extension: sends links to the AdhamGet app on this computer (127.0.0.1:6412).
const api = (typeof browser !== "undefined") ? browser : chrome;
const BASE = "http://127.0.0.1:6412";
const TIMEOUT_MS = 5000;

// Result: { ok: true } or { ok: false, reason: "app" | "url" | "rejected" | "timeout" | "unknown", detail }
const MESSAGES = {
  added: "تمت إضافة التنزيل / Download added",
  app: "شغّل برنامج AdhamGet أولاً / Start the AdhamGet app first",
  url: "هذا الرابط لا يمكن تنزيله (يجب أن يبدأ بـ http أو https) / This link can't be downloaded (needs http or https)",
  rejected: "البرنامج رفض الطلب / The app rejected the request",
  timeout: "البرنامج لا يرد، جرّب مرة أخرى / The app is not responding, try again",
  unknown: "حدث خطأ غير متوقع / Unexpected error"
};

function cleanUrl(u) {
  if (typeof u !== "string") return "";
  u = u.trim();
  return /^https?:\/\/\S+$/i.test(u) ? u : "";
}

async function request(path, init) {
  const ctl = new AbortController();
  const t = setTimeout(() => ctl.abort(), TIMEOUT_MS);
  try {
    return await fetch(BASE + path, Object.assign({ signal: ctl.signal, cache: "no-store" }, init));
  } finally {
    clearTimeout(t);
  }
}

async function post(url, referer) {
  return request("/api/add", {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-AdhamGet": "1" },
    body: JSON.stringify({ url, referer: cleanUrl(referer), show: true })
  });
}

async function send(rawUrl, referer) {
  const url = cleanUrl(rawUrl);
  if (!url) return { ok: false, reason: "url" };
  let lastErr;
  // One retry: the app may be mid start-up or briefly busy.
  for (let attempt = 0; attempt < 2; attempt++) {
    try {
      const r = await post(url, referer);
      if (r.ok) return { ok: true };
      const detail = (await r.text().catch(() => "")).trim();
      if (r.status >= 500) { lastErr = { ok: false, reason: "rejected", detail }; }
      else return { ok: false, reason: r.status === 400 ? "url" : "rejected", detail };
    } catch (e) {
      lastErr = { ok: false, reason: e && e.name === "AbortError" ? "timeout" : "app", detail: String(e && e.message || e) };
    }
    await new Promise(res => setTimeout(res, 600));
  }
  return lastErr || { ok: false, reason: "unknown" };
}

async function ping() {
  try {
    const r = await request("/api/ping");
    if (!r.ok) return false;
    const j = await r.json();
    return !!(j && j.app);
  } catch (e) { return false; }
}

function note(message) {
  try {
    const p = api.notifications.create({ type: "basic", iconUrl: "icon128.png", title: "AdhamGet", message });
    if (p && p.catch) p.catch(() => {});
  } catch (e) {}
}
async function sendAndNotify(url, referer) {
  const res = await send(url, referer);
  note(res.ok ? MESSAGES.added : (MESSAGES[res.reason] || MESSAGES.unknown) + (res.detail && res.reason === "rejected" ? "\n" + res.detail.slice(0, 120) : ""));
  return res;
}

function createMenu(props) {
  try { api.contextMenus.create(props, () => { void (api.runtime.lastError); }); } catch (e) {}
}
function setup() {
  const done = () => {
    void (api.runtime.lastError);
    createMenu({ id: "ag-link", title: "التنزيل بواسطة AdhamGet / Download with AdhamGet", contexts: ["link"] });
    createMenu({ id: "ag-media", title: "التنزيل بواسطة AdhamGet / Download with AdhamGet", contexts: ["video", "audio", "image"] });
    createMenu({ id: "ag-page", title: "تنزيل هذه الصفحة بواسطة AdhamGet / Download page with AdhamGet", contexts: ["page"] });
  };
  try { api.contextMenus.removeAll(done); } catch (e) { done(); }
}
api.runtime.onInstalled.addListener(setup);
if (api.runtime.onStartup) api.runtime.onStartup.addListener(setup);
api.contextMenus.onClicked.addListener((info, tab) => {
  const url = info.linkUrl || info.srcUrl || info.pageUrl;
  sendAndNotify(url, tab && tab.url).catch(() => note(MESSAGES.unknown));
});
// Messages from the popup. Answer with a result object; never leave the port open without a reply.
api.runtime.onMessage.addListener((msg, sender, reply) => {
  if (msg && msg.type === "add") {
    send(msg.url, msg.referer).then(reply, () => reply({ ok: false, reason: "unknown" }));
    return true;
  }
  if (msg && msg.type === "ping") {
    ping().then(reply, () => reply(false));
    return true;
  }
});
