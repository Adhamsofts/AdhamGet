const api = (typeof browser !== "undefined") ? browser : chrome;
const s = document.getElementById("s"), u = document.getElementById("u");
api.runtime.sendMessage({ type: "ping" }, ok => { s.textContent = ok ? "● متصل بالبرنامج / Connected" : "● البرنامج غير شغال / App not running"; });
api.tabs.query({ active: true, currentWindow: true }, tabs => { if (tabs[0]) u.value = tabs[0].url; });
function go(url) { api.runtime.sendMessage({ type: "add", url }, ok => { s.textContent = ok ? "تمت الإضافة / Added" : "فشل: شغّل البرنامج / Failed: start the app"; }); }
document.getElementById("go").onclick = () => go(u.value.trim());
document.getElementById("pg").onclick = () => api.tabs.query({ active: true, currentWindow: true }, t => go(t[0].url));
