const api = (typeof browser !== "undefined") ? browser : chrome;
const s = document.getElementById("s"), u = document.getElementById("u");
const TEXT = {
  app: "فشل: شغّل البرنامج / Failed: start the app",
  url: "الرابط غير صالح (http أو https فقط) / Invalid link (http or https only)",
  rejected: "البرنامج رفض الطلب / The app rejected the request",
  timeout: "البرنامج لا يرد / The app is not responding",
  unknown: "حدث خطأ / Something went wrong"
};
// Promise form works in Chrome (MV3) and Firefox; callbacks do not work on Firefox's browser.* namespace.
async function call(msg) {
  try { return await api.runtime.sendMessage(msg); } catch (e) { return undefined; }
}
async function activeTab() {
  try { const t = await api.tabs.query({ active: true, currentWindow: true }); return t && t[0]; } catch (e) { return undefined; }
}
async function init() {
  s.textContent = "…";
  const ok = await call({ type: "ping" });
  s.textContent = ok ? "● متصل بالبرنامج / Connected" : "● البرنامج غير شغال / App not running";
  const t = await activeTab();
  if (t && t.url) u.value = t.url;
}
async function go(url) {
  url = (url || "").trim();
  if (!url) { s.textContent = TEXT.url; return; }
  s.textContent = "…";
  const r = await call({ type: "add", url });
  if (r && r.ok) s.textContent = "تمت الإضافة / Added";
  else s.textContent = TEXT[(r && r.reason) || "app"] || TEXT.unknown;
}
document.getElementById("go").onclick = () => go(u.value);
document.getElementById("pg").onclick = async () => { const t = await activeTab(); go(t && t.url); };
init();
