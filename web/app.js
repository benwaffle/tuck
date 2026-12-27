// Tuck's interface. No framework: h() makes elements, each view redraws itself.
const $ = i => document.getElementById(i);
const h = (tag, a = {}, ...kids) => {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(a)) {
    if (v == null || v === false) continue;
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'style') e.style.cssText = v;
    else e.setAttribute(k, v === true ? '' : v);
  }
  e.append(...kids.flat(9).filter(k => k != null && k !== false));
  return e;
};
const paths = { // Lucide
  search: 'M21 21l-4.3-4.3M19 11a8 8 0 1 1-16 0 8 8 0 0 1 16 0', back: 'M15 18l-6-6 6-6', close: 'M18 6 6 18M6 6l12 12', swap: 'M7 4v16M3 16l4 4 4-4M17 20V4M21 8l-4-4-4 4',
  locate: 'M2 12h3M19 12h3M12 2v3M12 19v3M19 12a7 7 0 1 1-14 0 7 7 0 0 1 14 0', clock: 'M12 6v6l4 2M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0', sliders: 'M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M2 14h4M10 8h4M18 16h4',
  bike: 'M22 17.5a3.5 3.5 0 1 1-7 0 3.5 3.5 0 0 1 7 0M9 17.5a3.5 3.5 0 1 1-7 0 3.5 3.5 0 0 1 7 0M16 5a1 1 0 1 1-2 0 1 1 0 0 1 2 0M12 17.5V14l-3-3 4-3 2 3h2',
  walk: 'M13 4.5a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0M8 21l3-7-2-2 1-5 3 1 2 3 3 1M13 21l-2-7M10 7l-3 2-1 3', train: 'M8 3h8a4 4 0 0 1 4 4v6a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4V7a4 4 0 0 1 4-4M4 11h16M12 3v8M8 21l-2-3M18 18l2 3M8 14h.01M16 14h.01',
  home: 'M3 10l9-7 9 7v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1zM9 21v-8h6v8', star: 'M12 2l3 7 7 .6-5.300 4.700 1.600 7L12 17.500 5.700 21.300l1.600-7L2 9.600 9 9z', pin: 'M20 10c0 6-8 12-8 12s-8-6-8-12a8 8 0 0 1 16 0M15 10a3 3 0 1 1-6 0 3 3 0 0 1 6 0',
  work: 'M16 7V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v2M4 7h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2', nav: 'M3 11l19-9-9 19-2-8z',
};
const icon = n => {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg'), p = document.createElementNS('http://www.w3.org/2000/svg', 'path');
  s.setAttribute('viewBox', '0 0 24 24'); s.setAttribute('class', 'i'); s.setAttribute('aria-hidden', 'true'); p.setAttribute('d', paths[n]); s.append(p);
  return s;
};
const store = { get(k, d) { try { return JSON.parse(localStorage.getItem(k)) ?? d; } catch { return d; } }, set(k, v) { try { localStorage.setItem(k, JSON.stringify(v)); } catch { /* private mode */ } } };

let skew = 0; // server clock minus ours, seconds
const now = () => Date.now() / 1000 + skew;
const tz = { timeZone: 'America/New_York' };
const clock = t => new Date(t * 1000).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit', ...tz });
const mins = s => Math.max(0, Math.round(s / 60));
const long = s => { const m = mins(s); return m < 60 ? `${m} min` : `${m / 60 | 0} h ${m % 60} min`; };
const until = t => { const m = Math.floor((t - now()) / 60); return m < 1 ? 'now' : m < 60 ? `${m} min` : clock(t); };
const miles = m => m < 160 ? `${Math.round(m * 3.28 / 50) * 50 || 50} ft` : `${(m / 1609).toFixed(1)} mi`;
const HUE = { subway: '#4b5563', path: '#d93a30', rail: '#0f5fa6', lightrail: '#0d7d6c', ferry: '#0b6f8a', bus: '#1c4fa0' };
const hue = l => { const c = (l.color || '').toLowerCase(); return /^[0-9a-f]{6}$/.test(c) && !['000000', 'ffffff'].includes(c) ? '#' + c : HUE[l.kind] || '#4b5563'; };
const onHue = c => { const n = parseInt(c.slice(1), 16); return ((n >> 16) * 299 + (n >> 8 & 255) * 587 + (n & 255) * 114) / 1000 > 150 ? '#15181b' : '#fff'; };
const badge = l => h('span', { class: `badge ${l.kind}`, style: `background:${hue(l)};color:${onHue(hue(l))}` }, l.route);

function toast(t) { $('toast').textContent = t; $('toast').className = 'on'; clearTimeout(toast.t); toast.t = setTimeout(() => $('toast').className = '', 3500); }

async function api(path, opt) {
  let r;
  try { r = await fetch(path, opt); } catch (e) { if (e.name === 'AbortError') throw e; throw new Error('No connection. Check your signal and try again.'); }
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error ? j.error[0].toUpperCase() + j.error.slice(1) : 'Something went wrong. Try again.');
  if (j.now) skew = j.now - Date.now() / 1000;
  return j;
}

// ---- map
const dark = matchMedia('(prefers-color-scheme: dark)');
const NYC = [-73.97, 40.735];
let map = null, me = null, meMark = null, marks = [], drawn = [];
const style = () => `https://tiles.openfreemap.org/styles/${dark.matches ? 'dark' : 'positron'}`;
function startMap() {
  try {
    maplibregl.setWorkerUrl('/vendor/maplibre-gl-csp-worker.js');
    const l = store.get('last', null);
    map = new maplibregl.Map({ container: 'map', style: style(), center: l || NYC, zoom: l ? 13.5 : 11, attributionControl: { compact: true }, dragRotate: false, pitchWithRotate: false });
    map.touchZoomRotate.disableRotation();
  } catch { map = null; return; } // no WebGL: the lists still work
  map.on('style.load', layers);
  dark.addEventListener('change', () => map.setStyle(style()));
  map.on('contextmenu', e => drop(e.lngLat));
  let hold; // press and hold
  map.on('touchstart', e => { clearTimeout(hold); if (e.points.length === 1) hold = setTimeout(() => drop(e.lngLat), 600); });
  for (const n of ['touchend', 'touchcancel', 'touchmove', 'movestart']) map.on(n, () => clearTimeout(hold));
  map.on('click', 'stations', e => go({ name: 'station', id: e.features[0].properties.id }));
}
const fc = f => ({ type: 'FeatureCollection', features: f });
let stationDots = [];
function layers() {
  if (map.getSource('trip')) return;
  map.addSource('trip', { type: 'geojson', data: fc(drawn) });
  map.addSource('stations', { type: 'geojson', data: fc(stationDots) });
  const edge = dark.matches ? '#16191d' : '#fff', round = { 'line-cap': 'round', 'line-join': 'round' };
  map.addLayer({ id: 'stations', type: 'circle', source: 'stations', paint: { 'circle-radius': ['interpolate', ['linear'], ['zoom'], 12, 4, 16, 9], 'circle-color': ['get', 'c'], 'circle-stroke-color': edge, 'circle-stroke-width': 2 } });
  map.addLayer({ id: 'case', type: 'line', source: 'trip', filter: ['!=', ['get', 'm'], 'walk'], layout: round, paint: { 'line-color': edge, 'line-width': 10 } });
  map.addLayer({ id: 'line', type: 'line', source: 'trip', filter: ['!=', ['get', 'm'], 'walk'], layout: round, paint: { 'line-color': ['get', 'c'], 'line-width': 6 } });
  map.addLayer({ id: 'walk', type: 'line', source: 'trip', filter: ['==', ['get', 'm'], 'walk'], layout: round, paint: { 'line-color': dark.matches ? '#b9c0c8' : '#5a626b', 'line-width': 5, 'line-dasharray': [0.1, 2] } });
}
const lonlat = g => { const o = []; for (let i = 0; i < g.length; i += 2) o.push([g[i + 1], g[i]]); return o; };
const bikeHue = () => dark.matches ? '#ff7a40' : '#d13b00';
function pad() { return innerWidth >= 800 ? { top: 50, bottom: 50, left: 450, right: 60 } : { top: 60, left: 40, right: 60, bottom: Math.min(innerHeight * .62, innerHeight - sheetY + 30) }; }
const mid = () => { const p = pad(); return [(p.left - p.right) / 2, (p.top - p.bottom) / 2]; };
function draw(j, fit = true) {
  if (!map) return;
  marks.forEach(m => m.remove()); marks = [];
  drawn = j ? j.legs.map(l => ({ type: 'Feature', properties: { m: l.m, c: l.m === 'bike' ? bikeHue() : hue(l) }, geometry: { type: 'LineString', coordinates: lonlat(l.g) } })) : [];
  map.getSource('trip')?.setData(fc(drawn));
  if (!j) return;
  const all = j.legs.flatMap(l => lonlat(l.g));
  marks.push(new maplibregl.Marker({ element: h('div', { class: 'pin' }) }).setLngLat(all[0]).addTo(map), new maplibregl.Marker({ element: h('div', { class: 'pin b' }) }).setLngLat(all.at(-1)).addTo(map));
  if (fit) { const b = new maplibregl.LngLatBounds(all[0], all[0]); all.forEach(p => b.extend(p)); map.fitBounds(b, { padding: pad(), maxZoom: 16, duration: 500 }); }
}
function showStations(list) {
  stationDots = list.map(s => ({ type: 'Feature', properties: { id: s.id, c: hue(s.lines[0]) }, geometry: { type: 'Point', coordinates: [s.lon, s.lat] } }));
  map?.getSource('stations')?.setData(fc(stationDots));
}
function drop(p) { navigator.vibrate?.(15); go({ name: 'plan', to: { name: 'Dropped pin', lat: +p.lat.toFixed(5), lon: +p.lng.toFixed(5) } }); }

// ---- location
let watching = null, following = false;
function locate(ask) {
  return new Promise(ok => {
    if (!navigator.geolocation) return ok(null);
    if (me && Date.now() - me.at < 60000) return ok(me);
    if (watching == null) watching = navigator.geolocation.watchPosition(p => {
      const first = !me;
      me = { name: 'Your location', here: true, lat: p.coords.latitude, lon: p.coords.longitude, at: Date.now() };
      store.set('last', [me.lon, me.lat]);
      if (map) { meMark ??= new maplibregl.Marker({ element: h('div', { class: 'me' }) }).setLngLat([me.lon, me.lat]).addTo(map); meMark.setLngLat([me.lon, me.lat]); if (following) map.easeTo({ center: [me.lon, me.lat], duration: 600 }); }
      if (first) dispatchEvent(new Event('located'));
      ok(me); view?.moved?.();
    }, () => { navigator.geolocation.clearWatch(watching); watching = null; if (ask) toast('Your location is off. Allow it in your browser, or type a start.'); ok(null); }, { enableHighAccuracy: true, maximumAge: 15000, timeout: 12000 });
    else setTimeout(() => ok(me), 4000);
  });
}
$('locate').append(icon('locate'));
$('locate').onclick = async () => { const p = await locate(true); if (p) map?.easeTo({ center: [p.lon, p.lat], zoom: Math.max(map.getZoom(), 14.5), offset: mid() }); };

// ---- bottom sheet
let sheetY = 0;
const stops = () => [8, innerHeight * .45, innerHeight - 190];
function setSheet(y) { sheetY = y; document.documentElement.style.setProperty('--y', `${y - 8}px`); document.documentElement.style.setProperty('--hid', `${Math.max(0, y - 8)}px`); }
const snap = n => setSheet(stops()[n]);
{
  const g = $('grip'); let s = null;
  g.onpointerdown = e => { s = { y: e.clientY, at: sheetY, t: Date.now(), last: e.clientY }; g.setPointerCapture(e.pointerId); $('sheet').classList.add('drag'); };
  g.onpointermove = e => { if (s) { s.last = e.clientY; const [a, , b] = stops(); setSheet(Math.max(a, Math.min(b, s.at + e.clientY - s.y))); } };
  g.onpointerup = g.onpointercancel = () => {
    if (!s) return; $('sheet').classList.remove('drag');
    const d = s.last - s.y, all = stops(); let i = all.reduce((b, v, k) => Math.abs(v - sheetY) < Math.abs(all[b] - sheetY) ? k : b, 0);
    const from = all.reduce((b, v, k) => Math.abs(v - s.at) < Math.abs(all[b] - s.at) ? k : b, 0);
    if (Math.abs(d) < 6) i = from === 0 ? 1 : 0; else if (Date.now() - s.t < 300 && i === from) i = Math.max(0, Math.min(2, from + Math.sign(d)));
    snap(i); s = null;
  };
  addEventListener('resize', () => { if (!s && document.activeElement?.tagName !== 'INPUT') snap(1); });
}

// ---- preferences
const DEF = { maxbike: 40, pace: '1', fold: 60, without: [] };
let pref = { ...DEF, ...store.get('prefs', {}) };
function openPrefs() {
  const d = $('prefs'), p = structuredClone(pref);
  const out = h('b', { class: 'end' }, `${p.maxbike} min`);
  const kinds = [['subway', 'Subway'], ['bus', 'Local and select buses'], ['express', 'Express buses'], ['path', 'PATH'], ['rail', 'LIRR, Metro-North and NJ Transit trains'], ['lightrail', 'Light rail'], ['ferry', 'Ferries']];
  d.replaceChildren(h('form', { method: 'dialog', onsubmit: () => { pref = p; store.set('prefs', p); view?.replan?.(); } },
    h('h1', {}, 'Trip options'),
    h('label', { class: 'v' }, 'Longest single ride', out, h('input', { type: 'range', min: 5, max: 90, step: 5, value: p.maxbike, oninput: e => { p.maxbike = +e.target.value; out.textContent = `${p.maxbike} min`; } })),
    h('label', {}, 'Riding pace', h('select', { onchange: e => p.pace = e.target.value }, [['1.25', 'Relaxed'], ['1', 'Normal, 10 mph'], ['0.8', 'Quick']].map(([v, t]) => h('option', { value: v, selected: v === p.pace }, t)))),
    h('label', {}, 'Time to fold or unfold', h('select', { onchange: e => p.fold = +e.target.value }, [[20, '20 seconds'], [60, '1 minute'], [120, '2 minutes']].map(([v, t]) => h('option', { value: v, selected: v === p.fold }, t)))),
    kinds.map(([k, t]) => h('label', {}, t, h('input', { type: 'checkbox', checked: !p.without.includes(k), onchange: e => p.without = e.target.checked ? p.without.filter(x => x !== k) : [...p.without, k] }))),
    h('button', { class: 'go wide' }, 'Done')));
  d.onclick = e => { if (e.target === d) d.close(); };
  d.showModal();
}

// ---- views
let view = null, timers = [];
const every = (s, f) => timers.push(setInterval(() => { if (!document.hidden) f(); }, s * 1000));
const show = (...k) => $('view').replaceChildren(...k.flat(9).filter(x => x != null && x !== false));
const wait = t => h('div', { class: 'wait' }, t);
function render(s) {
  view?.leave?.(); timers.forEach(clearInterval); timers = []; following = false;
  $('view').scrollTop = 0;
  view = ({ home, search, plan, trip, station })[s.name](s) || {};
}
function go(s) { history.pushState(s, ''); render(s); }
function swapState(s) { history.replaceState(s, ''); }
addEventListener('popstate', e => render(e.state || { name: 'home' }));
const back = () => history.state?.name && history.state.name !== 'home' && history.length > 1 ? history.back() : go({ name: 'home' });
const backBtn = () => h('button', { class: 'icon', 'aria-label': 'Back', onclick: back, style: 'margin-inline-start:-12px' }, icon('back'));

const saved = () => store.get('saved', {});
function remember(p) { if (p.here) return; store.set('recent', [p, ...store.get('recent', []).filter(x => x.name !== p.name || x.sub !== p.sub)].slice(0, 12)); }

function lineRow(l) {
  const [a, ...r] = l.times;
  return h('div', { class: 'dep' }, badge(l), h('span', { class: 'head' }, l.head), h('span', { class: 'times' }, h('b', { class: a.live && 'live' }, until(a.t)), r.length ? h('span', { class: 'dim small' }, ' ' + r.slice(0, 2).map(x => until(x.t).replace(' min', '')).join(', ')) : null));
}
const fresh = b => ({ ...b, lines: b.lines.map(l => ({ ...l, times: l.times.filter(t => t.t > now() - 20) })).filter(l => l.times.length) });

function home() {
  draw(null); snap(1);
  const boards = h('div', {}, wait('Finding departures near you…'));
  let data = null, at = null;
  const paint = () => {
    if (!data) return;
    const l = data.map(fresh).filter(b => b.lines.length);
    boards.replaceChildren(...l.length ? l.map(b => h('button', { class: 'board', style: 'display:block;width:100%', onclick: () => go({ name: 'station', id: b.id }) },
      h('div', { class: 'row' }, h('h3', { class: 'grow head' }, b.name), h('span', { class: 'dim small' }, miles(b.dist))), b.lines.sort((x, y) => x.times[0].t - y.times[0].t).slice(0, 4).map(lineRow))) : [h('p', { class: 'dim' }, 'No departures near here in the next two hours.')]);
  };
  const load = async () => {
    const p = me || at; if (!p) return;
    try { data = (await api(`/api/nearby?at=${p.lat},${p.lon}`)).stations; showStations(data); paint(); } catch (e) { if (!data) boards.replaceChildren(h('p', { class: 'dim' }, e.message)); }
  };
  const s = saved(), rec = store.get('recent', []);
  const place = (k, t, i) => h('button', { class: 'chip', onclick: () => s[k] ? go({ name: 'plan', to: s[k] }) : go({ name: 'search', save: k }) }, icon(i), s[k] ? t : `Set ${t.toLowerCase()}`);
  show(h('button', { class: 'where', onclick: () => go({ name: 'search', field: 'to' }) }, icon('search'), 'Where to?'),
    h('div', { class: 'chips' }, place('home', 'Home', 'home'), place('work', 'Work', 'work'), rec.slice(0, 5).map(p => h('button', { class: 'chip', onclick: () => go({ name: 'plan', to: p }) }, p.name))),
    h('h2', {}, 'Departures nearby'), boards);
  let first = true;
  const center = () => { if (first && me && map) { first = false; map.easeTo({ center: [me.lon, me.lat], zoom: 14, offset: mid() }); } };
  locate(false).then(p => { if (!p) { const c = map?.getCenter(); at = { lat: c?.lat ?? NYC[1], lon: c?.lng ?? NYC[0] }; } else center(); load(); });
  every(30, load); every(5, paint);
  return {};
}

function search(s) {
  snap(0);
  const list = h('div', {}), input = h('input', { class: 'q', type: 'search', placeholder: s.save ? `Address for ${s.save}` : s.field === 'from' ? 'Where from?' : 'Where to?', autocomplete: 'off', autocapitalize: 'off', spellcheck: 'false', enterkeyhint: 'search', 'aria-label': 'Search for a place' });
  const pick = p => {
    if (s.save) { store.set('saved', { ...saved(), [s.save]: { ...p, name: s.save === 'home' ? 'Home' : 'Work', sub: p.name } }); toast(`${s.save === 'home' ? 'Home' : 'Work'} saved`); return history.back(); }
    remember(p); const n = { name: 'plan', from: s.from, to: s.to, time: s.time, by: s.by, [s.field]: p }; if (p.here) delete n[s.field];
    history.replaceState(n, ''); render(n);
  };
  const row = (p, i) => h('button', { class: 'item', onclick: () => pick(p) }, icon(i), h('span', {}, h('b', {}, p.name), p.sub || p.kind ? h('span', { class: 'dim small' }, [p.kind && !['address', 'street', 'corner'].includes(p.kind) && p.kind[0].toUpperCase() + p.kind.slice(1), p.sub].filter(Boolean).join(', ')) : null));
  const idle = () => { const v = saved(); list.replaceChildren(...[s.field === 'from' && row({ name: 'Your location', here: true }, 'locate'), !s.save && v.home && row(v.home, 'home'), !s.save && v.work && row(v.work, 'work'), ...store.get('recent', []).map(p => row(p, 'clock'))].filter(Boolean)); };
  let ctl, t, top = null;
  const run = async () => {
    const q = input.value.trim(); ctl?.abort(); top = null; if (q.length < 2) return idle();
    ctl = new AbortController(); const c = map?.getCenter(), a = me || (c ? { lat: c.lat, lon: c.lng } : null);
    try {
      const r = await api(`/api/search?q=${encodeURIComponent(q)}${a ? `&at=${a.lat},${a.lon}` : ''}`, { signal: ctl.signal }); top = r[0];
      list.replaceChildren(...r.length ? r.map(p => row(p, /station/.test(p.kind) ? 'train' : 'pin')) : [h('p', { class: 'dim' }, 'Nothing found. Try a street address, or hold a spot on the map.')]);
    } catch (e) { if (e.name !== 'AbortError') list.replaceChildren(h('p', { class: 'dim' }, e.message)); }
  };
  input.oninput = () => { clearTimeout(t); t = setTimeout(run, 160); };
  input.onkeydown = e => { if (e.key === 'Enter' && top) pick(top); };
  show(h('div', { class: 'row', style: 'margin-bottom:8px;padding:3px 3px 0 0' }, backBtn(), input), list);
  idle(); input.focus();
  return { leave: () => ctl?.abort() };
}

function strip(j) {
  const T = Math.max(1, j.legs.reduce((a, l) => a + l.en - l.st, 0));
  return h('div', { class: 'strip', 'aria-hidden': 'true' }, j.legs.filter(l => l.en - l.st >= 60).map(l => {
    const f = (l.en - l.st) / T, c = l.m === 'bike' ? '#c93900' : l.m === 'walk' ? null : hue(l);
    return h('span', { style: `flex-grow:${Math.max(f, .07)};${c ? `background:${c};color:${onHue(c)}` : 'background:var(--soft);color:var(--dim)'}` }, l.m === 'ride' ? (l.route.length < 6 || f > .3 ? l.route : icon('train')) : [icon(l.m), f > .16 ? mins(l.en - l.st) : '']);
  }));
}
const summary = j => {
  const r = j.legs.filter(l => l.m === 'ride'), up = j.legs.reduce((a, l) => a + (l.m === 'bike' ? l.up || 0 : 0), 0);
  return [mins(j.bike) ? `${mins(j.bike)} min riding` : 'No riding', up > 15 && `${Math.round(up * 3.28 / 10) * 10} ft climb`, r[0] && `from ${r[0].from}`].filter(Boolean).join(' · ');
};

function plan(s) {
  snap(1);
  const list = h('div', {}); let res = null, ctl;
  const label = p => p ? p.name : 'Your location';
  const edit = field => go({ name: 'search', field, from: s.from, to: s.to, time: s.time, by: s.by });
  const when = () => !s.time ? 'Leave now' : `${s.by === 'arr' ? 'Arrive by' : 'Leave at'} ${new Date(s.time * 1000).toLocaleString([], { weekday: 'short', hour: 'numeric', minute: '2-digit', ...tz })}`;
  const paint = () => {
    if (!res) return;
    const open = (j, i) => go({ name: 'trip', j, from: s.from, to: s.to });
    const vs = (j, t, i) => j ? h('button', { onclick: () => open(j) }, h('b', {}, long(j.arr - res.from)), h('span', { class: 'dim small' }, t)) : h('div', {}, h('b', {}, '–'), h('span', { class: 'dim small' }, t));
    list.replaceChildren(...[
      res.options.map(j => h('button', { class: 'card', onclick: () => open(j), onpointerenter: () => draw(j, false) },
        h('div', { class: 'tag' }, j.tags.join(' · ')), h('div', { class: 'row' }, h('span', { class: 'big' }, long(j.arr - (s.time ? j.leave : Math.max(j.leave, res.from)))), h('span', { class: 'end small dim' }, `${clock(j.leave).replace(/ [AP]M/i, '')} – ${clock(j.arr)}`)),
        strip(j), h('div', { class: 'small dim' }, summary(j), (() => { const r = j.legs.find(l => l.m === 'ride'); return r && r.st - now() < 5400 && r.st > now() ? [' · ', h('span', { class: r.live && 'live' }, r.route, ' in ', until(r.st))] : null; })()))),
      !res.options.length && h('p', { class: 'dim' }, 'No trip fits these options.'),
      h('div', { class: 'vs' }, vs(res.transit, 'Transit only, no bike'), vs(res.bike, 'Bike only')),
      res.stale.length ? h('p', { class: 'dim small' }, 'Some schedules used here have expired, so times may be off.') : null,
      h('p', { class: 'dim small' }, res.options.length && !s.time ? 'Door-to-door times count from now, including the wait.' : ''),
      s.by !== 'arr' && res.options.length ? h('button', { class: 'chip', onclick: () => { s = { ...s, time: Math.round(Math.min(...res.options.map(j => j.leave)) + 120), by: 'dep' }; swapState(s); head(); load(); } }, 'Later trips') : null].flat().filter(Boolean));
  };
  const load = async quiet => {
    ctl?.abort(); ctl = new AbortController(); const sig = ctl.signal;
    if (!quiet) { res = null; draw(null); list.replaceChildren(wait('Comparing trains, buses, ferries and bike routes…')); }
    try {
      const from = s.from || await locate(true), to = s.to || await locate(true);
      if (sig.aborted) return;
      if (!from || !to) return list.replaceChildren(h('p', {}, 'Choose where to start.'), h('button', { class: 'chip', onclick: () => edit(from ? 'to' : 'from') }, icon('search'), 'Search'));
      const r = await api(`/api/plan?from=${from.lat},${from.lon}&to=${to.lat},${to.lon}&time=${s.time || 0}&by=${s.by || 'dep'}&maxbike=${pref.maxbike}&pace=${pref.pace}&fold=${pref.fold}&without=${pref.without.join(',')}`, { signal: sig });
      if (sig.aborted) return;
      res = r; paint(); if (!quiet && r.options[0]) draw(r.options[0]);
    } catch (e) { if (e.name !== 'AbortError' && !quiet) list.replaceChildren(h('p', {}, e.message), h('button', { class: 'chip', onclick: () => load() }, 'Try again')); }
  };
  const pickTime = () => {
    const d = $('whenbox'), local = new Date((s.time || now()) * 1000), f = new Intl.DateTimeFormat('sv-SE', { dateStyle: 'short', timeStyle: 'short', ...tz }).format(local).replace(' ', 'T');
    const kind = h('select', {}, [['dep', 'Leave at'], ['arr', 'Arrive by']].map(([v, t]) => h('option', { value: v, selected: v === s.by }, t))), at = h('input', { type: 'datetime-local', value: f, 'aria-label': 'Date and time' });
    const done = n => { s = { ...s, ...n }; swapState(s); d.close(); head(); load(); };
    d.replaceChildren(h('h1', {}, 'When'), h('label', {}, kind, at), h('button', { class: 'go wide', onclick: () => { const t = nyTime(at.value); if (t) done({ time: t, by: kind.value }); } }, 'Set time'), h('button', { class: 'chip wide', style: 'justify-content:center', onclick: () => done({ time: 0, by: 'dep' }) }, 'Leave now'));
    d.onclick = e => { if (e.target === d) d.close(); }; d.showModal();
  };
  const top = h('div', {});
  const head = () => top.replaceChildren(
    h('div', { class: 'row' }, h('button', { class: 'icon', 'aria-label': 'Close', style: 'margin-inline-start:-12px', onclick: () => go({ name: 'home' }) }, icon('close')),
      h('div', { class: 'ends grow' }, h('button', { class: 'f', onclick: () => edit('from') }, h('span', { class: 'dot' }), h('span', {}, label(s.from))), h('button', { class: 'f', onclick: () => edit('to') }, h('span', { class: 'dot b' }), h('span', {}, label(s.to))),
        h('button', { class: 'swap', 'aria-label': 'Swap start and destination', onclick: () => { s = { ...s, from: s.to, to: s.from }; swapState(s); head(); load(); } }, icon('swap')))),
    h('div', { class: 'chips' }, h('button', { class: 'chip', onclick: pickTime }, icon('clock'), when()), h('button', { class: 'chip', onclick: openPrefs }, icon('sliders'), 'Options')));
  head(); show(top, list); load();
  every(45, () => { if (!s.time) load(true); }); every(10, paint);
  return { replan: () => load(), leave: () => ctl?.abort() };
}

// nyTime reads a wall-clock time in New York, wherever the phone is.
function nyTime(v) {
  if (!v) return 0;
  const u = Date.parse(v + ':00Z'), read = t => Date.parse(new Intl.DateTimeFormat('sv-SE', { dateStyle: 'short', timeStyle: 'medium', ...tz }).format(new Date(t)).replace(' ', 'T') + 'Z');
  let t = u - (read(u) - u); t += u - read(t); return Math.round(t / 1000);
}

function trip(s) {
  snap(1);
  const j = s.j, legs = structuredClone(j.legs), rides = legs.filter(l => l.m === 'ride'); let going = !!s.going, st = [], lock = null, vehicle = null;
  draw(j);
  const gaps = legs.map((l, i) => i ? l.st - legs[i - 1].en : 0), firstRide = legs.findIndex(l => l.m === 'ride');
  // shift the walking and riding around live train times
  const settle = () => {
    st.forEach((x, i) => { const l = rides[i]; if (!x || x.state === 'gone') return; l.state = x.state; if (x.st) l.st = x.st; if (x.en) l.en = x.en; l.live = x.state === 'live'; l.delay = x.delay || 0; l.next = x.next || l.next; });
    for (let i = firstRide - 1; i >= 0; i--) { const d = legs[i].en - legs[i].st, g = gaps[i + 1]; legs[i].en = legs[i + 1].st - g; legs[i].st = legs[i].en - d; }
    for (let i = firstRide + 1; firstRide >= 0 && i < legs.length; i++) if (legs[i].m !== 'ride') { const d = legs[i].en - legs[i].st; legs[i].st = legs[i - 1].en + (legs[i - 1].m === 'ride' ? Math.min(gaps[i], 480) : gaps[i]); legs[i].en = legs[i].st + d; }
  };
  const trouble = () => {
    const c = rides.find(l => l.state === 'cancelled'); if (c) return `The ${c.route} at ${clock(c.st)} was cancelled.`;
    for (let i = 1; i < legs.length; i++) if (legs[i].m === 'ride' && legs[i].st > now() && legs[i - 1].en > legs[i].st - 15) return `You may miss the ${legs[i].route} at ${clock(legs[i].st)}.`;
  };
  const replan = () => { const n = { name: 'plan', to: s.to, from: going ? undefined : s.from }; history.replaceState(n, ''); render(n); };
  const current = () => { const t = now(); const i = legs.findIndex(l => l.en > t); return i < 0 ? legs.length : i; };
  const what = (l, i) => {
    if (l.m !== 'ride') {
      const n = legs[i + 1];
      return [h('b', {}, `${l.m === 'bike' ? 'Ride' : 'Walk'} ${n?.m === 'ride' ? `to ${n.from}` : i === legs.length - 1 ? 'to your destination' : ''}`), h('div', { class: 'dim small' }, [`${mins(l.en - l.st) || 1} min`, miles(l.len || 0), l.m === 'bike' && l.up > 8 && `${Math.round(l.up * 3.28 / 10) * 10} ft climb`, l.m === 'bike' && l.lane >= .3 && `${Math.round(l.lane * 100)}% bike lanes`].filter(Boolean).join(' · ')), l.via && h('div', { class: 'dim small' }, 'Via ', l.via)];
    }
    const late = mins(Math.abs(l.delay || 0));
    return [h('div', { class: 'row' }, badge(l), h('b', { class: 'head' }, l.head)), h('div', {}, l.from, ' to ', h('b', {}, l.to)),
      h('div', { class: 'small' }, l.state === 'cancelled' ? h('b', { style: 'color:var(--warn)' }, 'Cancelled') : l.live ? h('span', { class: 'live' }, late < 1 ? 'On time' : l.delay > 0 ? `${late} min late` : `${late} min early`) : h('span', { class: 'dim' }, 'Scheduled'), h('span', { class: 'dim' }, ` · ${mins(l.en - l.st)} min`)),
      l.next?.filter(n => n.t > l.st + 20).length ? h('div', { class: 'also' }, 'Then', l.next.filter(n => n.t > l.st + 20).slice(0, 3).map(n => h('span', { class: n.live && 'live' }, `${n.route} ${clock(n.t)}`))) : null,
      l.stops?.length ? h('details', { 'data-k': i }, h('summary', {}, `${l.stops.length} stops between`), l.stops.map(x => h('p', {}, x))) : null,
      l.alerts?.length ? h('details', { 'data-k': 'a' + i }, h('summary', { style: 'color:var(--warn)' }, `${l.alerts.length} service ${l.alerts.length > 1 ? 'alerts' : 'alert'}`), l.alerts.map(x => h('p', {}, x))) : null];
  };
  const paint = () => {
    const open = new Set([...$('view').querySelectorAll('details[open]')].map(d => d.dataset.k)), cur = current(), end = Math.max(legs.at(-1).en, 0), bad = trouble(), l = legs[cur], c = going ? cur : -1;
    let top;
    if (going) {
      const nx = legs.slice(cur).find(x => x.m === 'ride' && x.st > now());
      top = !l ? h('h1', {}, 'You should be there') : l.m === 'ride' && l.st <= now() ? [h('div', { class: 'dim' }, `Get off at ${l.to} in`), h('div', { class: 'count' }, until(l.en))]
        : nx ? [h('div', { class: 'dim' }, `${nx.route} from ${nx.from} leaves in`), h('div', { class: `count ${nx.live ? 'live' : ''}` }, until(nx.st))] : [h('div', { class: 'dim' }, 'Arrive in'), h('div', { class: 'count' }, until(end))];
    } else top = [h('h1', {}, long(end - legs[0].st)), h('div', { class: 'dim' }, legs[0].st - now() > 60 ? `Leave in ${until(legs[0].st).replace(/^(\d+:.*)$/, 'time for $1')}` : 'Leave now', `, arrive ${clock(end)}`)];
    show(h('div', { class: 'row' }, backBtn(), h('div', { class: 'grow' }, top), h('button', { class: 'go', onclick: () => { going = !going; swapState({ ...s, going }); going ? begin() : stop(); paint(); } }, going ? 'End' : [icon('nav'), 'Go'])),
      bad && h('div', { class: 'note' }, h('span', {}, bad), h('button', { onclick: replan }, 'New route')),
      h('div', { style: 'margin-top:14px' }, legs.map((l, i) => h('div', { class: `leg ${l.m} ${i === c ? 'now' : ''}` }, h('time', {}, clock(l.st).replace(/ [AP]M/i, '')), h('div', { class: 'bar', style: `background:${l.m === 'bike' ? 'var(--bike)' : l.m === 'ride' ? hue(l) : ''}` }), h('div', { class: 'what' }, what(l, i)))),
        h('div', { class: 'leg' }, h('time', {}, clock(end).replace(/ [AP]M/i, '')), h('span', { class: 'dot b', style: 'justify-self:center;margin-top:5px' }), h('b', {}, s.to?.name || 'Destination'))));
    $('view').querySelectorAll('details').forEach(d => { d.open = open.has(d.dataset.k); });
  };
  const load = async () => {
    if (!rides.length) return;
    try { st = (await api('/api/status', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(rides.map(l => ({ trip: l.trip, froms: l.froms, tos: l.tos }))) })).rides; settle(); paint(); bus(); } catch { /* keep the last times */ }
  };
  const bus = () => { vehicle?.remove(); vehicle = null; const i = st.findIndex((x, i) => x?.at && rides[i].en > now()); if (i >= 0 && map) vehicle = new maplibregl.Marker({ element: h('div', { class: 'veh', style: `color:${hue(rides[i])}` }, rides[i].route) }).setLngLat([st[i].at.lon, st[i].at.lat]).addTo(map); };
  const begin = async () => { following = true; snap(1); const p = await locate(true); if (p) map?.easeTo({ center: [p.lon, p.lat], zoom: 15, offset: mid() }); try { lock = await navigator.wakeLock?.request('screen'); } catch { /* low battery */ } };
  const stop = () => { following = false; lock?.release?.(); lock = null; draw(j); };
  const seen = () => { if (!document.hidden) { load(); if (going) begin(); } };
  document.addEventListener('visibilitychange', seen);
  paint(); load(); if (going) begin(); every(20, load); every(5, paint);
  return { leave: () => { document.removeEventListener('visibilitychange', seen); vehicle?.remove(); lock?.release?.(); } };
}

function station(s) {
  snap(1); draw(null);
  const body = h('div', {}, wait('Loading departures…')); let b = null;
  const title = h('h1', { class: 'grow' }, 'Station');
  const paint = () => { if (!b) return; const f = fresh(b); body.replaceChildren(...f.lines.length ? f.lines.map(l => h('div', { class: 'board' }, h('div', { class: 'row' }, badge(l), h('b', {}, l.head)), h('div', { class: 'also', style: 'font-size:16px' }, l.times.map(t => h('span', { class: t.live && 'live' }, until(t.t)))))) : [h('p', { class: 'dim' }, 'No departures in the next two hours.')],
    ...(b.alerts?.length ? [h('h2', {}, 'Service alerts'), ...[...new Set(b.alerts)].map(a => h('p', { class: 'small' }, a))] : [])); };
  const load = async () => { try { const first = !b; b = (await api('/api/station?id=' + encodeURIComponent(s.id))).station; title.textContent = b.name; paint(); if (first) map?.easeTo({ center: [b.lon, b.lat], zoom: Math.max(map.getZoom(), 14.5), offset: mid() }); } catch (e) { if (!b) body.replaceChildren(h('p', {}, e.message)); } };
  show(h('div', { class: 'row' }, backBtn(), title), h('div', { class: 'chips', style: 'margin-bottom:8px' }, h('button', { class: 'chip', onclick: () => b && go({ name: 'plan', to: { name: b.name, lat: b.lat, lon: b.lon } }) }, icon('nav'), 'Directions here')), body);
  load(); every(20, load); every(5, paint);
  return {};
}

startMap(); snap(1);
if (!history.state) history.replaceState({ name: 'home' }, '');
render(history.state);
document.addEventListener('visibilitychange', () => { if (!document.hidden && history.state?.name === 'home') render(history.state); });
if ('serviceWorker' in navigator && location.protocol === 'https:' || location.hostname === 'localhost') navigator.serviceWorker?.register('/sw.js').catch(() => {});
