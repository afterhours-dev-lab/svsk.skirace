import { parseTime, formatTime, formatSeconds, formatDifference } from './time.js';

const $ = id => document.getElementById(id);
const esc = s => String(s).replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`);
const STATUS = { dns: 'nicht gestartet', dnf: 'ausgeschieden', dsq: 'disqualifiziert' };
const SHORT = { n: 'dns', a: 'dnf', d: 'dsq' };
const COLORS = ['#2a78d6', '#c2570c', '#0f8a5f', '#6a4bc4', '#c43d86', '#7a6a00', '#00808c', '#8a4a2b', '#4a5a72', '#4f7f1d'];
const TABS = ['zeiten', 'teams', 'rennen', 'ergebnis'];

let S;              // last state from the server; S.race holds local changes
let dirty = false;  // S.race has changes the server does not know
let saving = null;  // running save, if any
let failing = false; // the last attempt to save failed and is being retried

// ---------- Server ----------

class ApiError extends Error {
  constructor(message, status) { super(message); this.status = status; }
}

async function api(method, path, body) {
  let res;
  try {
    res = await fetch(path, { method, body: typeof body === 'string' || !body ? body : JSON.stringify(body) });
  } catch {
    throw new ApiError('Das Programm ist nicht erreichbar.', 0);
  }
  const data = await res.json().catch(() => ({ error: 'Unerwartete Antwort des Programms.' }));
  if (!res.ok) throw new ApiError(data.error, res.status);
  return data;
}

function changed() {
  dirty = true;
  pad();
  saving ??= save().finally(() => { saving = null; });
}

// save sends the race until nothing is left to send. While the program cannot
// be reached or cannot write, the changes stay in the page and are retried.
async function save() {
  while (dirty) {
    dirty = false;
    showSaved();
    try {
      const next = await api('PUT', '/api/race', { rev: S.rev, race: S.race });
      if (dirty) next.race = S.race;
      S = next;
      failing = false;
      $('offline').hidden = true;
      showSaved();
      refresh();
    } catch (e) {
      if (e.status === 0 || e.status === 500) {
        dirty = failing = true;
        $('offline').hidden = e.status !== 0;
        if (e.status === 500) toast(e.message, true);
        showSaved(true);
        await new Promise(r => setTimeout(r, 2000));
        continue;
      }
      toast(e.message, true);
      dirty = failing = false;
      $('offline').hidden = true;
      S = await reload();
      render();
    }
  }
}

async function reload() {
  for (;;) {
    try {
      return await api('GET', '/api/state');
    } catch {
      await new Promise(r => setTimeout(r, 2000));
    }
  }
}

// settle takes over a value still being typed and waits until it is saved. It
// returns false if saving is not possible at the moment.
async function settle() {
  document.activeElement?.blur();
  if (failing) {
    toast('Das geht erst, wenn wieder gespeichert werden kann.', true);
    return false;
  }
  await saving;
  return true;
}

// act runs a server action that replaces the whole state.
async function act(method, path, body) {
  if (!await settle()) return false;
  try {
    S = await api(method, path, body);
    render();
    return true;
  } catch (e) {
    toast(e.message, true);
    return false;
  }
}

// pad mirrors Race.Normalize, so new fields exist before the server answers.
function pad() {
  const r = S.race;
  for (const t of r.teams) {
    t.racers ??= [];
    while (t.racers.length < r.racersPerTeam) t.racers.push({ name: '', runs: [] });
    for (const p of t.racers) {
      p.runs ??= [];
      while (p.runs.length < r.runsPerRacer) p.runs.push({ status: '', time: 0 });
    }
  }
}

// ---------- Messages ----------

let toastTimer;
function toast(text, bad = false) {
  $('toast').textContent = text;
  $('toast').className = bad ? 'on bad' : 'on';
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { $('toast').className = ''; }, bad ? 7000 : 3500);
}

function showSaved(failed = false) {
  const at = new Date(S.savedAt).toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
  $('saved').textContent = failed ? 'Nicht gespeichert' : `Gespeichert um ${at}`;
  $('saved').className = failed ? 'bad' : '';
  $('undo').disabled = !S.canUndo && !dirty;
}

// ask shows a dialog and resolves to the value of the clicked button, or ''.
// An input with the name "text" is returned in the second element.
function ask(html, buttons) {
  const d = $('dialog');
  d.innerHTML = `<form method="dialog">${html}<div class="bar">${buttons.map(([value, label, cls = '']) =>
    `<button value="${value}" class="${cls}" ${value ? '' : 'formnovalidate'}>${label}</button>`).join('')}</div></form>`;
  d.returnValue = '';
  d.showModal();
  return new Promise(done => d.addEventListener('close', () =>
    done([d.returnValue, d.querySelector('[name=text]')?.value.trim()]), { once: true }));
}

// ---------- Backup ----------

const stamp = () => {
  const d = new Date(), p = n => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}_${p(d.getHours())}-${p(d.getMinutes())}-${p(d.getSeconds())}`;
};
const fileName = ext => `${S.race.name.replace(/[^\p{L}\p{N}]+/gu, '-').replace(/^-|-$/g, '') || 'Rennen'}_${stamp()}.${ext}`;

function download(name, type, text) {
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([text], { type }));
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 10000);
}

// exportBackup uses the data in the page, so it works without the server.
function exportBackup() {
  document.activeElement?.blur();
  const file = { format: 'svsk-skirennen', version: 1, savedAt: new Date().toISOString(), race: S.race };
  const name = fileName('json');
  download(name, 'application/json', JSON.stringify(file, null, 2));
  const invalid = document.querySelectorAll('[aria-invalid=true]').length;
  if (invalid) toast('Gesichert, aber ohne die rot markierten Eingaben. Bitte korrigieren und noch einmal sichern.', true);
  else toast(`Sicherung „${name}“ liegt im Download-Ordner.`);
}

const describe = s => `${s.teams} Teams, ${s.runsEntered} von ${s.runsTotal} Läufen, Stand ${new Date(s.savedAt).toLocaleString('de-DE', { dateStyle: 'medium', timeStyle: 'medium' })}`;

async function importBackup(file) {
  let text, p;
  try {
    text = await file.text();
    if (!text) throw new Error('Die Datei ist leer.');
    if (!await settle()) return;
    p = await api('POST', '/api/import/preview', text);
  } catch (e) {
    toast(e.message, true);
    return;
  }
  const incoming = `<h2>Sicherung laden</h2><p>In der Datei: <b>${esc(p.incoming.name)}</b><br>${describe(p.incoming)}</p>`;
  const [choice] = p.existing
    ? await ask(`${incoming}<p>Dieses Rennen gibt es schon: <b>${esc(p.existing.name)}</b><br>${describe(p.existing)}</p>
        <p>Beim Ersetzen wird der jetzige Stand vorher gesichert und lässt sich mit „Rückgängig“ zurückholen.</p>`,
      [['copy', 'Als Kopie laden', 'main'], ['replace', 'Jetzigen Stand ersetzen', 'danger'], ['', 'Abbrechen']])
    : await ask(incoming, [['copy', 'Laden', 'main'], ['', 'Abbrechen']]);
  if (choice && await act('POST', '/api/import' + (choice === 'replace' ? '?replace=1' : ''), text)) {
    toast(`„${S.race.name}“ ist geladen.`);
  }
}

function exportCSV() {
  const r = S.race;
  const cell = v => {
    const s = String(v);
    return `"${(/^[=+@\t-]/.test(s) && !/^[+-]?\d+(,\d+)?$/.test(s) ? "'" + s : s).replaceAll('"', '""')}"`;
  };
  const runs = [...Array(r.runsPerRacer).keys()];
  const lines = [['Platz', 'Team', 'Teamschnitt', 'Abstand (s)', 'Streuung (s)', 'Nr.', 'Starter', ...runs.map(k => `Lauf ${k + 1}`)]];
  for (const e of S.standings.entries ?? []) {
    const t = r.teams.find(t => t.id === e.teamId);
    if (!t) continue;
    t.racers.slice(0, r.racersPerTeam).forEach((p, i) => lines.push([
      e.rank || '', t.name, e.hasAverage ? formatTime(e.average) : '',
      e.hasAverage ? formatDifference(e.difference).replace('−', '-').replace('±', '') : '',
      e.hasAverage ? formatSeconds(e.spread) : '', i + 1, p.name, ...runs.map(k => runText(p.runs[k]))]));
  }
  download(fileName('csv'), 'text/csv', '\ufeff' + lines.map(l => l.map(cell).join(';')).join('\r\n'));
}

// ---------- Views ----------

const runText = run => run.status === 'ok' ? formatTime(run.time) : STATUS[run.status] ?? '';
const tab = () => TABS.includes(location.hash.slice(1)) ? location.hash.slice(1) : TABS[0];

function render() {
  pad();
  $('races').innerHTML = S.races.map(r => `<option value="${r.id}" ${r.id === S.race.id ? 'selected' : ''}>${esc(r.name)}</option>`).join('');
  $('warnings').hidden = !S.warnings.length;
  $('warnings').textContent = S.warnings.join(' ');
  for (const a of document.querySelectorAll('nav a')) {
    a.hash === '#' + tab() ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current');
  }
  $('view').innerHTML = { zeiten: viewTimes, teams: viewTeams, rennen: viewRace, ergebnis: viewResult }[tab()]();
  showSaved();
  refresh();
}

// refresh updates calculated values without touching fields being edited.
function refresh() {
  for (const o of $('races').options) {
    const r = S.races.find(r => r.id === o.value);
    if (r) o.textContent = r.name;
  }
  if (tab() === 'zeiten') {
    const box = $('standings');
    if (box) box.innerHTML = standings();
    markOdd();
  }
  if (tab() === 'ergebnis') $('view').innerHTML = viewResult();
}

function progress() {
  const s = S.standings;
  return s.complete ? `Endstand nach ${s.runsTotal} Läufen` : `Vorläufig, ${s.runsEntered} von ${s.runsTotal} Läufen`;
}

function viewTimes() {
  const r = S.race, runs = [...Array(r.runsPerRacer).keys()];
  if (!r.teams.length) return '<p class="hint">Es gibt noch keine Teams. Lege sie unter <a href="#teams">Teams</a> an.</p>';
  return `<div class="times"><section>
    <p class="hint">Zeit als 1:12,34 oder einfach 11234 eingeben. Enter springt zum nächsten Starter. Ohne Zeit: n = nicht gestartet, a = ausgeschieden, d = disqualifiziert.</p>
    <table class="grid"><thead><tr><th>Starter</th>${runs.map(k => `<th>Lauf ${k + 1}</th>`).join('')}</tr></thead>
    ${r.teams.map((t, i) => `<tbody style="--c:${t.color}"><tr class="team"><th colspan="${runs.length + 1}">${esc(t.name || `Team ${i + 1}`)}</th></tr>
      ${t.racers.slice(0, r.racersPerTeam).map((p, j) => `<tr><td class="who"><b>${j + 1}</b>${esc(p.name)}</td>${runs.map(k => {
        const run = p.runs[k], at = `data-run="${i},${j},${k}"`, label = esc(`${t.name}, Starter ${j + 1} ${p.name}, Lauf ${k + 1}`);
        return `<td><div class="cell"><input ${at} aria-label="${label}" autocomplete="off" value="${runText(run)}" class="${STATUS[run.status] ? 'out' : ''}">
          <select ${at} tabindex="-1" aria-label="Status: ${label}"><option value="" hidden></option><option value="open">Leeren</option>${Object.entries(STATUS).map(([v, l]) => `<option value="${v}">${l}</option>`).join('')}</select></div><span class="note"></span></td>`;
      }).join('')}</tr>`).join('')}</tbody>`).join('')}</table></section>
    <aside id="standings"></aside></div>`;
}

const teamOf = e => S.race.teams.find(t => t.id === e.teamId) ?? { name: '', color: '#888888' };

function standings() {
  const s = S.standings;
  return `<div class="avg"><span>Gesamtschnitt</span><b>${s.hasAverage ? formatTime(s.average) : '–'}</b></div>
    <p>${progress()}${s.ranked || !s.runsEntered ? '' : '<br><small>Plätze gibt es, sobald 3 Teams eine Zeit haben. Bei zwei Teams wären immer beide gleich weit vom Schnitt entfernt.</small>'}</p>
    <table><thead><tr><th>Platz</th><th>Team</th><th class="num">Schnitt</th><th class="num">Abstand</th></tr></thead><tbody>${(s.entries ?? []).map(e => `
      <tr style="--c:${teamOf(e).color}"><td>${e.rank || '–'}</td><td><span class="dot"></span>${esc(teamOf(e).name)}</td>
      <td class="num">${e.hasAverage ? formatTime(e.average) : ''}</td><td class="num diff">${e.rank ? formatDifference(e.difference) : ''}</td></tr>`).join('')}</tbody></table>`;
}

// markOdd points out times far from the median, which are usually typos.
function markOdd() {
  const r = S.race;
  const all = r.teams.flatMap(t => t.racers.slice(0, r.racersPerTeam).flatMap(p => p.runs.slice(0, r.runsPerRacer)))
    .filter(x => x.status === 'ok').map(x => x.time).sort((a, b) => a - b);
  const mid = all[Math.floor(all.length / 2)];
  for (const el of document.querySelectorAll('input[data-run]')) {
    if (el.getAttribute('aria-invalid') === 'true') continue;
    const run = runAt(el);
    const odd = all.length >= 4 && run.status === 'ok' && (run.time < mid * .6 || run.time > mid * 1.6);
    el.classList.toggle('odd', odd);
    setNote(el, odd ? 'Ungewöhnliche Zeit, bitte prüfen' : '');
  }
}

function setNote(el, text, bad = false) {
  const note = el.closest('td').querySelector('.note');
  note.textContent = text;
  note.className = bad ? 'note bad' : 'note';
}

function viewTeams() {
  const r = S.race;
  return `<p class="hint">Die Nummer vor dem Namen ist die Startnummer im Team. Sie erscheint in der Live-Ansicht.</p>
    <div class="teams">${r.teams.map((t, i) => `<section class="card" style="--c:${t.color}"><div class="top">
      <input data-team="${i}" data-key="name" value="${esc(t.name)}" maxlength="80" aria-label="Name von Team ${i + 1}">
      <input data-team="${i}" data-key="color" type="color" value="${t.color}" aria-label="Farbe von Team ${i + 1}"></div>
      ${t.racers.slice(0, r.racersPerTeam).map((p, j) => `<label><b>${j + 1}</b><input data-racer="${i},${j}" value="${esc(p.name)}" maxlength="80" placeholder="Name" aria-label="Starter ${j + 1}"></label>`).join('')}
      <button class="danger" data-remove="${i}">Team löschen</button></section>`).join('')}</div>
    <button class="main" id="addTeam">Team hinzufügen</button>`;
}

function viewRace() {
  const r = S.race;
  const radio = (name, value, label) => `<label><input type="radio" name="${name}" value="${value}" ${r[name] === value ? 'checked' : ''}>${label}</label>`;
  return `<form class="set" id="settings">
    <label>Name des Rennens<input name="name" value="${esc(r.name)}" maxlength="80"></label>
    <fieldset><legend>Darstellung der Live-Ansicht</legend>${radio('sky', 'day', 'Tagrennen')}${radio('sky', 'night', 'Nachtrennen')}</fieldset>
    <div class="pair"><label>Starter pro Team<input name="racersPerTeam" type="number" min="1" max="20" value="${r.racersPerTeam}"></label>
    <label>Läufe pro Starter<input name="runsPerRacer" type="number" min="1" max="10" value="${r.runsPerRacer}"></label></div>
    <small>Beim Verringern werden überzählige Starter und Läufe nur ausgeblendet. Beim Erhöhen erscheinen sie wieder.</small>
    <fieldset><legend>Wenn jemand nicht startet, ausscheidet oder disqualifiziert wird</legend>
      ${radio('missingRule', 'exclude', 'Lauf zählt nicht mit')}${radio('missingRule', 'penalty', 'Lauf zählt mit Strafzeit')}${radio('missingRule', 'unranked', 'Team fällt aus der Wertung')}</fieldset>
    <label>Strafzeit<input name="penaltyTime" value="${r.penaltyTime ? formatTime(r.penaltyTime) : ''}" placeholder="z. B. 2:00,00"></label>
    </form>
    <div class="bar"><button class="danger" id="delete">Dieses Rennen löschen</button></div>
    <p class="hint">Alle Rennen und automatischen Sicherungen liegen in diesem Ordner:<br><b>${esc(S.dataDir)}</b></p>`;
}

// award renders the controls for the award ceremony in the live view.
function award() {
  const ranked = (S.standings.entries ?? []).filter(e => e.rank);
  const names = rank => ranked.filter(e => e.rank === rank).map(e => esc(teamOf(e).name)).join(' und ');
  if (!S.reveal) {
    return `<section class="award"><h2>Siegerehrung</h2><p>Verdeckt in der Live-Ansicht alle Teams und deckt sie vom letzten bis zum ersten Platz auf.</p>
      <div class="bar"><button id="awardStart" ${ranked.length ? '' : 'disabled'}>Siegerehrung starten</button></div></section>`;
  }
  const next = ranked.filter(e => e.rank < S.reveal).at(-1)?.rank;
  return `<section class="award"><h2>Siegerehrung läuft</h2>
    <p>${next ? `Als Nächstes: <b>Platz ${next}, ${names(next)}</b>` : `Alle Plätze sind aufgedeckt. Sieger: <b>${names(1)}</b>`}</p>
    <div class="bar">${next ? `<button id="awardNext" class="main">Platz ${next} aufdecken</button>` : ''}<button id="awardStop">Siegerehrung beenden</button></div></section>`;
}

function viewResult() {
  const s = S.standings;
  return `<div class="result"><h2>${esc(S.race.name)}</h2>
    <p class="big">${progress()}. Gesamtschnitt: <b>${s.hasAverage ? formatTime(s.average) : '–'}</b></p>
    ${award()}
    <div class="bar"><button id="print">Drucken</button><button id="csv">Für Excel speichern (CSV)</button></div>
    <table><thead><tr><th>Platz</th><th>Team</th><th>Starter</th><th class="num">Teamschnitt</th><th class="num">Abstand</th><th class="num">Streuung</th></tr></thead><tbody>${(s.entries ?? []).map(e => {
      const t = teamOf(e);
      return `<tr class="${e.rank === 1 ? 'win' : ''}" style="--c:${t.color}"><td>${e.rank || '–'}</td><td><span class="dot"></span>${esc(t.name)}</td>
        <td>${(t.racers ?? []).slice(0, S.race.racersPerTeam).map(p => esc(p.name)).filter(Boolean).join(', ')}</td>
        <td class="num">${e.hasAverage ? formatTime(e.average) : '–'}</td><td class="num">${e.rank ? formatDifference(e.difference) + ' s' : '–'}</td><td class="num">${e.hasAverage ? formatSeconds(e.spread) + ' s' : '–'}</td></tr>`;
    }).join('')}</tbody></table></div>`;
}

// ---------- Input ----------

function runAt(el) {
  const [i, j, k] = el.dataset.run.split(',');
  return S.race.teams[i].racers[j].runs[k];
}

function setRun(el, status, time = 0) {
  const run = runAt(el);
  el.value = runText({ status, time });
  el.classList.toggle('out', status in STATUS);
  el.removeAttribute('aria-invalid');
  setNote(el, '');
  if (run.status !== status || run.time !== time) {
    Object.assign(run, { status, time });
    changed();
  }
}

function enterRun(el) {
  const text = el.value.trim().toLowerCase();
  const status = SHORT[text] ?? Object.keys(STATUS).find(k => STATUS[k] === text);
  if (!text) return setRun(el, '');
  if (status) return setRun(el, status);
  const time = parseTime(text);
  if (time) return setRun(el, 'ok', time);
  el.setAttribute('aria-invalid', 'true');
  setNote(el, 'Nicht lesbar, nicht gespeichert', true);
}

$('view').addEventListener('change', e => {
  const el = e.target, r = S.race;
  if (el.matches('input[data-run]')) return enterRun(el);
  if (el.matches('select[data-run]')) {
    setRun(el.previousElementSibling, el.value === 'open' ? '' : el.value);
    el.value = '';
  } else if (el.dataset.team) {
    r.teams[el.dataset.team][el.dataset.key] = el.value;
    el.closest('.card').style.setProperty('--c', r.teams[el.dataset.team].color);
    changed();
  } else if (el.dataset.racer) {
    const [i, j] = el.dataset.racer.split(',');
    r.teams[i].racers[j].name = el.value;
    changed();
  } else if (el.form?.id === 'settings') changeSetting(el);
});

async function changeSetting(el) {
  const r = S.race;
  if (el.type === 'number') {
    if (!el.value || !el.checkValidity()) {
      toast(`Bitte eine ganze Zahl von ${el.min} bis ${el.max} eingeben.`, true);
      el.value = r[el.name];
      return;
    }
    r[el.name] = +el.value;
  } else if (el.name === 'penaltyTime') {
    const time = el.value.trim() ? parseTime(el.value) : 0;
    if (time === null || (!time && r.missingRule === 'penalty')) {
      toast('Bitte eine Strafzeit wie 2:00,00 eingeben.', true);
      el.value = r.penaltyTime ? formatTime(r.penaltyTime) : '';
      return;
    }
    r.penaltyTime = time;
    el.value = time ? formatTime(time) : '';
  } else if (el.name === 'missingRule' && el.value === 'penalty' && !r.penaltyTime) {
    const [ok, text] = await ask('<h2>Strafzeit festlegen</h2><p>Diese Zeit zählt für jeden fehlenden Lauf.</p><input name="text" required placeholder="z. B. 2:00,00" aria-label="Strafzeit">', [['ok', 'Übernehmen', 'main'], ['', 'Abbrechen']]);
    const time = ok && parseTime(text);
    if (ok && !time) toast('Die Strafzeit war nicht lesbar.', true);
    if (!time) return render();
    Object.assign(r, { missingRule: 'penalty', penaltyTime: time });
    render();
  } else if (el.name === 'name' && !el.value.trim()) {
    toast('Das Rennen braucht einen Namen.', true);
    el.value = r.name;
    return;
  } else {
    r[el.name] = el.value;
  }
  changed();
}

// Enter and the arrow keys move within a run first, then on to the next run,
// which is the order in which racers come down.
$('view').addEventListener('keydown', e => {
  const el = e.target;
  if (!el.matches('input[data-run]') || !['Enter', 'ArrowDown', 'ArrowUp', 'Escape'].includes(e.key)) return;
  e.preventDefault();
  if (e.key === 'Escape') {
    const run = runAt(el);
    setRun(el, run.status, run.time);
    markOdd();
    return el.select();
  }
  if (e.key === 'Enter') {
    enterRun(el);
    if (el.getAttribute('aria-invalid') === 'true') return el.select();
  }
  const order = [...document.querySelectorAll('input[data-run]')].sort((a, b) => a.dataset.run.split(',')[2] - b.dataset.run.split(',')[2]);
  order[order.indexOf(el) + (e.key === 'ArrowUp' ? -1 : 1)]?.focus();
});
$('view').addEventListener('focusin', e => e.target.matches('input[data-run]') && e.target.select());
$('view').addEventListener('submit', e => e.preventDefault());

const newTeamID = () => [...crypto.getRandomValues(new Uint8Array(8))].map(b => b.toString(16).padStart(2, '0')).join('');

$('view').addEventListener('click', async e => {
  const el = e.target.closest('button');
  if (!el) return;
  const r = S.race;
  if (el.id === 'addTeam') {
    if (r.teams.length >= 30) return toast('Es sind höchstens 30 Teams möglich.', true);
    const free = COLORS.find(c => !r.teams.some(t => t.color === c)) ?? COLORS[r.teams.length % COLORS.length];
    const names = new Set(r.teams.map(t => t.name));
    let n = r.teams.length + 1;
    while (names.has(`Team ${n}`)) n++;
    r.teams.push({ id: newTeamID(), name: `Team ${n}`, color: free, racers: [] });
    changed();
    render();
    document.querySelector('.card:last-child input').select();
  } else if (el.dataset.remove) {
    const t = r.teams[el.dataset.remove];
    const times = t.racers.flatMap(p => p.runs).filter(x => x.status).length;
    if (times) {
      const [ok] = await ask(`<h2>${esc(t.name)} löschen?</h2><p>Für das Team sind schon ${times} Läufe eingetragen. „Rückgängig“ holt es zurück.</p>`, [['ok', 'Team löschen', 'danger'], ['', 'Abbrechen']]);
      if (!ok) return;
    }
    S.race.teams = S.race.teams.filter(x => x.id !== t.id);
    changed();
    render();
  } else if (el.id === 'delete') {
    const [ok] = await ask(`<h2>„${esc(r.name)}“ löschen?</h2><p>Der letzte Stand bleibt als Datei im Ordner „sicherungen“ erhalten und lässt sich von dort wieder laden.</p>`, [['ok', 'Rennen löschen', 'danger'], ['', 'Abbrechen']]);
    if (ok && await act('DELETE', `/api/races/${r.id}`)) toast('Das Rennen ist gelöscht.');
  } else if (el.id === 'awardStart') {
    if (!S.standings.complete) {
      const [ok] = await ask('<h2>Es fehlen noch Läufe</h2><p>Die Rangliste ist noch vorläufig. Siegerehrung trotzdem starten?</p>', [['ok', 'Trotzdem starten', 'danger'], ['', 'Abbrechen']]);
      if (!ok) return;
    }
    await act('POST', '/api/reveal/start');
  } else if (el.id === 'awardNext') await act('POST', '/api/reveal/next');
  else if (el.id === 'awardStop') await act('POST', '/api/reveal/stop');
  else if (el.id === 'print') print();
  else if (el.id === 'csv') exportCSV();
});

$('races').addEventListener('change', async e => {
  if (!await act('POST', `/api/races/${e.target.value}/select`)) render();
});
$('new').addEventListener('click', async () => {
  const [ok, name] = await ask('<h2>Neues Rennen</h2><input name="text" required maxlength="80" placeholder="Name des Rennens" aria-label="Name des Rennens">', [['ok', 'Anlegen', 'main'], ['', 'Abbrechen']]);
  if (ok && name && await act('POST', '/api/races', { name })) location.hash = '#rennen';
});
$('undo').addEventListener('click', async () => {
  if (await act('POST', '/api/undo')) toast('Die letzte Änderung ist zurückgenommen.');
});
$('export').addEventListener('click', exportBackup);
$('import').addEventListener('click', () => { document.activeElement?.blur(); $('file').click(); });
$('file').addEventListener('change', async e => {
  const file = e.target.files[0];
  if (file) await importBackup(file);
  e.target.value = '';
});
addEventListener('hashchange', render);
addEventListener('beforeunload', e => { if (dirty || saving) e.preventDefault(); });

S = await api('GET', '/api/state');
render();
