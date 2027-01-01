// Times are integers in hundredths of a second. parseTime follows the same
// rules as ParseTime in internal/race/time.go.

export function parseTime(text) {
  const s = text.trim();
  let min = '', sec, hun;
  if (/^\d{3,6}$/.test(s)) {
    hun = s.slice(-2);
    sec = s.slice(0, -2).slice(-2);
    min = s.slice(0, -4);
  } else {
    const m = s.match(/^(?:(\d{1,2}):)?(\d{1,3})(?:[.,](\d{1,2}))?$/);
    if (!m || (!m[1] && !m[3])) return null;
    min = m[1] ?? '';
    sec = m[2];
    hun = (m[3] ?? '').padEnd(2, '0');
  }
  const time = min * 6000 + sec * 100 + +hun;
  return (min !== '' && +sec > 59) || time === 0 || time > 360000 ? null : time;
}

const two = n => String(n).padStart(2, '0');

export function formatTime(t) {
  const h = Math.round(t);
  return `${Math.floor(h / 6000)}:${two(Math.floor(h / 100) % 60)},${two(h % 100)}`;
}

export function formatSeconds(t) {
  return (Math.round(Math.abs(t)) / 100).toFixed(2).replace('.', ',');
}

export function formatDifference(t) {
  const s = formatSeconds(t);
  return (s === '0,00' ? '±' : t < 0 ? '−' : '+') + s;
}
