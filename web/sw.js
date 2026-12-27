// Keeps the app itself available without a signal. Times always come from the network.
const CACHE = 'tuck-1';
const SHELL = ['/', '/style.css', '/app.js', '/vendor/maplibre-gl-csp.js', '/vendor/maplibre-gl-csp-worker.js', '/vendor/maplibre-gl.css', '/icon.svg', '/manifest.webmanifest'];
addEventListener('install', e => e.waitUntil(caches.open(CACHE).then(c => c.addAll(SHELL)).then(() => skipWaiting())));
addEventListener('activate', e => e.waitUntil(caches.keys().then(k => Promise.all(k.filter(x => x !== CACHE).map(x => caches.delete(x)))).then(() => clients.claim())));
addEventListener('fetch', e => {
  const u = new URL(e.request.url);
  if (e.request.method !== 'GET' || u.origin !== location.origin || u.pathname.startsWith('/api/') || u.pathname === '/healthz') return;
  const page = e.request.mode === 'navigate'; // one page, whatever the address says
  e.respondWith(fetch(e.request).then(r => {
    if (r.ok) { const copy = r.clone(); caches.open(CACHE).then(c => c.put(page ? '/' : e.request, copy)); }
    return r;
  }).catch(async () => page ? caches.match('/') : await caches.match(e.request) || Response.error()));
});
