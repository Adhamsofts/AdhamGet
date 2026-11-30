// AdhamGet browser extension: sends links to the AdhamGet app on this computer (127.0.0.1:6412).
const api = (typeof browser !== "undefined") ? browser : chrome;
const BASE = "http://127.0.0.1:6412";

async function send(url, referer) {
  try {
    const r = await fetch(BASE + "/api/add", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-AdhamGet": "1" },
      body: JSON.stringify({ url, referer: referer || "", show: true })
    });
    if (!r.ok) throw new Error(await r.text());
    note("AdhamGet", "تمت إضافة التنزيل / Download added");
    return true;
  } catch (e) {
    note("AdhamGet", "شغّل برنامج AdhamGet أولاً / Start the AdhamGet app first");
    return false;
  }
}
function note(title, message) {
  try { api.notifications.create({ type: "basic", iconUrl: "icon128.png", title, message }); } catch (e) {}
}
function setup() {
  api.contextMenus.removeAll(() => {
    api.contextMenus.create({ id: "ag-link", title: "التنزيل بواسطة AdhamGet / Download with AdhamGet", contexts: ["link"] });
    api.contextMenus.create({ id: "ag-media", title: "التنزيل بواسطة AdhamGet / Download with AdhamGet", contexts: ["video", "audio", "image"] });
    api.contextMenus.create({ id: "ag-page", title: "تنزيل هذه الصفحة بواسطة AdhamGet / Download page with AdhamGet", contexts: ["page"] });
  });
}
api.runtime.onInstalled.addListener(setup);
if (api.runtime.onStartup) api.runtime.onStartup.addListener(setup);
api.contextMenus.onClicked.addListener((info, tab) => {
  const url = info.linkUrl || info.srcUrl || info.pageUrl;
  if (url) send(url, tab && tab.url);
});
api.runtime.onMessage.addListener((msg, sender, reply) => {
  if (msg && msg.type === "add") { send(msg.url, msg.referer).then(reply); return true; }
  if (msg && msg.type === "ping") {
    fetch(BASE + "/api/ping").then(r => r.json()).then(j => reply(!!j.app)).catch(() => reply(false));
    return true;
  }
});
