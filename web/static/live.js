import { formatTime, formatSeconds, formatDifference } from './time.js';

const $ = id => document.getElementById(id);
const PAGE = 10;             // lanes that fit on one screen
const PAGE_SECONDS = 12;
const MAX_NUMBERED = 14;     // more runs than this are drawn as plain dots
const calm = matchMedia('(prefers-reduced-motion:reduce)');

let state;                   // last state from the program
let lanes = new Map();       // team ID -> lane element
let page = 0;
let shownLatest, shownRace, shownReveal = 0;

const rem = () => parseFloat(getComputedStyle(document.documentElement).fontSize);
const narrow = () => innerWidth <= 800;

function create(tag, className, parent) {
  const el = document.createElement(tag);
  el.className = className;
  parent?.append(el);
  return el;
}

function createLane() {
  const li = document.createElement('li');
  li.innerHTML = `<div class="team"><div class="bib"></div><div><strong></strong><small></small></div></div>
    <div class="track"><div class="span"></div><div class="mark"></div><div class="skier"><svg><use href="#ski"/></svg></div></div>
    <ul class="start"></ul>
    <div class="diff"><strong><span></span> <i>s</i></strong><small></small></div>`;
  li.runs = new Map();
  return li;
}

// place returns dot positions in percent. Dots with nearly equal times move
// apart by as little as possible and stay clear of the team average line at m.
// The ticks above them keep the true position.
function place(xs, m, width, gap) {
  const order = xs.map((_, i) => i).sort((a, b) => xs[a] - xs[b]);
  const blocks = [];
  order.forEach((i, k) => {
    blocks.push({ sum: xs[i] - k * width, n: 1 });
    while (blocks.length > 1 && blocks.at(-2).sum / blocks.at(-2).n > blocks.at(-1).sum / blocks.at(-1).n) {
      const last = blocks.pop();
      blocks.at(-1).sum += last.sum;
      blocks.at(-1).n += last.n;
    }
  });
  const out = [];
  let k = 0;
  for (const b of blocks) for (let j = 0; j < b.n; j++, k++) out[order[k]] = b.sum / b.n + k * width;
  let cut = order.findIndex(i => xs[i] >= m);
  if (cut < 0) cut = order.length;
  for (let i = cut - 1, max = m - gap; i >= 0; i--, max -= width) out[order[i]] = max = Math.min(max, out[order[i]]);
  for (let i = cut, min = m + gap; i < order.length; i++, min += width) out[order[i]] = min = Math.max(min, out[order[i]]);
  return out;
}

function draw() {
  if (!state) return;
  const { race, standings, latest, reveal } = state;
  const entries = standings.entries ?? [];
  const before = standings.runsEntered === 0;
  const teams = new Map(race.teams.map(t => [t.id, t]));
  const runsPerTeam = race.racersPerTeam * race.runsPerRacer;
  const runsOf = t => t.racers.slice(0, race.racersPerTeam).flatMap((p, j) =>
    p.runs.slice(0, race.runsPerRacer).map((run, k) => ({ key: `${j},${k}`, starter: j + 1, ...run }))).filter(r => r.status === 'ok');

  $('live').dataset.sky = race.sky;
  const rows = narrow() ? entries.length : Math.min(entries.length, PAGE);
  $('live').className = `${rows > 6 ? 'many' : ''} ${runsPerTeam > MAX_NUMBERED ? 'plain' : ''} ${before ? 'before' : ''}`;
  $('rule').hidden = !before;
  $('key').hidden = before;
  $('live').style.setProperty('--rows', rows || 1);
  drawHeader(race, standings, latest, teams, reveal);
  $('dots').textContent = runsPerTeam > MAX_NUMBERED ? 'Läufe des Teams' : 'Läufe des Teams, Zahl = Starter im Team';

  for (const [id, li] of lanes) if (!teams.has(id)) { li.remove(); lanes.delete(id); }
  $('lanes').querySelector('.empty')?.remove();
  if (!entries.length) create('li', 'empty', $('lanes')).textContent = 'Noch keine Teams';

  // The time axis is centred on the overall average and covers every run.
  const centre = standings.average;
  const far = Math.max(0, ...entries.flatMap(e => [...runsOf(teams.get(e.teamId)).map(r => r.time), ...(e.hasAverage ? [e.average] : [])])
    .map(t => Math.abs(t - centre) / 100));
  const range = Math.max(3, Math.ceil(far + .3));
  const x = t => 50 + (t - centre) / 100 / range * 50;
  drawAxis(standings.hasAverage ? range : 0);

  entries.forEach((e, i) => {
    const t = teams.get(e.teamId);
    let li = lanes.get(t.id);
    if (!li) {
      li = createLane();
      lanes.set(t.id, li);
      $('lanes').append(li);
    }
    const covered = reveal > 0 && e.rank > 0 && e.rank < reveal;
    const wasCovered = li.classList.contains('covered');
    const winner = reveal === 1 && e.rank === 1;
    li.style.setProperty('--i', i);
    li.style.setProperty('--c', t.color);
    li.className = [!standings.ranked && 'unranked', covered && 'covered', !e.hasAverage && 'idle', winner && 'winner', !covered && wasCovered && reveal && 'uncovered',
      !reveal && e.rank === 1 && 'first'].filter(Boolean).join(' ');
    const q = s => li.querySelector(s);
    q('.bib').textContent = e.rank || (standings.ranked && e.hasAverage ? '–' : '');
    drawStarters(q('.start'), before ? t.racers.slice(0, race.racersPerTeam) : []);
    q('.team strong').textContent = covered ? '?' : t.name;
    q('.team small').textContent = covered ? '–' : e.hasAverage
      ? `Ø ${formatTime(e.average)}, ${e.runsEntered} von ${runsPerTeam} Läufen`
      : e.runsEntered ? `${e.runsEntered} von ${runsPerTeam} Läufen, keine Zeit` : before ? '' : 'Noch nicht gestartet';
    q('.diff strong').style.visibility = e.rank ? '' : 'hidden';
    q('.diff strong span').textContent = covered ? '' : formatDifference(e.difference);
    q('.diff small').textContent = covered || !e.hasAverage || !standings.ranked ? '' : !e.rank ? 'Nicht in der Wertung'
      : runsOf(t).length > 1 ? `Streuung ${formatSeconds(e.spread)} s` : '';
    if (e.hasAverage && !covered) drawTrack(li, e, runsOf(t), x, latest?.teamId === t.id && !reveal ? `${latest.racer},${latest.run}` : '');
  });
  showPage();
  if (reveal === 1 && shownReveal > 1) celebrate();
  if (reveal !== 1) document.querySelectorAll('.flake').forEach(f => f.remove());
  shownReveal = reveal;
  shownRace = race.id;
}

// drawStarters fills the start list, which introduces the racers and the
// numbers that stand for them during the race.
function drawStarters(list, racers) {
  list.replaceChildren();
  if (racers.length > 8) {
    create('li', '', list).textContent = `${racers.length} Starter`;
    return;
  }
  list.style.setProperty('--columns', racers.length > 4 ? Math.ceil(racers.length / 2) : racers.length);
  racers.forEach((r, i) => {
    const li = create('li', '', list);
    create('b', '', li).textContent = i + 1;
    create('span', '', li).textContent = r.name || `Starter ${i + 1}`;
  });
}

function drawTrack(li, e, runs, x, latestKey) {
  const track = li.querySelector('.track');
  for (const [key, el] of li.runs) if (!runs.some(r => r.key === key)) { el.dot.remove(); el.tick.remove(); li.runs.delete(key); }
  for (const r of runs) {
    if (!li.runs.has(r.key)) li.runs.set(r.key, { dot: create('div', 'run', track), tick: create('div', 'tick', track) });
  }
  const m = x(e.average), width = track.clientWidth || 1, unit = rem() / width * 100;
  const xs = runs.map(r => x(r.time));
  const plain = $('live').classList.contains('plain');
  const dot = plain || !runs.length ? 0 : li.runs.get(runs[0].key).dot.offsetWidth * 1.06 / width * 100;
  const at = plain ? xs : place(xs, m, dot, dot / 2 + .16 * unit);
  runs.forEach((r, i) => {
    const el = li.runs.get(r.key);
    el.dot.textContent = r.starter;
    el.dot.style.left = at[i] + '%';
    el.dot.className = r.key === latestKey ? 'run new' : 'run';
    el.tick.style.left = xs[i] + '%';
    el.tick.hidden = plain;
  });
  const span = li.querySelector('.span');
  span.hidden = !runs.length;
  if (runs.length) {
    const from = Math.min(...at), to = Math.max(...at);
    span.style.left = `calc(${from}% - .5rem)`;
    span.style.width = `calc(${to - from}% + 1rem)`;
  }
  li.querySelector('.mark').style.left = m + '%';
  const skier = li.querySelector('.skier');
  skier.style.left = m + '%';
  skier.classList.toggle('flip', m > 50);
}

function drawHeader(race, s, latest, teams, reveal) {
  $('name').textContent = race.name;
  const before = s.runsEntered === 0;
  $('state').textContent = before ? `${race.teams.length} Teams, ${race.runsPerRacer === 1 ? '1 Lauf' : `${race.runsPerRacer} Läufe`} pro Starter`
    : reveal ? 'Siegerehrung' : !s.ranked ? `${s.runsEntered} von ${s.runsTotal} Läufen, Rangliste ab dem 3. Team` : s.complete ? `Endstand nach ${s.runsTotal} Läufen` : `Vorläufig, ${s.runsEntered} von ${s.runsTotal} Läufen`;
  $('avgLabel').textContent = before ? 'Gleich geht’s los' : 'Gesamtschnitt';
  $('avg').textContent = before ? 'Start' : s.hasAverage ? formatTime(s.average) : '–';
  const box = $('last');
  box.hidden = !latest || reveal > 0;
  if (latest) {
    const team = teams.get(latest.teamId), racer = team.racers[latest.racer];
    box.querySelector('b').textContent = formatTime(racer.runs[latest.run].time);
    box.querySelector('p').textContent = `${racer.name || `Starter ${latest.racer + 1}`}, ${team.name}`;
  }
  const key = latest ? `${latest.teamId},${latest.racer},${latest.run}` : '';
  if (key !== shownLatest && shownRace === race.id) {
    box.classList.remove('new');
    void box.offsetWidth; // restarts the animation
    box.classList.add('new');
  }
  shownLatest = key;
  fit($('name'), narrow() ? 1.7 : 3.2);
}

// fit shrinks a long race name and lets it wrap as a last resort.
function fit(el, size) {
  el.classList.remove('wrap');
  for (;;) {
    el.style.fontSize = size + 'rem';
    if (el.scrollWidth <= el.clientWidth) return;
    if (size <= 1.6) return el.classList.add('wrap');
    size -= .1;
  }
}

function drawAxis(range) {
  const step = [1, 2, 4, 5, 10, 20, 30, 60, 120, 300, 600].find(s => range / s <= 4) ?? 1200;
  let html = '';
  if (range) {
    for (let v = -Math.floor(range / step) * step; v <= range; v += step) {
      if (v) html += `<span style="left:${50 + v / range * 50}%">${v < 0 ? '−' : '+'}${Math.abs(v)} s</span>`;
    }
    html += '<span class="w" style="left:-17%">schneller</span><span class="w" style="left:117%">langsamer</span>';
  }
  $('axis').innerHTML = html;
}

// ---------- Pages for more teams than fit on the screen ----------

function showPage() {
  const entries = state.standings.entries ?? [];
  const pages = narrow() ? 1 : Math.ceil(entries.length / PAGE);
  if (state.reveal) {
    // Follow the rank that was uncovered last.
    const at = entries.findIndex(e => e.rank >= state.reveal);
    page = Math.floor((at < 0 ? entries.filter(e => e.rank).length - 1 : at) / PAGE);
  }
  page = Math.max(0, Math.min(page, pages - 1));
  // The last page is filled up from the one before.
  const first = pages > 1 ? Math.min(page * PAGE, entries.length - PAGE) : 0;
  $('lanes').style.setProperty('--first', first);
  $('pages').textContent = pages > 1 ? `Teams ${first + 1} bis ${first + PAGE} von ${entries.length}` : '';
}

setInterval(() => {
  const count = state?.standings.entries?.length ?? 0;
  if (count <= PAGE || narrow() || state.reveal) return;
  page = (page + 1) % Math.ceil(count / PAGE);
  showPage();
}, PAGE_SECONDS * 1000);

function celebrate() {
  if (calm.matches) return;
  for (let i = 0; i < 120; i++) {
    const f = create('div', 'flake', document.body);
    f.style.cssText = `left:${Math.random() * 100}vw;background:${['#e6e600', '#1e3e67', '#ffffff', '#dc0a2d'][i % 4]};--dx:${Math.random() * 20 - 10}vw;--turn:${Math.random() * 1400 - 700}deg;animation-duration:${3 + Math.random() * 3}s;animation-delay:${Math.random() * 1.5}s`;
    f.addEventListener('animationend', () => f.remove());
  }
}

// ---------- Connection ----------

let lostTimer;
function connect() {
  const source = new EventSource('/api/live');
  source.onmessage = e => {
    clearTimeout(lostTimer);
    lostTimer = 0;
    $('lost').hidden = true;
    state = JSON.parse(e.data);
    draw();
  };
  source.onerror = () => {
    lostTimer ||= setTimeout(() => { $('lost').hidden = false; }, 4000);
    if (source.readyState === EventSource.CLOSED) setTimeout(connect, 2000);
  };
}

// ---------- Screen ----------

let mouseTimer;
addEventListener('mousemove', () => {
  document.body.classList.add('mouse');
  clearTimeout(mouseTimer);
  mouseTimer = setTimeout(() => document.body.classList.remove('mouse'), 3000);
});
const toggleFull = () => (document.fullscreenElement ? document.exitFullscreen() : document.documentElement.requestFullscreen()).catch(() => {});
$('full').addEventListener('click', toggleFull);
addEventListener('dblclick', e => e.target !== $('full') && toggleFull());
addEventListener('resize', draw);

document.fonts.addEventListener('loadingdone', draw); // text widths change with the font
connect();
