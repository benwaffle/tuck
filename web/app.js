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
  search: 'M21 21l-4.3-4.3M19 11a8 8 0 1 1-16 0 8 8 0 0 1 16 0', back: 'M15 18l-6-6 6-6', next: 'M9 18l6-6-6-6', close: 'M18 6 6 18M6 6l12 12', swap: 'M7 4v16M3 16l4 4 4-4M17 20V4M21 8l-4-4-4 4',
  locate: 'M2 12h3M19 12h3M12 2v3M12 19v3M19 12a7 7 0 1 1-14 0 7 7 0 0 1 14 0', clock: 'M12 6v6l4 2M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0', sliders: 'M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M2 14h4M10 8h4M18 16h4',
  bike: 'M22 17.5a3.5 3.5 0 1 1-7 0 3.5 3.5 0 0 1 7 0M9 17.5a3.5 3.5 0 1 1-7 0 3.5 3.5 0 0 1 7 0M16 5a1 1 0 1 1-2 0 1 1 0 0 1 2 0M12 17.5V14l-3-3 4-3 2 3h2',
  walk: 'M13 4.5a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0M8 21l3-7-2-2 1-5 3 1 2 3 3 1M13 21l-2-7M10 7l-3 2-1 3', train: 'M8 3h8a4 4 0 0 1 4 4v6a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4V7a4 4 0 0 1 4-4M4 11h16M12 3v8M8 21l-2-3M18 18l2 3M8 14h.01M16 14h.01',
  home: 'M3 10l9-7 9 7v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1zM9 21v-8h6v8', star: 'M12 2.500l2.900 6.100 6.600.900-4.800 4.600 1.200 6.600L12 17.500l-5.900 3.200 1.200-6.600L2.500 9.500l6.600-.900z', plus: 'M12 5v14M5 12h14', edit: 'M12 20h9M16.500 3.500a2.100 2.100 0 0 1 3 3L7 19l-4 1 1-4z', ferry: 'M12 3v5M5 13V8h14v5M3 13l9-3 9 3-2 6H5zM2 21c2 0 2-1 5-1s3 1 5 1 2-1 5-1 3 1 5 1', bus: 'M6 3h12a2 2 0 0 1 2 2v12H4V5a2 2 0 0 1 2-2M4 11h16M7 17v3M17 17v3M8 14h.01M16 14h.01', pin: 'M20 10c0 6-8 12-8 12s-8-6-8-12a8 8 0 0 1 16 0M15 10a3 3 0 1 1-6 0 3 3 0 0 1 6 0',
  up: 'M3 19l6-9 4 5 3-4 5 8z', lane: 'M6 21 9 3M18 21 15 3M12 4v3M12 11v3M12 18v3',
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
const until = t => { const m = Math.floor((t - now()) / 60); return m < 1 ? 'now' : m < 60 ? `${m} min` : m > 240 && day(t) !== day(now()) ? `${day(t)} ${clock(t)}` : clock(t); };
const day = t => new Date(t * 1000).toLocaleDateString([], { weekday: 'short', ...tz });
const rideMins = m => Math.max(1, Math.round(m * 1.3 / 4.3 / 60)); // streets are about 1.3 times the straight line
const metres = (a, b) => { const k = Math.cos(a.lat * Math.PI / 180); return Math.hypot(a.lat - b.lat, (a.lon - b.lon) * k) * 111320; };
const miles = m => m < 160 ? `${Math.round(m * 3.28 / 50) * 50 || 50} ft` : `${(m / 1609).toFixed(1)} mi`;
const HUE = { subway: '#4b5563', path: '#d93a30', rail: '#0f5fa6', lightrail: '#0d7d6c', ferry: '#0b6f8a', bus: '#1c4fa0' };
const hue = l => { const c = (l.color || '').toLowerCase(); return /^[0-9a-f]{6}$/.test(c) && !['000000', 'ffffff'].includes(c) ? '#' + c : HUE[l.kind] || '#4b5563'; };
const onHue = c => { const n = parseInt(c.slice(1), 16); return ((n >> 16) * 299 + (n >> 8 & 255) * 587 + (n & 255) * 114) / 1000 > 150 ? '#15181b' : '#fff'; };
const badge = l => h('span', { class: `badge ${l.kind} ${l.kind === 'subway' && l.route.length < 3 ? 'round' : ''}`, style: `background:${hue(l)};color:${onHue(hue(l))}` }, l.route);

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
  setTimeout(() => document.querySelector('.maplibregl-ctrl-attrib')?.classList.remove('maplibregl-compact-show'), 5000);
  dark.addEventListener('change', () => map.setStyle(style()));
  map.on('contextmenu', e => drop(e.lngLat));
  let hold; // press and hold
  map.on('touchstart', e => { clearTimeout(hold); if (e.points.length === 1) hold = setTimeout(() => drop(e.lngLat), 600); });
  for (const n of ['touchend', 'touchcancel', 'touchmove', 'movestart']) map.on(n, () => clearTimeout(hold));
  map.on('styleimagemissing', e => { if (e.id[0] === '{') map.addImage(e.id, sign(JSON.parse(e.id)), { pixelRatio: 3 }); });
  // the closest stop within a fingertip, or a few pixels of a mouse
  const stopAt = (p, r) => map.getLayer('stations') && map.queryRenderedFeatures([[p.x - r, p.y - r], [p.x + r, p.y + r]], { layers: ['picked', 'stations', 'buses', 'changes', 'mids'] }).filter(f => f.properties.id)
    .sort((a, b) => far(a, p) - far(b, p))[0]?.properties.id;
  const far = (f, p) => { const q = map.project(f.geometry.coordinates), o = f.properties.off || [0, 0]; return Math.hypot(q.x - p.x, q.y - p.y + (typeof o === 'string' ? JSON.parse(o) : o)[1] * Math.min(1, Math.max(0, (17 - map.getZoom()) / 3))); };
  map.on('click', e => { const id = stopAt(e.point, matchMedia('(pointer: coarse)').matches ? 10 : 2); if (id) openStation(id); });
  map.on('mousemove', e => { map.getCanvas().style.cursor = stopAt(e.point, 2) ? 'pointer' : ''; });
}
const fc = f => ({ type: 'FeatureCollection', features: f });
let changes = [], stationDots = [], picked = []; // picked: the stop whose departures are open
function layers() {
  if (map.getSource('trip')) return;
  map.addSource('trip', { type: 'geojson', data: fc(drawn) });
  const at = { 'icon-image': ['get', 'icon'], 'icon-size': ['interpolate', ['linear'], ['zoom'], 11, .6, 14, .85, 16, 1.1] };
  map.addSource('picked', { type: 'geojson', data: fc(picked) });
  map.addSource('stations', { type: 'geojson', data: fc(stationDots) });
  const edge = dark.matches ? '#16191d' : '#fff', round = { 'line-cap': 'round', 'line-join': 'round' };
  // buses give way to trains and to each other until there is room
  map.addLayer({ id: 'buses', type: 'symbol', source: 'stations', filter: ['==', ['get', 'kind'], 'bus'], layout: { ...at, 'icon-padding': 0 } });
  map.addLayer({ id: 'stations', type: 'symbol', source: 'stations', filter: ['!=', ['get', 'kind'], 'bus'], layout: { ...at, 'icon-offset': ['interpolate', ['linear'], ['zoom'], 14, ['array', 'number', 2, ['get', 'off']], 17, ['literal', [0, 0]]], 'icon-allow-overlap': true } });
  map.addLayer({ id: 'case', type: 'line', source: 'trip', filter: ['!=', ['get', 'm'], 'walk'], layout: round, paint: { 'line-color': edge, 'line-width': 10 } });
  map.addLayer({ id: 'line', type: 'line', source: 'trip', filter: ['!=', ['get', 'm'], 'walk'], layout: round, paint: { 'line-color': ['get', 'c'], 'line-width': 6 } });
  map.addLayer({ id: 'picked', type: 'symbol', source: 'picked', layout: { 'icon-image': ['get', 'icon'], 'icon-allow-overlap': true } });
  const ink = dark.matches ? '#f2f2ef' : '#15181b';
  map.addLayer({ id: 'walk', type: 'line', source: 'trip', filter: ['==', ['get', 'm'], 'walk'], layout: round, paint: { 'line-color': dark.matches ? '#b9c0c8' : '#5a626b', 'line-width': 5, 'line-dasharray': [0.1, 2] } });
  map.addSource('changes', { type: 'geojson', data: fc(changes) });
  map.addLayer({ id: 'changes', type: 'circle', source: 'changes', filter: ['!', ['has', 'mid']], paint: { 'circle-radius': ['case', ['get', 'big'], 6, 3.5], 'circle-color': '#fff', 'circle-stroke-color': '#15181b', 'circle-stroke-width': ['case', ['get', 'big'], 3, 1.5] } });
  // names point inward, away from the edges of the map
  for (const east of [false, true]) map.addLayer({ id: east ? 'names-e' : 'names', type: 'symbol', source: 'changes', filter: ['all', ['!', ['has', 'mid']], ['==', ['get', 'east'], east]], layout: { 'text-field': ['get', 'name'], 'text-font': ['Noto Sans Bold'], 'text-size': 14, 'text-max-width': 9, 'text-variable-anchor': east ? ['right', 'top-right', 'bottom-right', 'top', 'bottom', 'left'] : ['left', 'top-left', 'bottom-left', 'top', 'bottom', 'right'], 'text-radial-offset': .9, 'text-justify': 'auto', 'text-overlap': 'always', 'text-padding': 3 }, paint: { 'text-color': ink, 'text-halo-color': edge, 'text-halo-width': 2.5 } });
  map.addLayer({ id: 'mids', type: 'circle', source: 'changes', minzoom: 11.5, filter: ['has', 'mid'], paint: { 'circle-radius': ['interpolate', ['linear'], ['zoom'], 11.5, 2, 14, 3.5], 'circle-color': '#fff', 'circle-stroke-color': '#15181b', 'circle-stroke-width': 1.5 } }, 'changes');
  map.addLayer({ id: 'names-mid', type: 'symbol', source: 'changes', minzoom: 12.5, filter: ['has', 'mid'], layout: { 'text-field': ['get', 'name'], 'text-font': ['Noto Sans Regular'], 'text-size': 12.5, 'text-max-width': 9, 'text-variable-anchor': ['left', 'right', 'top', 'bottom'], 'text-radial-offset': .7, 'text-justify': 'auto' }, paint: { 'text-color': ink, 'text-halo-color': edge, 'text-halo-width': 2 } }, 'names');
  const ls = map.getStyle().layers.filter(l => !['case', 'line', 'walk'].includes(l.id)), under = ls[ls.findLastIndex(l => ['line', 'fill', 'fill-extrusion'].includes(l.type)) + 1]?.id; // over the streets, under the names
  map.addSource('subway', { type: 'geojson', data: fc(subway) });
  const wide = ['interpolate', ['linear'], ['zoom'], 10, 1.4, 13, 2.6, 16, 5], step = k => ['interpolate', ['linear'], ['zoom'], 10, ['*', ['get', 'off'], 1.4 * k], 13, ['*', ['get', 'off'], 2.6 * k], 16, ['*', ['get', 'off'], 5 * k]];
  map.addLayer({ id: 'subway', type: 'line', source: 'subway', layout: round, paint: { 'line-color': ['get', 'c'], 'line-width': wide, 'line-offset': step(1.15), 'line-opacity': dark.matches ? .75 : .8 } }, under);
  others();
}
let subway = []; // every line, for when no trip is showing
async function loadLines() {
  try { subway = (await api('/api/lines')).map(l => ({ type: 'Feature', properties: { c: hue({ ...l, kind: 'subway' }), off: l.off }, geometry: { type: 'LineString', coordinates: lonlat(l.g) } })); map?.getSource('subway')?.setData(fc(subway)); } catch { setTimeout(loadLines, 30000); }
}
// While a trip is on the map, the stops around the rider only get in its way.
const others = () => ['subway', 'buses', 'stations'].forEach(l => map.getLayer(l) && map.setLayoutProperty(l, 'visibility', drawn.length ? 'none' : 'visible'));
// Where the rider gets on, changes and gets off. Getting off and on again at one station is one point.
function stopsOf(j) {
  const out = [];
  for (const l of j.legs) if (l.m === 'ride') for (const [name, p] of [[l.from, lonlat(l.g)[0]], [l.to, lonlat(l.g).at(-1)]]) {
    const o = out.at(-1), close = o && metres({ lon: o.p[0], lat: o.p[1] }, { lon: p[0], lat: p[1] }) < 250;
    if (!(close && o.name === name)) out.push({ name, p });
  }
  // a name goes on the side away from the start or destination pin beside it, else towards the middle
  const all = j.legs.flatMap(l => lonlat(l.g)), xs = all.map(p => p[0]), lo = Math.min(...xs), span = Math.max(...xs) - lo || 1;
  const left = (x, i) => { const f = (x.p[0] - lo) / span, pin = i === out.length - 1 ? all.at(-1) : i === 0 ? all[0] : null; return pin && f > .1 && f < .9 ? pin[0] > x.p[0] : f > .5; };
  return out.map((x, i) => ({ type: 'Feature', properties: { name: x.name, big: true, east: left(x, i) }, geometry: { type: 'Point', coordinates: x.p } }));
}
const lonlat = g => { const o = []; for (let i = 0; i < g.length; i += 2) o.push([g[i + 1], g[i]]); return o; };
const bikeHue = () => dark.matches ? '#ff7a40' : '#d13b00';
function pad() { return innerWidth >= 800 ? { top: 50, bottom: 50, left: 450, right: 60 } : { top: 60, left: 50, right: 90, bottom: Math.min(innerHeight * .62, innerHeight - sheetY + 30) }; }
const mid = () => { const p = pad(); return [(p.left - p.right) / 2, (p.top - p.bottom) / 2]; };
function draw(j, fit = true) {
  if (!map) return;
  marks.forEach(m => m.remove()); marks = [];
  drawn = j ? j.legs.map(l => ({ type: 'Feature', properties: { m: l.m, c: l.m === 'bike' ? bikeHue() : hue(l) }, geometry: { type: 'LineString', coordinates: lonlat(l.g) } })) : [];
  changes = j ? [...j.legs.flatMap(l => (l.stops || []).filter(x => x.lat).map(x => ({ type: 'Feature', properties: { id: x.id, name: x.name, mid: true, east: false }, geometry: { type: 'Point', coordinates: [x.lon, x.lat] } }))), ...stopsOf(j)] : [];
  map.getSource('trip')?.setData(fc(drawn)); map.getSource('changes')?.setData(fc(changes)); others();
  if (!j) return;
  const all = j.legs.flatMap(l => lonlat(l.g));
  marks.push(new maplibregl.Marker({ element: h('div', { class: 'pin' }) }).setLngLat(all[0]).addTo(map), new maplibregl.Marker({ element: h('div', { class: 'pin b' }) }).setLngLat(all.at(-1)).addTo(map));
  if (fit) { const b = new maplibregl.LngLatBounds(all[0], all[0]); all.forEach(p => b.extend(p)); map.fitBounds(b, { padding: pad(), maxZoom: 16, duration: 500 }); }
}
// The sign for a stop on the map: subway bullets, or a symbol for the kind of stop. Its picture is made
// when the map first asks for it. A named sign is the selected stop's.
const stopDot = (s, name) => {
  const runs = [...new Map(s.lines.map(l => [l.route, hue(l)]))].sort((a, b) => a[0].localeCompare(b[0]));
  const icon = { kind: s.kind, runs: s.kind === 'subway' ? runs : s.kind === 'path' ? [['PATH', hue(s.lines[0] || s)]] : [['', runs[0]?.[1] || hue(s)]], name, dir: s.dir && !name ? Math.round(s.dir / 45) % 8 + 1 : undefined };
  return { type: 'Feature', properties: { id: s.id, kind: s.kind, off: [0, 0], icon: JSON.stringify(icon) }, geometry: { type: 'Point', coordinates: [s.lon, s.lat] } };
};
function sign({ kind, runs, name, dir }) {
  const c = document.createElement('canvas'), g = c.getContext('2d', { willReadFrequently: true }), R = 3, D = 20, font = (n, w = 700) => `${w} ${n}px system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`;
  g.font = font(12); const wide = runs.map(([t]) => t.length > 2 ? Math.ceil(g.measureText(t).width) + 12 : D);
  const edge = name ? 8 : dir ? 11 : 2, gap = name ? 3 : 1;
  g.font = font(14); let label = name || ''; while (g.measureText(label).width > 250) label = label.replace(/.…?$/u, '…');
  const signs = wide.reduce((a, b) => a + b + gap, -gap), W = Math.ceil(signs + 2 * edge + (name ? g.measureText(label).width + 11 : 0)), H = D + 2 * edge;
  c.width = W * R; c.height = H * R; g.scale(R, R); g.font = font(14); g.textBaseline = 'middle';
  const box = (x, y, w, h, r, fill) => { g.beginPath(); g.roundRect(x, y, w, h, r); g.fillStyle = fill; g.fill(); };
  if (name) { box(0, 0, W, H, H / 2, '#16191d'); box(3, 3, W - 6, H - 6, H / 2 - 3, '#fff'); g.fillStyle = '#16191d'; g.textAlign = 'left'; g.fillText(label, edge + signs + 6, H / 2 + .5); }
  if (dir) { // an arrow the way its buses go
    const a = (dir - 1) * Math.PI / 4, far = dir % 2 ? 11 : 13.5;
    g.save(); g.translate(W / 2, H / 2); g.rotate(a); g.beginPath(); g.moveTo(-6.5, -far + 1); g.lineTo(0, -far - 6.5); g.lineTo(6.5, -far + 1); g.closePath();
    g.lineJoin = 'round'; g.lineWidth = 3; g.strokeStyle = '#fff'; g.stroke(); g.fillStyle = runs[0][1]; g.fill(); g.restore();
  }
  let x = edge; const round = kind === 'subway' ? D / 2 : 6;
  if (!name) runs.forEach((_, i) => { box(x - 2, edge - 2, wide[i] + 4, D + 4, round + 2, '#fff'); x += wide[i] + gap; });
  x = edge; g.textAlign = 'center';
  runs.forEach(([t, col], i) => {
    box(x, edge, wide[i], D, round, col);
    if (t) { g.fillStyle = onHue(col); g.font = font(t.length > 1 ? 11 : 13.5); g.fillText(t, x + wide[i] / 2, H / 2 + .7); }
    else { g.save(); g.translate(x + 3.4, edge + 3.4); g.scale(.55, .55); g.strokeStyle = onHue(col); g.lineWidth = 2.6; g.lineCap = g.lineJoin = 'round'; g.stroke(new Path2D(paths[{ bus: 'bus', ferry: 'ferry' }[kind] || 'train'])); g.restore(); }
    x += wide[i] + gap;
  });
  return g.getImageData(0, 0, c.width, c.height);
}
let near = []; // the stops on the map
function showStations(list) {
  near = list; stationDots = list.map(s => stopDot(s));
  // Stations of one complex would cover each other: move their signs apart, in pixels at zoom 14.
  const k = 78271.5 * Math.cos(NYC[1] * Math.PI / 180) / 2 ** 14, put = [];
  list.forEach((s, i) => {
    if (s.kind === 'bus') return;
    const n = s.kind === 'subway' ? new Set(s.lines.map(l => l.route)).size : s.kind === 'path' ? 2.2 : 1, x = s.lon * 111320 * Math.cos(NYC[1] * Math.PI / 180) / k / .85, y = -s.lat * 111320 / k / .85, w = n * 21 + 3;
    let dy = 0; const hit = d => put.some(o => Math.abs(o.x - x) < (o.w + w) / 2 && Math.abs(o.y - y - d) < 24);
    for (let t = 1; hit(dy) && t < 24; t++) dy = (t % 2 ? 1 : -1) * Math.ceil(t / 2) * 6;
    put.push({ x, y: y + dy, w }); stationDots[i].properties.off = [0, dy];
  });
  map?.getSource('stations')?.setData(fc(stationDots));
}
function pick(s) {
  picked = s ? [stopDot(s, s.name)] : [];
  map?.getSource('picked')?.setData(fc(picked));
}
// One stop is open at a time: another takes its place, and Back leads home.
function openStation(id) {
  const s = screen();
  if (s.name !== 'station') go({ name: 'station', id, over: s.name });
  else if (s.id !== id) { const n = { ...s, id }; swapState(n); render(n); }
}
async function drop(p) {
  navigator.vibrate?.(15);
  const to = { name: 'Dropped pin', lat: +p.lat.toFixed(5), lon: +p.lng.toFixed(5) };
  try { const w = await api(`/api/where?at=${to.lat},${to.lon}`); if (w.name) Object.assign(to, { name: w.name, sub: w.sub }); } catch { /* the pin will do */ }
  go({ name: 'plan', to });
}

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
  const sheet = $('sheet'), v = $('view'), wide = () => innerWidth >= 800;
  const nearest = y => stops().reduce((b, a, k, all) => Math.abs(a - y) < Math.abs(all[b] - y) ? k : b, 0);
  let s = null;
  const start = (x, y, grip) => { s = { x, y, at: sheetY, t: Date.now(), last: y, on: grip }; };
  const move = y => { s.last = y; const [a, , b] = stops(); sheet.classList.add('drag'); setSheet(Math.max(a, Math.min(b, s.at + y - s.y))); };
  const end = () => {
    if (!s) return;
    sheet.classList.remove('drag');
    if (s.on) {
      const d = s.last - s.y, from = nearest(s.at); let i = nearest(sheetY);
      if (s.on === 'grip' && Math.abs(d) < 6) i = from === 0 ? 1 : 0;
      else if (Date.now() - s.t < 300 && i === from && Math.abs(d) > 20) i = Math.max(0, Math.min(2, from + Math.sign(d)));
      snap(i);
    }
    s = null;
  };
  const g = $('grip');
  g.onpointerdown = e => { if (!wide()) { start(e.clientX, e.clientY, 'grip'); g.setPointerCapture(e.pointerId); } };
  g.onpointermove = e => { if (s) move(e.clientY); };
  g.onpointerup = g.onpointercancel = end;
  // Pulling the content moves the sheet until it is fully open; after that it scrolls, and pulling down from the top closes it.
  v.addEventListener('touchstart', e => { if (!wide() && e.touches.length === 1 && !e.target.closest('input')) start(e.touches[0].clientX, e.touches[0].clientY, null); }, { passive: true });
  v.addEventListener('touchmove', e => {
    if (!s) return;
    const { clientX: x, clientY: y } = e.touches[0], dx = x - s.x, dy = y - s.y;
    if (!s.on) {
      if (Math.hypot(dx, dy) < 8) return;
      if (Math.abs(dx) > Math.abs(dy) || nearest(s.at) === 0 && (dy < 0 || v.scrollTop > 0)) { s = null; return; }
      s.on = 'content'; s.y = y;
    }
    if (e.cancelable) e.preventDefault();
    move(y);
  }, { passive: false });
  v.addEventListener('touchend', end); v.addEventListener('touchcancel', end);
  addEventListener('resize', () => { if (!s && document.activeElement?.tagName !== 'INPUT') snap(1); });
}

// ---- preferences
const DEF = { maxbike: 40, pace: '1', without: [] }, FOLD = 60; // seconds to fold or unfold
let pref = { ...DEF, ...store.get('prefs', {}) };
const link = (href, t) => h('a', { href, target: '_blank', rel: 'noopener' }, t);
function openPrefs() {
  const d = $('prefs'), p = structuredClone(pref);
  const out = h('b', { class: 'end' }, `${p.maxbike} min`);
  const kinds = [['subway', 'Subway'], ['bus', 'Local and select buses'], ['express', 'Express buses'], ['path', 'PATH'], ['rail', 'LIRR, Metro-North and NJ Transit trains'], ['lightrail', 'Light rail'], ['ferry', 'Ferries']];
  d.replaceChildren(h('form', { method: 'dialog', onsubmit: () => { pref = p; store.set('prefs', p); view?.replan?.(); } },
    h('h1', {}, 'Trip options'), h('h2', {}, 'Riding'),
    h('label', { class: 'v' }, 'Longest single ride', out, h('input', { type: 'range', min: 5, max: 90, step: 5, value: p.maxbike, oninput: e => { p.maxbike = +e.target.value; out.textContent = `${p.maxbike} min`; } })),
    h('label', {}, 'Riding pace', h('select', { onchange: e => p.pace = e.target.value }, [['1.25', 'Relaxed, 8 mph'], ['1', 'Normal, 10 mph'], ['0.8', 'Quick, 12.5 mph']].map(([v, t]) => h('option', { value: v, selected: v === p.pace }, t)))),
    h('h2', {}, 'Include'), kinds.map(([k, t]) => h('label', {}, t, h('input', { type: 'checkbox', checked: !p.without.includes(k), onchange: e => p.without = e.target.checked ? p.without.filter(x => x !== k) : [...p.without, k] }))),
    h('button', { class: 'go wide' }, 'Done'),
    h('p', { class: 'credits' }, link('https://github.com/benwaffle/tuck', 'Tuck on GitHub'), '. Streets and places © ', link('https://www.openstreetmap.org/copyright', 'OpenStreetMap'), ' contributors. Map by ', link('https://openfreemap.org', 'OpenFreeMap'), ', ', link('https://openmaptiles.org', 'OpenMapTiles'), ' and ', link('https://maplibre.org', 'MapLibre'), '. Hills from NASA. Icons by ', link('https://lucide.dev', 'Lucide'), '. Schedules and live times from the transit agencies, some by way of the ', link('https://mobilitydatabase.org', 'Mobility Database'), '. Not affiliated with any of them.')));
  d.onclick = e => { if (e.target === d) d.close(); };
  d.showModal();
}

// ---- views
let view = null, timers = [];
const every = (s, f) => timers.push(setInterval(() => { if (!document.hidden) f(); }, s * 1000));
const show = (...k) => $('view').replaceChildren(...k.flat(9).filter(x => x != null && x !== false));
// The address says what is on screen, so a refresh, Back and a shared link all lead to the same thing.
// "Your location" is left out of it: whoever opens the link starts from where they are.
const putPlace = p => p && !p.here ? [p.lat, p.lon, p.sub ? `${p.name}~${p.sub}` : p.name].join(',') : null;
const getPlace = t => { const m = /^(-?[\d.]+),(-?[\d.]+)(?:,(.*))?$/s.exec(t || ''); if (!m) return undefined; const [name, sub] = (m[3] || 'Chosen spot').split('~'); return { name, sub, lat: +m[1], lon: +m[2] }; };
const tripName = j => [j.leave, ...j.legs.filter(l => l.m === 'ride').map(l => l.trip)].join('~');
function address(s) {
  const q = { from: putPlace(s.from), to: putPlace(s.to), time: s.time || null, by: s.time && s.by === 'arr' ? 'arr' : null }, l = s.leg;
  const p = s.name === 'station' ? { stop: s.id } : s.name === 'run' ? { ride: s.trip, at: s.at, t: s.t }
    : s.name === 'search' ? { find: s.save ? 'save' : s.field, as: s.save === true ? null : s.save, ...q } : s.name === 'plan' ? q
      : s.name === 'trip' ? { ...q, trip: s.trip, go: s.going ? 1 : null } : s.name === 'upcoming' ? { on: l.froms, off: l.tos, t: l.st, line: l.route, kind: l.kind, onname: l.from, offname: l.to } : {};
  const u = new URLSearchParams(Object.entries(p).filter(([, v]) => v != null)).toString().replace(/%2C/g, ',').replace(/%3A/g, ':').replace(/%2F/g, '/').replace(/%7C/g, '|');
  return u ? '/?' + u : '/';
}
function screen() {
  const u = new URLSearchParams(location.search), g = k => u.get(k) ?? undefined, over = history.state?.over;
  const q = { from: getPlace(g('from')), to: getPlace(g('to')), time: +g('time') || 0, by: g('by') || 'dep' };
  if (g('stop')) return { name: 'station', id: g('stop'), over };
  if (g('ride')) return { name: 'run', trip: g('ride'), at: g('at'), t: +g('t') || 0 };
  if (g('find')) return g('find') === 'save' ? { name: 'search', save: g('as') || true } : { name: 'search', field: g('find') === 'from' ? 'from' : 'to', ...q };
  if (g('on') && g('off')) return { name: 'upcoming', leg: { froms: g('on'), tos: g('off'), st: +g('t') || 0, route: g('line') || '', kind: g('kind') || 'bus', from: g('onname') || 'Departures', to: g('offname') || '' } };
  if (g('trip')) return { name: 'trip', trip: g('trip'), going: !!g('go'), ...q };
  return q.from || q.to ? { name: 'plan', ...q } : { name: 'home' };
}
// A trip under way is no longer among the plans, so the last few opened are kept on this device.
const keepTrip = j => { const id = tripName(j); store.set('trips', [{ id, j }, ...store.get('trips', []).filter(x => x.id !== id)].slice(0, 4)); return id; };
function render(s) {
  view?.leave?.(); timers.forEach(clearInterval); timers = []; following = false;
  $('view').scrollTop = 0;
  view = ({ home, search, plan, trip, station, upcoming, run })[s.name](s) || {};
}
function go(s) { history.pushState({ over: s.over, inside: true }, '', address(s)); render(s); }
function swapState(s) { history.replaceState({ ...history.state, over: s.over }, '', address(s)); }
addEventListener('popstate', () => render(screen()));
const back = () => {
  const s = screen();
  if (s.name === 'station' ? s.over === 'home' : history.state?.inside) history.back();
  else { swapState({ name: 'home' }); render({ name: 'home' }); }
};
const backBtn = () => h('button', { class: 'icon', 'aria-label': 'Back', onclick: back, style: 'margin-inline-start:-12px' }, icon('back'));

// Places the rider named, in their own order. Older versions kept only home and work.
const saved = () => store.get('places', null) ?? Object.values(store.get('saved', {}));
const savedAs = p => p && !p.here && saved().find(x => metres(x, p) < 25);
const placeIcon = p => ({ home: 'home', work: 'work' })[p.name.toLowerCase()] || 'star';
function keep(p, name, old) {
  const l = saved(), at = old ? l.findIndex(x => x.name === old.name) : -1, n = { name, sub: p.sub && p.sub !== name ? p.sub : p.name !== name ? p.name : '', lat: p.lat, lon: p.lon };
  if (at >= 0) l[at] = n; else l.push(n);
  store.set('places', l.filter((x, i) => x.name !== name || i === (at >= 0 ? at : l.length - 1)));
}
function editPlace(p, done) {
  const d = $('prefs'), old = savedAs(p), have = saved().map(x => x.name.toLowerCase());
  const input = h('input', { class: 'q', value: old ? old.name : p.name, maxlength: 40, 'aria-label': 'Name', enterkeyhint: 'done' });
  const finish = t => { d.close(); toast(t); done?.(); };
  d.replaceChildren(h('form', { method: 'dialog', onsubmit: e => { e.preventDefault(); const n = input.value.trim(); if (!n) return input.focus(); keep(p, n, old); finish(`Saved ${n}`); } },
    h('h1', { style: 'margin-bottom:4px' }, old ? 'Edit place' : 'Save place'), h('p', { class: 'dim small', style: 'margin:0 0 14px' }, old ? old.sub : [p.name, p.sub].filter(Boolean).join(', ')), input,
    h('div', { class: 'chips' }, ['Home', 'Work', 'Gym', 'School'].filter(n => !have.includes(n.toLowerCase())).map(n => h('button', { type: 'button', class: 'chip', onclick: () => { input.value = n; } }, n))),
    h('button', { class: 'go wide' }, 'Save'),
    old && h('button', { type: 'button', class: 'chip wide', style: 'justify-content:center;color:var(--warn)', onclick: () => { store.set('places', saved().filter(x => x.name !== old.name)); finish(`Removed ${old.name}`); } }, 'Remove')));
  d.onclick = e => { if (e.target === d) d.close(); };
  d.showModal(); input.select();
}
const starBtn = (p, done) => { const on = savedAs(p); return h('button', { class: `icon star ${on ? 'on' : ''}`, 'aria-label': on ? `Edit ${on.name}` : `Save ${p.name}`, onclick: () => editPlace(p, done) }, icon('star')); };
function remember(p) { if (p.here) return; store.set('recent', [p, ...store.get('recent', []).filter(x => x.name !== p.name || x.sub !== p.sub)].slice(0, 12)); }

// reach: seconds to ride there and fold. Departures before that are greyed out.
function times(l, reach = 0) {
  const t = l.times, i = t.findIndex(x => x.t - now() > reach), at = i < 0 ? 0 : i;
  const txt = x => x.t - now() > 4 * 3600 ? until(x.t) : until(x.t).replace(/ [AP]M$/, '');
  return h('span', { class: 'times' }, t.slice(0, at).map(x => h('s', {}, txt(x).replace(' min', 'm'))), h('b', { class: i >= 0 && t[at].live && 'live' }, txt(t[at])), t.slice(at + 1, 3).map(x => h('span', { class: 'dim small' }, txt(x).replace(' min', 'm'))));
}
// "New York via River Road (156R)": where it goes, then how
function dest(l) {
  const m = /^(.*?)( via .*?)?( \(\w*\d[A-Z]{1,2}\))?$/.exec(l.head), bus = l.kind === 'bus' || l.kind === 'express';
  return [`${bus ? 'To ' : ''}${m[1]}`, [m[3]?.slice(2, -1), m[2]?.trim()].filter(Boolean).join(' ')];
}
const headOf = (l, ...more) => { const [to, how] = dest(l), s = [how, ...more].filter(Boolean); return h('span', { class: 'head' }, to, s.length ? h('small', {}, s.map((x, i) => [i ? ' · ' : '', x])) : null); };
const bound = d => d ? ['North', 'East', 'South', 'West'][Math.round(d / 90) % 4] + 'bound' : '';
// the way a bus leaves the stop where the ride starts
function boundOf(l) {
  if (l.kind !== 'bus' && l.kind !== 'express') return '';
  const g = lonlat(l.g), [x, y] = g[0], p = g.find(([a, b]) => metres({ lon: x, lat: y }, { lon: a, lat: b }) > 80);
  return p ? bound((Math.atan2((p[0] - x) * Math.cos(y * Math.PI / 180), p[1] - y) * 180 / Math.PI + 359) % 360 + 1) : '';
}
const lineRow = (l, reach, under) => h('div', { class: 'dep' }, badge(l), headOf(l, l.by, under), times(l, reach));
const fresh = b => ({ ...b, lines: b.lines.map(l => ({ ...l, times: l.times.filter(t => t.t > now() - 20) })).filter(l => l.times.length) });

function home() {
  draw(null); snap(1);
  const boards = h('div', {}, skeleton(4, 'Finding stops near you')), chips = h('div', { class: 'chips' });
  let data = null, at = null, more = false;
  const reach = b => rideMins(b.dist) * 60 + FOLD;
  const paint = () => {
    if (!data) return;
    const l = data.filter(b => !b.quiet).map(fresh).filter(b => b.lines.length), rail = l.filter(b => b.kind !== 'bus'), seen = new Set(), bus = [];
    // a bus route once in each direction, at its closest stop
    for (const b of l.filter(b => b.kind === 'bus')) for (const x of b.lines) { const k = x.route + x.head; if (!seen.has(k)) { seen.add(k); bus.push([b, x]); } }
    const open = b => () => openStation(b.id), n = more ? 9 : 3;
    boards.replaceChildren(...[
      rail.length && h('h2', {}, 'Trains and ferries'),
      rail.slice(0, n).map(b => h('button', { class: 'board', onclick: open(b) }, h('div', { class: 'row' }, h('h3', { class: 'head' }, b.name), h('span', { class: 'away' }, icon('bike'), `${rideMins(b.dist)} min`), icon('next')),
        [...b.lines].sort((x, y) => x.route.localeCompare(y.route) || x.times[0].t - y.times[0].t).slice(0, 6).map(x => lineRow(x, reach(b))))),
      rail.length > 3 && h('button', { class: 'chip', style: 'margin-top:12px', onclick: () => { more = !more; paint(); } }, more ? 'Fewer stations' : `${rail.length - 3} more stations`),
      bus.length && h('h2', {}, 'Buses'),
      bus.slice(0, 12).map(([b, x]) => h('button', { class: 'board bus', onclick: open(b) }, h('div', { class: 'row' }, lineRow(x, 0, [b.name, bound(b.dir).toLowerCase()].filter(Boolean).join(', ')), icon('next')))),
      !l.length && h('p', { class: 'dim' }, 'No departures near here in the next two hours.')].flat().filter(Boolean));
  };
  const load = async () => {
    const p = me || at; if (!p) return;
    try { data = (await api(`/api/nearby?at=${p.lat},${p.lon}`)).stations; showStations(data); paint(); } catch (e) { if (!data) boards.replaceChildren(h('p', { class: 'dim' }, e.message), h('button', { class: 'chip', onclick: load }, 'Try again')); }
  };
  const drawChips = () => {
    const s = saved(), has = n => s.some(p => p.name.toLowerCase() === n), to = p => () => go({ name: 'plan', to: p });
    chips.replaceChildren(...[s.map(p => h('button', { class: 'chip', onclick: to(p) }, icon(placeIcon(p)), p.name)),
      !has('home') && h('button', { class: 'chip', onclick: () => go({ name: 'search', save: 'Home' }) }, icon('home'), 'Set home'), !has('work') && h('button', { class: 'chip', onclick: () => go({ name: 'search', save: 'Work' }) }, icon('work'), 'Set work'),
      h('button', { class: 'chip', onclick: () => go({ name: 'search', save: true }) }, icon('plus'), 'Add place')].flat().filter(Boolean));
  };
  drawChips();
  const last = store.get('recent', []).filter(p => !savedAs(p))[0];
  show(h('button', { class: 'where', onclick: () => go({ name: 'search', field: 'to' }) }, icon('search'), 'Where to?'), chips,
    last && h('button', { class: 'item', style: 'margin-top:6px', onclick: () => go({ name: 'plan', to: last }) }, icon('clock'), h('span', { class: 'grow' }, h('b', {}, last.name), last.sub && h('span', { class: 'dim small' }, last.sub)), icon('next')), boards);
  let first = true;
  const center = () => { if (first && me && map) { first = false; map.easeTo({ center: [me.lon, me.lat], zoom: 14, offset: mid() }); } };
  locate(false).then(p => { if (!p) { const c = map?.getCenter(); at = { lat: c?.lat ?? NYC[1], lon: c?.lng ?? NYC[0] }; } else center(); load(); });
  every(30, load); every(5, paint);
  return {};
}

function search(s) {
  snap(0);
  const list = h('div', {}), input = h('input', { class: 'q', type: 'search', placeholder: s.save ? (s.save === true ? 'Find a place to save' : `Address for ${s.save.toLowerCase()}`) : s.field === 'from' ? 'Where from?' : 'Where to?', autocomplete: 'off', autocapitalize: 'off', spellcheck: 'false', enterkeyhint: 'search', 'aria-label': 'Search for a place' });
  const pick = p => {
    if (s.save === true) return editPlace(p, () => history.back());
    if (s.save) { keep(p, s.save); toast(`Saved ${s.save}`); return history.back(); }
    if (!savedAs(p)) remember(p);
    const n = { name: 'plan', from: s.from, to: s.to, time: s.time, by: s.by, [s.field]: p }; if (p.here) delete n[s.field];
    swapState(n); render(n);
  };
  const row = (p, i, star = true) => h('div', { class: 'item' }, h('button', { class: 'main', onclick: () => pick(p) }, icon(i), h('span', { class: 'grow' }, h('b', {}, p.name), p.sub || p.kind ? h('span', { class: 'dim small' }, [p.kind && !['address', 'street', 'corner', 'neighborhood'].includes(p.kind) && p.kind[0].toUpperCase() + p.kind.slice(1), p.sub].filter(Boolean).join(' · ')) : null),
    me && !p.here && h('span', { class: 'dim small' }, miles(metres(me, p)))), star && !s.save && !p.here && starBtn(p, () => input.value.trim().length > 1 ? run() : idle()));
  const idle = () => {
    const rec = store.get('recent', []).filter(p => !savedAs(p)), v = s.save ? [] : saved();
    list.replaceChildren(...[s.field === 'from' && row({ name: 'Your location', here: true }, 'locate'), v.length && h('h2', {}, 'Saved'), v.map(p => row(p, placeIcon(p))), rec.length && h('h2', {}, 'Recent'), rec.map(p => row(p, 'clock')),
      !v.length && !rec.length && h('p', { class: 'dim' }, 'Search for an address, corner, station or business. You can also press and hold the map.')].flat().filter(Boolean));
  };
  let ctl, t, top = null, busy = null;
  const kindIcon = p => /ferry/.test(p.kind) ? 'ferry' : /station/.test(p.kind) ? 'train' : 'pin';
  const run = async () => {
    const q = input.value.trim(); ctl?.abort(); top = null; if (q.length < 2) return idle();
    ctl = new AbortController(); const sig = ctl.signal, c = map?.getCenter(), a = me || (c ? { lat: c.lat, lon: c.lng } : null);
    const mine = s.save ? [] : saved().filter(p => p.name.toLowerCase().startsWith(q.toLowerCase()));
    setTimeout(() => { if (busy === sig && !sig.aborted && !list.querySelector('.load')) list.prepend(spinner('Searching')); }, 250); busy = sig;
    try {
      const r = await api(`/api/search?q=${encodeURIComponent(q)}${a ? `&at=${a.lat},${a.lon}` : ''}`, { signal: sig }); busy = null; top = mine[0] || r[0];
      list.replaceChildren(...mine.length || r.length ? [...mine.map(p => row(p, placeIcon(p))), ...r.map(p => row(p, kindIcon(p)))] : [h('p', { class: 'dim' }, 'Nothing found. Try a street address, or press and hold a spot on the map.')]);
    } catch (e) { if (e.name !== 'AbortError') { busy = null; list.replaceChildren(h('p', { class: 'dim' }, e.message)); } }
  };
  input.oninput = () => { clearTimeout(t); t = setTimeout(run, 160); };
  input.onkeydown = e => { if (e.key === 'Enter' && top) pick(top); };
  show(h('div', { class: 'row', style: 'margin-bottom:8px;padding:3px 3px 0 0' }, backBtn(), input), list);
  idle(); input.focus();
  return { leave: () => ctl?.abort() };
}

const spinner = t => h('div', { class: 'load', role: 'status' }, h('span', { class: 'spin' }), t);
const skeleton = (n, t) => h('div', { class: 'skel' }, spinner(t), Array.from({ length: n }, () => h('div', {}, h('i'), h('i'), h('i'))));

function strip(j) {
  const T = Math.max(1, j.legs.reduce((a, l) => a + l.en - l.st, 0));
  return h('div', { class: 'strip', 'aria-hidden': 'true' }, j.legs.filter(l => l.en - l.st >= 60).map(l => {
    const f = (l.en - l.st) / T, c = l.m === 'bike' ? '#c93900' : l.m === 'walk' ? null : hue(l);
    return h('span', { style: `flex-grow:${Math.max(f, .07)};${c ? `background:${c};color:${onHue(c)}` : 'background:var(--soft);color:var(--dim)'}` }, l.m === 'ride' ? (l.route.length < 6 || f > .3 ? l.route : icon('train')) : [icon(l.m), f > .16 ? mins(l.en - l.st) : '']);
  }));
}
const summary = j => {
  const up = j.legs.reduce((a, l) => a + (l.m === 'bike' ? l.up || 0 : 0), 0), w = j.legs.reduce((a, l) => a + (l.m === 'walk' ? l.en - l.st : 0), 0);
  return [mins(j.bike) ? `${mins(j.bike)} min riding` : 'No riding', mins(w) > 2 && `${mins(w)} min walking`, up > 15 && `${Math.round(up * 3.28 / 10) * 10} ft climb`].filter(Boolean).join(' · ');
};
const TAGS = { Best: 'Best', Fastest: 'Arrives first', 'Fewest transfers': 'Fewest transfers', 'Least biking': 'Least riding' };
function plan(s) {
  snap(1);
  const list = h('div', {}); let res = null, ctl;
  const label = p => p ? p.name : 'Your location';
  const edit = field => go({ name: 'search', field, from: s.from, to: s.to, time: s.time, by: s.by });
  const when = () => !s.time ? 'Leave now' : `${s.by === 'arr' ? 'Arrive by' : 'Leave at'} ${new Date(s.time * 1000).toLocaleString([], { weekday: 'short', hour: 'numeric', minute: '2-digit', ...tz })}`;
  const paint = () => {
    if (!res) return;
    const open = j => go({ name: 'trip', trip: keepTrip(j), from: s.from, to: s.to, time: s.time, by: s.by });
    const soonest = Math.min(...res.options.map(j => j.arr));
    const vs = (j, t, i) => { const d = j && mins(j.arr - soonest); return h(j ? 'button' : 'div', { onclick: j && (() => open(j)) }, h('span', { class: 'dim small' }, icon(i), t), h('b', {}, !j ? 'No route' : !res.options.length ? long(j.arr - j.leave) : j.arr - soonest < 60 ? 'Same time' : `${long(d * 60)} later`)); };
    const first = j => {
      const r = j.legs.find(l => l.m === 'ride'), t = j.leave - now(), go = s.time ? `Leave ${clock(j.leave)}` : t > 60 ? `Leave in ${until(j.leave)}` : 'Leave now';
      return h('div', { class: 'first' }, h('b', {}, /in \d+:/.test(go) ? `Leave at ${clock(j.leave)}` : go), r && h('span', { class: 'head dim' }, ` for the ${clock(r.st).replace(/ [AP]M/, '')} ${r.route} at ${r.from}`), r?.live && h('span', { class: 'live small' }, 'Live'));
    };
    list.replaceChildren(...[
      res.options.map(j => h('button', { class: 'card', onclick: () => open(j), onpointerenter: () => draw(j, false) },
        h('div', { class: 'tags' }, j.tags.map(t => h('span', { class: t === 'Best' && 'best' }, TAGS[t] || t))),
        h('div', { class: 'row' }, h('span', { class: 'big' }, long(j.arr - j.leave)), h('span', { class: 'end' }, h('span', { class: 'dim small' }, 'Arrive '), h('b', {}, clock(j.arr))), icon('next')),
        strip(j), first(j), h('div', { class: 'small dim' }, summary(j)))),
      !res.options.length && h('p', { class: 'dim' }, 'No trip fits these options.'),
      h('div', { class: 'vs' }, vs(res.transit, 'Without the bike', 'train'), vs(res.bike, 'Bike all the way', 'bike')),
      s.by !== 'arr' && res.options.length ? h('button', { class: 'chip wide', style: 'justify-content:center', onclick: () => { s = { ...s, time: Math.round(Math.min(...res.options.map(j => j.leave)) + 120), by: 'dep' }; swapState(s); head(); load(); } }, 'Later trips') : null,
      res.stale.length ? h('p', { class: 'dim small' }, 'Some schedules used here have expired, so times may be off.') : null].flat().filter(Boolean));
  };
  const load = async quiet => {
    ctl?.abort(); ctl = new AbortController(); const sig = ctl.signal;
    if (!quiet) { res = null; draw(null); list.replaceChildren(skeleton(3, 'Finding the best ways there')); }
    try {
      const from = s.from || await locate(true), to = s.to || await locate(true);
      if (sig.aborted) return;
      if (!from || !to) return list.replaceChildren(h('p', {}, 'Choose where to start.'), h('button', { class: 'chip', onclick: () => edit(from ? 'to' : 'from') }, icon('search'), 'Search'));
      const r = await findPlans({ ...s, from, to }, sig);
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
    h('div', { class: 'chips' }, h('button', { class: 'chip', onclick: pickTime }, icon('clock'), when()), h('button', { class: 'chip', onclick: openPrefs }, icon('sliders'), 'Options'),
      s.to && !s.to.here && !savedAs(s.to) && h('button', { class: 'chip', onclick: () => editPlace(s.to, head) }, icon('star'), 'Save')));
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
  const kept = store.get('trips', []).find(x => x.id === s.trip);
  if (kept) return showTrip(s, kept.j);
  // from a link: find the same rides again, or offer what there is now
  snap(1); draw(null); let gone = false;
  show(h('div', { class: 'row' }, backBtn(), h('h1', {}, s.to?.name || 'Your trip')), skeleton(3, 'Finding this trip'));
  const [leave, ...rides] = s.trip.split('~'), q = { name: 'plan', from: s.from, to: s.to, time: s.time, by: s.by };
  (async () => {
    const soon = +leave > now() + 120, r = await findPlans({ ...s, time: s.time || (soon ? +leave - 60 : 0), by: s.time ? s.by : 'dep' });
    if (gone) return;
    const j = r && (rides.length ? [...r.options, r.transit].find(j => j && j.legs.filter(l => l.m === 'ride').map(l => l.trip).join('~') === rides.join('~')) : r.bike);
    if (j) { const n = { ...s, trip: keepTrip(j) }; swapState(n); render(n); } else { swapState(q); render(q); if (r) toast('That trip is no longer offered. Here is what is.'); }
  })().catch(e => { if (!gone) { swapState(q); render(q); } });
  return { leave() { gone = true; } };
}
async function findPlans(s, signal) {
  const from = s.from || await locate(true), to = s.to || await locate(true);
  if (signal?.aborted || !from || !to) return null;
  return api(`/api/plan?from=${from.lat},${from.lon}&to=${to.lat},${to.lon}&time=${s.time || 0}&by=${s.by || 'dep'}&maxbike=${pref.maxbike}&pace=${pref.pace}&fold=${FOLD}&without=${pref.without.join(',')}`, { signal });
}
function showTrip(s, j) {
  snap(1);
  const legs = structuredClone(j.legs), rides = legs.filter(l => l.m === 'ride'); let going = !!s.going, st = [], lock = null, vehicle = null;
  draw(j);
  const gaps = legs.map((l, i) => i ? l.st - legs[i - 1].en : 0), firstRide = legs.findIndex(l => l.m === 'ride');
  // shift the walking and riding around live train times
  const settle = () => {
    st.forEach((x, i) => { const l = rides[i]; if (!x || x.state === 'gone') return; l.state = x.state; if (x.st) l.st = x.st; if (x.en) { l.stops?.forEach(p => { if (p.t) p.t += x.en - l.en; }); l.en = x.en; } l.live = x.state === 'live'; l.delay = x.delay || 0; l.next = x.next || l.next; });
    for (let i = firstRide - 1; i >= 0; i--) { const d = legs[i].en - legs[i].st, g = gaps[i + 1]; legs[i].en = legs[i + 1].st - g; legs[i].st = legs[i].en - d; }
    for (let i = firstRide + 1; firstRide >= 0 && i < legs.length; i++) if (legs[i].m !== 'ride') { const d = legs[i].en - legs[i].st; legs[i].st = legs[i - 1].en + (legs[i - 1].m === 'ride' ? Math.min(gaps[i], 480) : gaps[i]); legs[i].en = legs[i].st + d; }
  };
  const trouble = () => {
    const c = rides.find(l => l.state === 'cancelled'); if (c) return `The ${c.route} at ${clock(c.st)} was cancelled.`;
    for (let i = 1; i < legs.length; i++) if (legs[i].m === 'ride' && legs[i].st > now() && legs[i - 1].en > legs[i].st - 15) return `You may miss the ${legs[i].route} at ${clock(legs[i].st)}.`;
  };
  const replan = () => { const n = { name: 'plan', to: s.to, from: going ? undefined : s.from }; swapState(n); render(n); };
  const current = () => { const t = now(); const i = legs.findIndex(l => l.en > t); return i < 0 ? legs.length : i; };
  // seconds left on a leg from where the rider is now, when that is known
  const left = l => {
    const c = lonlat(l.g).map(([lon, lat]) => ({ lat, lon }));
    if (me && Date.now() - me.at < 90000) {
      let k = -1, best = 150; c.forEach((p, i) => { const d = metres(me, p); if (d < best) { best = d; k = i; } });
      if (k >= 0) { let all = 0, rest = 0; for (let i = 1; i < c.length; i++) { const d = metres(c[i - 1], c[i]); all += d; if (i > k) rest += d; } return all ? rest / all * (l.en - l.st) : 0; }
    }
    return Math.max(0, l.en - Math.max(now(), l.st));
  };
  const what = (l, i) => {
    if (l.m !== 'ride') {
      const n = legs[i + 1];
      return [h('b', {}, `${l.m === 'bike' ? 'Ride' : 'Walk'} to ${n?.m === 'ride' ? n.from : s.to?.name && !s.to.here ? s.to.name : 'your destination'}`), h('div', { class: 'facts' }, h('b', {}, `${mins(l.en - l.st) || 1} min`), h('span', {}, miles(l.len || 0)), l.m === 'bike' && l.up > 8 && h('span', {}, icon('up'), `${Math.round(l.up * 3.28 / 10) * 10} ft climb`), l.m === 'bike' && l.lane >= .3 && h('span', { class: l.lane >= .6 && 'good' }, icon('lane'), `${Math.round(l.lane * 100)}% bike lanes`)), l.via && h('div', { class: 'via' }, l.via.split(', ').map((x, i) => [i ? icon('next') : null, h('span', {}, x)]))];
    }
    const n = (l.stops?.length || 0) + 1, then = (l.next || []).filter(n => n.t > l.st + 20).slice(0, 2);
    return [h('b', { class: 'stop end' }, l.from), boundOf(l) && h('div', { class: 'dim small' }, `${boundOf(l)} stop`), h('div', { class: 'ridebox' }, h('button', { class: 'row ride', onclick: () => openRun(l.trip, l.froms, l.st) }, badge(l), headOf(l, l.by, punctual(l)), icon('next')),
      h('button', { class: 'also', onclick: () => go({ name: 'upcoming', leg: { route: l.route, kind: l.kind, from: l.from, to: l.to, froms: l.froms, tos: l.tos, st: l.st, walk: legs[i - 1] ? legs[i - 1].en - legs[i - 1].st : 0 } }) }, then.length ? h('span', { class: 'dim' }, 'Or ', then.map((n, i) => [i ? ', ' : '', h('span', { class: n.live && 'live' }, `${n.route === l.route ? '' : n.route + ' '}${clock(n.t).replace(/ [AP]M/, '')}`)])) : null, h('b', {}, 'All departures'), icon('next'))),
      l.alerts?.length ? h('details', { class: 'alert', 'data-k': 'a' + i }, h('summary', {}, l.alerts.length > 1 ? `${l.alerts.length} service alerts` : 'Service alert'), l.alerts.map(x => h('p', {}, x))) : null,
      l.stops?.length ? h('details', { 'data-k': i }, h('summary', {}, icon('next'), h('b', {}, `${n} stops`), `, ${mins(l.en - l.st)} min`), l.stops.map(x => h('p', { class: x.t && x.t < now() && 'past' }, x.t && h('time', {}, clock(x.t).replace(/ [AP]M/, '')), x.name || x))) : h('div', { class: 'one' }, h('b', {}, '1 stop'), `, ${mins(l.en - l.st)} min`),
      h('div', { class: 'off' }, h('b', { class: 'stop end' }, l.to), h('span', { class: 'dim small' }, `Get off at ${clock(l.en)}`))];
  };
  const paint = () => {
    const open = new Set([...$('view').querySelectorAll('details[open]')].map(d => d.dataset.k)), cur = current(), end = Math.max(legs.at(-1).en, 0), bad = trouble(), l = legs[cur], c = going ? cur : -1;
    let top;
    if (going) {
      const k = legs.findIndex((x, i) => i >= cur && x.m === 'ride' && x.st > now()), nx = legs[k], big = (a, t, c, b) => [h('div', { class: 'head' }, a), h('div', { class: `count ${c || ''}` }, t), b && h('div', { class: 'small' }, b)];
      if (!l) top = h('h1', {}, 'You should be there');
      else if (l.m === 'ride' && l.st <= now()) top = big(`Get off at ${l.to}`, until(l.en), '', h('span', { class: 'dim' }, clock(l.en)));
      else if (nx) {
        const spare = nx.st - now() - legs.slice(cur, k).reduce((a, x, i) => a + (i ? x.en - x.st : left(x)), 0) - (legs[k - 1]?.m === 'bike' ? FOLD : 0);
        top = big(`${nx.route} at ${nx.from}`, until(nx.st), nx.live && 'live', spare > 90 ? h('span', { class: 'dim' }, `${mins(spare)} min to spare`) : spare > -30 ? h('b', { class: 'late' }, 'Tight. Go straight there') : h('b', { class: 'late' }, 'You may miss it'));
      } else top = big('Arrive in', until(end), '', h('span', { class: 'dim' }, clock(end)));
    } else { const t = legs[0].st - now(); top = [h('h1', {}, long(end - legs[0].st)), h('div', { class: 'dim' }, `${t < 60 ? 'Leave now' : t < 3600 ? `Leave in ${until(legs[0].st)}` : `Leave at ${clock(legs[0].st)}`} · arrive ${clock(end).replace(/ [AP]M/, '')}`)]; }
    show(h('div', { class: 'row stick' }, backBtn(), h('div', { class: 'grow' }, top), h('button', { class: `go ${going ? 'stop' : ''}`, onclick: () => { going = !going; swapState({ ...s, going }); going ? begin() : stop(); paint(); } }, going ? 'End' : [icon('nav'), 'Go'])),
      bad && h('div', { class: 'note' }, h('span', {}, bad), h('button', { onclick: replan }, 'New route')),
      h('div', { style: 'margin-top:14px' }, legs.map((l, i) => h('div', { class: `leg ${l.m} ${i === c ? 'now' : going && i < c ? 'done' : ''}` }, h('time', {}, clock(l.st).replace(/ [AP]M/i, '')), h('div', { class: 'bar', style: `background:${l.m === 'bike' ? 'var(--bike)' : l.m === 'ride' ? hue(l) : ''}` }, l.m !== 'ride' && h('span', { class: 'mode' }, icon(l.m))), h('div', { class: 'what', style: l.m === 'ride' && `--c:${hue(l)}` }, what(l, i)))),
        h('div', { class: 'leg' }, h('time', {}, clock(end).replace(/ [AP]M/i, '')), h('span', { class: 'dot b', style: 'justify-self:center;margin-top:5px' }), h('b', {}, s.to?.name || 'Destination'))));
    $('view').querySelectorAll('details').forEach(d => { d.open = open.has(d.dataset.k); });
  };
  const load = async () => {
    if (!rides.length) return;
    try { st = (await api('/api/status', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(rides.map(l => ({ trip: l.trip, froms: l.froms, tos: l.tos }))) })).rides; settle(); paint(); bus(); } catch { /* keep the last times */ }
  };
  const bus = () => { vehicle?.remove(); vehicle = null; const i = st.findIndex((x, i) => x?.at && rides[i].en > now()); if (i >= 0 && map) vehicle = new maplibregl.Marker({ element: h('div', { class: 'veh', style: `background:${hue(rides[i])};color:${onHue(hue(rides[i]))}` }, rides[i].route) }).setLngLat([st[i].at.lon, st[i].at.lat]).addTo(map); };
  const begin = async () => { following = true; snap(1); const p = await locate(true); if (p) map?.easeTo({ center: [p.lon, p.lat], zoom: 15, offset: mid() }); try { lock = await navigator.wakeLock?.request('screen'); } catch { /* low battery */ } };
  const stop = () => { following = false; lock?.release?.(); lock = null; draw(j); };
  const seen = () => { if (!document.hidden) { load(); if (going) begin(); } };
  document.addEventListener('visibilitychange', seen);
  paint(); load(); if (going) begin(); every(20, load); every(5, paint);
  return { leave: () => { document.removeEventListener('visibilitychange', seen); vehicle?.remove(); lock?.release?.(); } };
}

const punctual = l => {
  const late = mins(Math.abs(l.delay || 0));
  return l.state === 'cancelled' ? h('b', { class: 'small late' }, 'Cancelled') : l.live || l.state === 'live' ? h('span', { class: `small ${late > 3 && l.delay > 0 ? 'late' : 'live'}` }, late < 1 ? 'On time' : l.delay > 0 ? `${late} min late` : `${late} min early`) : h('span', { class: 'dim small' }, 'Scheduled');
};

// one bus, train or boat: where it is and all its stops
const openRun = (trip, at, t) => go({ name: 'run', trip, at, t });
function run(s) {
  snap(1); draw(null);
  const body = h('div', {}, skeleton(4, 'Finding it')), top = h('div', { class: 'grow' }, h('h1', {}, '\u00a0')); let x = null, mark = null, fitted = false, gone = false, earlier = false;
  const thing = () => ({ bus: 'bus', ferry: 'boat' })[x.kind] || 'train';
  const map1 = () => {
    if (!map) return;
    mark?.remove(); mark = null;
    drawn = [{ type: 'Feature', properties: { m: 'ride', c: hue(x) }, geometry: { type: 'LineString', coordinates: lonlat(x.g) } }];
    const xs = x.stops.map(p => p.lon), half = (Math.min(...xs) + Math.max(...xs)) / 2;
    changes = x.stops.map((p, i) => { const big = i === x.here || i === 0 || i === x.stops.length - 1; return { type: 'Feature', properties: { id: p.id, name: big ? p.name : '', big, east: p.lon > half }, geometry: { type: 'Point', coordinates: [p.lon, p.lat] } }; });
    map.getSource('trip')?.setData(fc(drawn)); map.getSource('changes')?.setData(fc(changes)); others();
    if (x.at) mark = new maplibregl.Marker({ element: h('div', { class: `veh ${x.guess ? 'guess' : ''}`, style: `background:${hue(x)};color:${onHue(hue(x))}` }, icon({ bus: 'bus', ferry: 'ferry' }[x.kind] || 'train'), x.route.length < 9 ? x.route : '') }).setLngLat([x.at.lon, x.at.lat]).addTo(map);
    if (fitted) return;
    fitted = true;
    // the stretch between it and the rider's stop, else the whole line
    const h1 = x.stops[x.here], pts = x.at && h1 && x.next <= x.here ? [[x.at.lon, x.at.lat], [h1.lon, h1.lat], ...x.stops.slice(x.next, x.here).map(p => [p.lon, p.lat])] : lonlat(x.g), b = new maplibregl.LngLatBounds(pts[0], pts[0]);
    pts.forEach(p => b.extend(p)); map.fitBounds(b, { padding: pad(), maxZoom: 15.5, duration: 500 });
  };
  const paint = () => {
    if (!x) return;
    const n = x.next, stops = x.stops, mine = stops[x.here], live = x.state === 'live', nx = stops[n];
    const where = x.state === 'gone' ? `This ${thing()} has finished, or is no longer tracked.` : x.state === 'cancelled' ? `This ${thing()} was cancelled.`
      : !nx ? `This ${thing()} has reached its last stop.` : n === 0 ? `Leaves ${nx.name} ${nx.t - now() < 3600 ? `in ${until(nx.t)}`.replace('in now', 'now') : `at ${clock(nx.t)}`}` : `${live ? 'Next stop' : 'Should be near'}: ${nx.name}${live ? `, ${until(nx.t)}` : ''}`;
    const away = x.here - n, near1 = live && mine && n > 0 && away >= 0 && x.state !== 'gone' ? (away === 0 ? `Yours is the next stop` : `${away} ${away === 1 ? 'stop' : 'stops'} before yours`) : null;
    top.replaceChildren(h('div', { class: 'row' }, badge(x), h('h1', { class: 'grow' }, dest(x)[0])), h('div', { class: 'row small', style: 'margin-top:4px' }, (dest(x)[1] || x.by) && h('span', { class: 'dim' }, [dest(x)[1], x.by].filter(Boolean).join(' · ')), x.state !== 'gone' && x.state !== 'cancelled' && punctual(x)));
    const later = (x.later || []).filter(t => t.t > now() - 20);
    const row = (p, i) => h('button', { class: `call ${i < n ? 'past' : ''} ${i === x.here ? 'mine' : ''} ${i === n && live ? 'next1' : ''}`, onclick: () => openStation(p.id) }, h('time', {}, p.t && !p.skip ? clock(p.t).replace(/ [AP]M/, '') : ''), h('span', { class: 'track', style: `--c:${hue(x)}` }),
      h('span', { class: 'grow' }, p.name, i === x.here && h('small', {}, 'Your stop'), p.skip && h('small', { class: 'late' }, 'Not stopping here')), i >= n && !p.skip && p.t && p.t - now() < 3600 ? h('span', { class: live ? 'live small' : 'dim small' }, until(p.t)) : null);
    // stops already made are folded away, except the rider's own
    const hide = earlier || x.here >= 0 && x.here < n || x.state === 'gone' ? 0 : Math.max(0, n - 1);
    body.replaceChildren(...[
      h('div', { class: 'where1' }, h('b', { class: ['gone', 'cancelled'].includes(x.state) && 'late' }, where), near1 && h('div', {}, near1), x.at && h('div', { class: 'dim small' }, x.guess ? 'Position on the map is estimated from its times' : `Position from ${Math.max(0, Math.round((now() - x.at.at) / 5) * 5)} seconds ago`), !live && !x.at && n > 0 && nx && h('div', { class: 'dim small' }, 'No live tracking, so this is from the timetable')),
      later.length > 1 && [h('div', { class: 'dim small', style: 'margin-top:12px' }, `From ${mine.name}`), h('div', { class: 'chips', style: 'margin-top:4px' }, later.map(t => h('button', { class: `chip ${t.trip === s.trip ? 'on' : ''}`, 'aria-pressed': String(t.trip === s.trip), onclick: () => { if (t.trip === s.trip) return; const m = { ...s, trip: t.trip, t: t.t }; swapState(m); render(m); } }, until(t.t))))],
      h('h2', {}, 'Stops'), hide > 0 && h('button', { class: 'chip', style: 'margin:4px 0 8px', onclick: () => { earlier = true; paint(); } }, `${hide} earlier ${hide === 1 ? 'stop' : 'stops'}`),
      h('div', { class: 'calls' }, stops.map((p, i) => i < hide ? null : row(p, i))),
      x.alerts?.length ? [h('h2', {}, 'Service alerts'), ...[...new Set(x.alerts)].map(a => h('p', { class: 'small' }, a))] : null].flat(3).filter(Boolean));
  };
  const load = async () => {
    try { const r = (await api(`/api/run?trip=${encodeURIComponent(s.trip)}&at=${encodeURIComponent(s.at || '')}&time=${s.t || 0}`)).run; if (gone) return; x = r; paint(); map1(); } catch (e) {
      if (gone) return;
      if (x && /ended/.test(e.message)) { x.state = 'gone'; x.at = null; paint(); map1(); } else if (!x) body.replaceChildren(h('p', {}, e.message), h('button', { class: 'chip', onclick: load }, 'Try again'));
    }
  };
  show(h('div', { class: 'row stick' }, backBtn(), top), body);
  load(); every(15, load); every(5, paint);
  return { leave() { gone = true; mark?.remove(); draw(null); } };
}

// every coming train or bus that makes one ride of a trip
function upcoming(s) {
  snap(1);
  const l = s.leg, body = h('div', {}, skeleton(4, 'Loading departures')); let list = null;
  const paint = () => {
    if (!list) return;
    const n = list.filter(x => x.t > now() - 20);
    body.replaceChildren(...n.length ? n.map(x => { const mine = Math.abs(x.t - l.st) < 45, t = x.t - now();
      return h('button', { class: `board next ${mine ? 'mine' : ''}`, onclick: () => openRun(x.trip, l.froms, x.t) }, h('div', { class: 'row' }, h('div', { class: 'dep grow' }, badge({ ...x, kind: l.kind }), headOf({ ...x, kind: l.kind }, mine && h('b', {}, 'In your trip'), `Arrives ${clock(x.arr)}`),
        h('span', { class: 'when' }, h('b', { class: x.live && 'live' }, until(x.t).replace(/ [AP]M$/, '')), h('small', {}, t < 3600 ? clock(x.t) : x.live ? '' : 'Scheduled'))), icon('next'))); }) : [h('p', { class: 'dim' }, 'Nothing more is scheduled for now.')]);
  };
  const load = async () => { try { list = (await api(`/api/next?from=${encodeURIComponent(l.froms)}&to=${encodeURIComponent(l.tos)}&time=${l.st}`)).next || []; paint(); } catch (e) { if (!list) body.replaceChildren(h('p', {}, e.message)); } };
  show(h('div', { class: 'row stick' }, backBtn(), h('div', { class: 'grow' }, h('h1', {}, l.from), h('div', { class: 'dim' }, `To ${l.to}`))), body);
  load(); every(20, load); every(5, paint);
  return {};
}

function station(s) {
  snap(1); draw(null); pick(near.find(x => x.id === s.id));
  const body = h('div', {}, skeleton(3, 'Loading departures')), away = h('div', { class: 'dim small' }), save = h('span'); let b = null, gone = false;
  const title = h('h1', {}, near.find(x => x.id === s.id)?.name || 'Stop');
  const reach = () => me ? rideMins(metres(me, b)) * 60 + FOLD : 0;
  const paint = () => {
    if (!b) return;
    const f = fresh(b), more = l => { const t = l.times.slice(3, 7); return t.length ? `Then ${t.map(x => clock(x.t).replace(/ [AP]M/, '')).join(', ')}` : null; };
    away.textContent = [bound(b.dir), me && `${rideMins(metres(me, b))} min ride away`].filter(Boolean).join(' · ');
    body.replaceChildren(...f.quiet && f.lines.length ? [h('p', { class: 'dim' }, 'Nothing in the next two hours. After that:')] : [], ...f.lines.length ? (f.quiet ? [...f.lines].sort((x, y) => x.times[0].t - y.times[0].t) : f.lines).map(l => h('button', { class: 'board', onclick: () => { const x = l.times.find(x => x.t - now() > reach()) || l.times[0]; openRun(x.trip, s.id, x.t); } }, h('div', { class: 'row' }, lineRow(l, reach(), more(l)), icon('next')))) : [h('p', { class: 'dim' }, b.quiet ? 'No more departures listed today.' : 'No departures in the next two hours.')],
      ...(b.alerts?.length ? [h('h2', {}, 'Service alerts'), ...[...new Set(b.alerts)].map(a => h('p', { class: 'small' }, a))] : []));
  };
  const load = async () => { try { const first = !b; b = (await api('/api/station?id=' + encodeURIComponent(s.id))).station; title.textContent = b.name; if (first && gone) return; if (first && !picked.length) pick(b); const star = () => save.replaceChildren(starBtn({ name: b.name, lat: b.lat, lon: b.lon }, star)); star(); paint(); if (first) map?.easeTo({ center: [b.lon, b.lat], zoom: Math.max(map.getZoom(), 14.5), offset: mid() }); } catch (e) { if (!b) body.replaceChildren(h('p', {}, e.message)); } };
  show(h('div', { class: 'row' }, backBtn(), h('div', { class: 'grow' }, title, away), save), h('div', { class: 'chips', style: 'margin-bottom:8px' }, h('button', { class: 'chip', onclick: () => b && go({ name: 'plan', to: { name: b.name, lat: b.lat, lon: b.lon } }) }, icon('nav'), 'Directions here')), body);
  load(); every(20, load); every(5, paint);
  return { leave() { gone = true; pick(null); } };
}

startMap(); snap(1); if (map) loadLines();
render(screen());
document.addEventListener('visibilitychange', () => { if (!document.hidden && screen().name === 'home') render(screen()); });
if ('serviceWorker' in navigator && location.protocol === 'https:' || location.hostname === 'localhost') navigator.serviceWorker?.register('/sw.js').catch(() => {});
