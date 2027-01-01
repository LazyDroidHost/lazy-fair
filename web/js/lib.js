// What all pages and games share.
import { html, render, useState, useEffect, useLayoutEffect, useRef, useMemo, useCallback } from './vendor-preact.js';
export { html, render, useState, useEffect, useLayoutEffect, useRef, useMemo, useCallback };

export const AVATARS = ('fox panda koala lion tiger-face frog monkey-face penguin owl unicorn octopus crab sloth hedgehog bear pig-face cow-face hamster rabbit-face cat-face ' +
  'dog-face front-facing-baby-chick turtle t-rex spouting-whale dolphin lobster flamingo parrot raccoon otter llama dragon-face robot ghost alien clown-face snowman ' +
  'jack-o-lantern honeybee snail butterfly blowfish shark beaver mouse-face wolf dodo mammoth bat seal skunk peacock giraffe zebra hippopotamus moose sauropod squid lady-beetle').split(' ');

export const pick = (list) => list[Math.floor(Math.random() * list.length)];
export const calm = () => matchMedia('(prefers-reduced-motion: reduce)').matches;
export const nth = (n) => n + (n % 100 > 10 && n % 100 < 14 ? 'th' : ['th', 'st', 'nd', 'rd'][n % 10] || 'th');
export const many = (n, one, more = one + 's') => `${n.toLocaleString('en-US')} ${n === 1 ? one : more}`;
export const seconds = (ms) => (ms / 1000).toFixed(3) + ' s';

// The browser's memory. It can be switched off, so nothing may depend on it.
const memory = {};
export const store = {
  get(key, otherwise) {
    try { return JSON.parse(localStorage.getItem('fair:' + key)) ?? otherwise; } catch { return memory[key] ?? otherwise; }
  },
  set(key, value) {
    memory[key] = value;
    try { localStorage.setItem('fair:' + key, JSON.stringify(value)); } catch { /* Then only until the page closes. */ }
  },
};

export async function api(path, body) {
  let answer;
  try {
    answer = await fetch(path, body && { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  } catch { throw new Error("The fair doesn't answer. Are you online?"); }
  const data = await answer.json().catch(() => ({}));
  if (!answer.ok) throw Object.assign(new Error(data.error || 'Something went wrong.'), { status: answer.status });
  return data;
}

// ---- Time. The clocks of phones differ, so everything goes by the one of the server.
let ahead = null;
export const clock = {
  heard(at) { ahead = ahead === null ? at - Date.now() : Math.max(ahead, at - Date.now()); },
  forget() { ahead = null; },
  now: () => Date.now() + (ahead || 0),
};

// useClock draws again and again until a time has come, and says what time it is.
export function useClock(until, every = 100) {
  const [, again] = useState(0);
  useEffect(() => {
    if (clock.now() >= until) return;
    const timer = setInterval(() => {
      again((n) => n + 1);
      if (clock.now() >= until) clearInterval(timer);
    }, every);
    return () => clearInterval(timer);
  }, [until]);
  return clock.now();
}

// useShow is true for a while after the key has changed, but not for somebody who has only just come.
export function useShow(key, ms) {
  const seen = useRef(key);
  const [ended, end] = useState(key);
  const on = key !== seen.current && ended !== key;
  useEffect(() => {
    if (key === seen.current) return;
    const timer = setTimeout(() => { seen.current = key; end(key); }, calm() ? 300 : ms);
    return () => clearTimeout(timer);
  }, [key]);
  return on;
}

// useDo does something when the key changes, but not at the start.
export function useDo(key, what) {
  const seen = useRef(key);
  useEffect(() => {
    if (seen.current !== key) { seen.current = key; what(); }
  }, [key]);
}

// ---- Sounds. They are made here, so there is nothing to download.
let audio;
let muted = store.get('muted', false);
addEventListener('pointerdown', () => {
  audio ||= new (window.AudioContext || window.webkitAudioContext)();
  if (audio.state === 'suspended') audio.resume();
}, { capture: true });

function tone(from, to, start, length, kind = 'triangle', loud = 0.16) {
  if (!audio || muted || audio.state !== 'running') return;
  const at = audio.currentTime + start, wave = audio.createOscillator(), level = audio.createGain();
  wave.type = kind;
  wave.frequency.setValueAtTime(from, at);
  wave.frequency.exponentialRampToValueAtTime(to, at + length);
  level.gain.setValueAtTime(0.0001, at);
  level.gain.exponentialRampToValueAtTime(loud, at + 0.01);
  level.gain.exponentialRampToValueAtTime(0.0001, at + length);
  wave.connect(level).connect(audio.destination);
  wave.start(at);
  wave.stop(at + length + 0.02);
}
export const sound = {
  pop: () => tone(420, 880, 0, 0.09),
  tick: () => tone(1500, 900, 0, 0.03, 'square', 0.05),
  knock: () => tone(220, 90, 0, 0.14, 'triangle', 0.3),
  go: () => { tone(660, 660, 0, 0.1); tone(990, 990, 0.1, 0.22); },
  buzz: () => { tone(190, 150, 0, 0.4, 'sawtooth', 0.2); tone(196, 146, 0, 0.4, 'square', 0.1); },
  win: () => [523, 659, 784, 1047].forEach((f, i) => tone(f, f, i * 0.11, i === 3 ? 0.5 : 0.16)),
  sad: () => { tone(330, 300, 0, 0.22); tone(262, 200, 0.22, 0.4); },
  hop: () => tone(300, 700, 0, 0.14, 'sine', 0.14),
  get muted() { return muted; },
  set muted(on) { muted = on; store.set('muted', on); },
};
export const shake = (ms) => { try { navigator.vibrate?.(ms); } catch { /* Not everywhere. */ } };

const COLORS = ['#ff5a5f', '#ffc933', '#2fb7a3', '#8a5cf0', '#ff7eb6', '#4fbdf0'];
export function confetti(pictures = ['i/star', 'i/balloon', 'i/candy']) {
  sound.win();
  if (calm()) return;
  const box = document.getElementById('confetti');
  for (let i = 0; i < 90; i++) {
    const bit = document.createElement(i % 6 ? 'i' : 'img');
    if (i % 6) bit.style.background = pick(COLORS);
    else bit.src = `/img/${pick(pictures)}.webp`;
    bit.style.left = Math.random() * 100 + 'vw';
    bit.style.setProperty('--sway', (Math.random() * 30 - 15) + 'vw');
    bit.style.setProperty('--turn', (Math.random() * 1400 - 700) + 'deg');
    bit.style.animationDuration = 2.2 + Math.random() * 2 + 's';
    bit.style.animationDelay = Math.random() * 0.6 + 's';
    bit.addEventListener('animationend', () => bit.remove());
    box.append(bit);
  }
}

// ---- Small things to build pages from.
export const Pic = ({ of, size, ...more }) => html`<img src=${`/img/${of}.webp`} alt="" draggable=${false} width=${size} height=${size} ...${more} />`;

export const Face = ({ who, size = 56, ...more }) => html`<${Pic} of=${'a/' + (who?.avatar || 'ghost')} size=${size} ...${more} />`;

export const Button = ({ kind = '', busy, children, ...more }) => html`<button type="button" class=${'btn ' + kind} disabled=${busy} ...${more}>${children}</button>`;

export function Dialog({ title, onClose, children, wide }) {
  const ref = useRef();
  useEffect(() => {
    const box = ref.current;
    box.showModal();
    return () => box.close();
  }, []);
  return html`<dialog ref=${ref} class=${wide ? 'wide' : ''} aria-label=${title} onCancel=${(e) => { e.preventDefault(); onClose(); }}
    onClick=${(e) => { if (e.target === ref.current) onClose(); }}>
    <div class="inside">
      <header><h2>${title}</h2><button type="button" class="close" aria-label="Close" onClick=${onClose}>×</button></header>
      ${children}
    </div>
  </dialog>`;
}

export function Stepper({ label, value, onChange, least = 1, most = 99 }) {
  const set = (n) => { sound.pop(); onChange(Math.min(most, Math.max(least, n))); };
  return html`<div class="stepper" role="group" aria-label=${label}>
    <button type="button" aria-label="Less" disabled=${value <= least} onClick=${() => set(value - 1)}>−</button>
    <output>${value}</output>
    <button type="button" aria-label="More" disabled=${value >= most} onClick=${() => set(value + 1)}>+</button>
  </div>`;
}

export const Switch = ({ on, onChange, children }) => html`<label class="switch">
  <input type="checkbox" role="switch" checked=${on} onChange=${(e) => { sound.pop(); onChange(e.target.checked); }} /><span class="knob"></span><span>${children}</span></label>`;

// Choice is a row of buttons of which one is chosen.
export const Choice = ({ label, value, options, onChange }) => html`<div class="choice" role="radiogroup" aria-label=${label}>
  ${options.map(([key, text]) => html`<button type="button" role="radio" aria-checked=${key === value} onClick=${() => { sound.pop(); onChange(key); }}>${text}</button>`)}
</div>`;

// Countdown is a bar that gets shorter until the time is over.
export function Countdown({ view }) {
  const now = useClock(view.endsAt);
  const all = view.endsAt - view.openAt, left = Math.min(all, Math.max(0, view.endsAt - now));
  const last = Math.ceil(left / 1000);
  useDo(last, () => { if (last <= 5 && last > 0) sound.tick(); });
  return html`<div class="timer" role="timer"><div style=${{ transform: `scaleX(${left / all})` }} class=${last <= Math.min(5, all / 2000) ? 'hurry' : ''}></div><b>${last}</b></div>`;
}

// StartOver is at the end of each booth, for the host. With a question, it asks that first.
export const StartOver = ({ sure, onClick, kind = 'small plain', children }) => html`<div class="row middle">${children}<${Button} kind=${kind} onClick=${() => { if (!sure || confirm(sure)) { sound.pop(); onClick(); } }}>Start over<//></div>`;

export const Waiting = ({ of = 'i/hourglass-not-done', title, children }) => html`<div class="waiting">
  <${Pic} of=${of} size="150" class="bob" /><h2>${title}</h2>${children && html`<p>${children}</p>`}</div>`;

export const medal = (i) => i < 3 ? html`<${Pic} of=${['i/1st-place-medal', 'i/2nd-place-medal', 'i/3rd-place-medal'][i]} size="40" />` : html`<b class="place">${i + 1}</b>`;

// places gives equal scores the same place: 1, 1, 3.
export const places = (list) => list.map((one) => ({ ...one, place: 1 + list.findIndex((other) => other.score === one.score) }));

// Podium is the end of a game. It gets everybody with their score, the best first. Equal scores share a step.
export function Podium({ room, people }) {
  const all = places(people), mine = all.find((p) => p.id === room.me);
  const steps = [2, 1, 3].map((place) => [place, all.filter((p) => p.score > 0 && p.place === place)]).filter(([, on]) => on.length);
  if (!steps.length) return html`<${Waiting} of="i/loudly-crying-face" title="Nobody got a point">There is always a next time.<//>`;
  return html`<div class="podium">${steps.map(([place, on]) => html`<div class=${'step p' + (place - 1)} key=${place}>
      <div class="ontop">${on.slice(0, 4).map((p) => html`<${Face} key=${p.id} who=${room.who(p.id)} size=${on.length > 1 ? 58 : place === 1 ? 116 : 84} class="bob" />`)}</div>
      ${on.slice(0, on.length > 4 ? 3 : 4).map((p) => html`<b key=${p.id}>${room.who(p.id).name}</b>`)}${on.length > 4 && html`<b>and ${on.length - 3} more</b>`}
      <div class="block"><${Pic} of=${['i/1st-place-medal', 'i/2nd-place-medal', 'i/3rd-place-medal'][place - 1]} size="150" class="medal" /><span>${on[0].score.toLocaleString('en-US')}</span></div></div>`)}</div>
    ${mine && html`<p class="lead center">${!mine.score ? 'No points this time.' : mine.place > 1 ? `You came ${nth(mine.place)}.` : all.filter((p) => p.place === 1).length > 1 ? 'You won, side by side!' : 'You won! Take a bow.'}</p>`}`;
}

export async function copy(text, say) {
  try { await navigator.clipboard.writeText(text); say('Copied.'); } catch { prompt('Copy this:', text); }
}

// The big wheel, with up to ten people in its cabins.
export function FerrisWheel({ riders, me, onHop }) {
  const cabins = 10;
  const spokes = [...Array(cabins).keys()];
  return html`<div class="ferris">
    <svg viewBox="0 0 400 430" aria-hidden="true">
      <path d="M200 200L112 424M200 200l88 224" class="legs" />
      <path d="M90 426h220" class="legs" />
    </svg>
    <div class="turning">
      <svg viewBox="0 0 400 400" aria-hidden="true">
        <circle cx="200" cy="200" r="160" class="rim" /><circle cx="200" cy="200" r="118" class="rim thin" />
        ${spokes.map((i) => html`<path d="M200 200V40" class="spoke" transform=${`rotate(${i * 36} 200 200)`} />`)}
        ${spokes.map((i) => html`<circle cx="200" cy="40" r="5" class=${'bulb b' + i % 2} transform=${`rotate(${i * 36 + 18} 200 200)`} />`)}
        <circle cx="200" cy="200" r="24" class="hub" />
      </svg>
      ${spokes.map((i) => {
        const angle = (i * 36 - 90) * Math.PI / 180;
        const who = riders[i];
        return html`<div class="cabin" style=${{ left: 50 + 40 * Math.cos(angle) + '%', top: 50 + 40 * Math.sin(angle) + '%' }}>
          <div class=${'seat s' + i % 5}>${who && html`<${Face} who=${who} size="64" data-hop=${who.id} class=${who.on === false ? 'away' : ''}
            onClick=${who.id && who.id === me ? onHop : undefined} />`}</div></div>`;
      })}
    </div>
  </div>`;
}
