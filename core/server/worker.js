// Keeps the panel from the last visit. When this PC does not answer, a browser can
// only say that the page is gone, but the panel can say what to do.
const keep = async answer => {
  if (answer.ok) await (await caches.open("panel")).put("/", answer.clone());
  return answer;
};

addEventListener("install", e => e.waitUntil(fetch("/").then(keep)));

addEventListener("fetch", e => {
  if (e.request.mode !== "navigate" || new URL(e.request.url).pathname !== "/") return;
  const now = fetch(e.request).then(keep);
  const late = new Promise((_, reject) => setTimeout(reject, 5000));
  e.respondWith(Promise.race([now, late]).catch(async () => await caches.match("/") || now));
});
