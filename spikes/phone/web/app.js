const audio = document.getElementById('a');
const text = document.getElementById('text');
const logBox = document.getElementById('log');
const state = { mode: 'chapters', sound: 'rain', ch: 1, liveStart: 0 };
const words = {};
let shown = 0, lit = -1;

function log(msg) {
  const where = document.visibilityState === 'hidden' ? 'locked/background' : 'on screen';
  const line = `${msg} | ${state.mode} ${state.sound} ch${state.ch} t=${audio.currentTime.toFixed(1)} | ${where}`;
  const stamped = `${new Date().toLocaleTimeString()} ${line}`;
  logBox.textContent = stamped + '\n' + logBox.textContent;
  fetch('log', { method: 'POST', body: JSON.stringify({ msg: line }) }).catch(() => {});
}

function url() {
  return state.mode === 'live'
    ? `live/${state.sound}/${state.liveStart}/index.m3u8`
    : `audio/${state.sound}/ch${state.ch}.m3u8`;
}

function load(at = 0, play = false) {
  audio.src = url();
  if (at) audio.addEventListener('loadedmetadata', () => { audio.currentTime = at; }, { once: true });
  // play() must run in the same task as the event that asked for it, or iOS refuses while locked.
  if (play) audio.play().catch((e) => log('play refused: ' + e.name));
  metadata();
}

function show(ch) {
  if (shown === ch || !words[ch]) return;
  shown = ch; lit = -1;
  text.replaceChildren(...words[ch].flatMap((w) => {
    const s = document.createElement('span');
    s.textContent = w.w;
    return [s, ' '];
  }));
}

// In the growing stream the two chapters simply alternate.
function position() {
  if (state.mode !== 'live') return { ch: state.ch, t: audio.currentTime };
  const d1 = words.d[1], d2 = words.d[2];
  const t = audio.currentTime % (d1 + d2);
  return t < d1 ? { ch: 1, t } : { ch: 2, t: t - d1 };
}

function tick() {
  if (words.d) {
    const p = position();
    show(p.ch);
    const i = words[p.ch].findLastIndex((w) => w.s <= p.t);
    if (i !== lit) {
      text.children[lit]?.classList.remove('on');
      text.children[i]?.classList.add('on');
      lit = i;
    }
  }
  requestAnimationFrame(tick);
}

function metadata() {
  if (!('mediaSession' in navigator)) return;
  navigator.mediaSession.metadata = new MediaMetadata({
    title: state.mode === 'live' ? 'Growing stream' : `Chapter ${state.ch}`,
    artist: 'Herman Melville', album: 'Moby-Dick',
  });
}

function goTo(ch, why) {
  state.ch = ch;
  load(0, true);
  log(why);
}

if ('mediaSession' in navigator) {
  const on = (name, fn) => { try { navigator.mediaSession.setActionHandler(name, fn); } catch {} };
  on('play', () => { log('lock-screen play'); audio.play().catch((e) => log('play refused: ' + e.name)); });
  on('pause', () => { log('lock-screen pause'); audio.pause(); });
  on('nexttrack', () => state.mode === 'chapters' && goTo(3 - state.ch, 'lock-screen next'));
  on('previoustrack', () => state.mode === 'chapters' && goTo(3 - state.ch, 'lock-screen previous'));
}

audio.addEventListener('ended', () => {
  log('ended');
  if (state.mode === 'chapters' && state.ch === 1) goTo(2, 'moving to chapter 2');
});
for (const name of ['playing', 'pause', 'stalled', 'waiting', 'error']) {
  audio.addEventListener(name, () => log(name === 'error' ? `error ${audio.error?.code} ${audio.error?.message}` : name));
}
document.addEventListener('visibilitychange', () => log('visibility changed'));

function press(group, button) {
  for (const b of group.children) b.setAttribute('aria-pressed', String(b === button));
}

document.getElementById('modes').addEventListener('click', (e) => {
  const b = e.target.closest('button'); if (!b) return;
  press(e.currentTarget, b);
  state.mode = b.dataset.mode; state.ch = 1; state.liveStart = Math.floor(Date.now() / 1000); shown = 0;
  load(0, true);
  log('test chosen');
});

document.getElementById('sounds').addEventListener('click', (e) => {
  const b = e.target.closest('button'); if (!b) return;
  press(e.currentTarget, b);
  const at = audio.currentTime, playing = !audio.paused;
  state.sound = b.dataset.sound;
  load(at, playing);
  log('background sound changed');
});

for (const b of document.querySelectorAll('[data-note]')) {
  b.addEventListener('click', () => log('NOTE: ' + b.dataset.note));
}
document.getElementById('copy').addEventListener('click', async (e) => {
  const report = `${navigator.userAgent}\nHome Screen app: ${!!navigator.standalone}\n${logBox.textContent}`;
  try { await navigator.clipboard.writeText(report); e.target.textContent = 'Copied'; }
  catch { getSelection().selectAllChildren(logBox); }
});

Promise.all([1, 2].map((n) => fetch(`audio/ch${n}.json`).then((r) => r.json()))).then(async ([a, b]) => {
  words[1] = a; words[2] = b;
  const length = async (n) => {
    const m3u8 = await (await fetch(`audio/off/ch${n}.m3u8`)).text();
    return [...m3u8.matchAll(/#EXTINF:([\d.]+)/g)].reduce((sum, x) => sum + Number(x[1]), 0);
  };
  words.d = { 1: await length(1), 2: await length(2) };
  load();
  log(`opened, home screen app: ${!!navigator.standalone}`);
  tick();
});
