import { html, useState, useEffect, useRef, useLayoutEffect, clock, calm, sound, confetti, many, Pic, Face, StartOver, Switch, Waiting } from '../lib.js';

const SPIN = 6500; // The server has the same number.
const COLORS = ['#ff5a5f', '#ffc933', '#2fb7a3', '#8a5cf0', '#ff7eb6', '#4fbdf0', '#ff914d', '#7cc55a'];

function slice(i, n) {
  const at = (part) => { const a = (part / n) * 2 * Math.PI; return `${200 + 190 * Math.sin(a)} ${200 - 190 * Math.cos(a)}`; };
  return n === 1 ? 'M200 10a190 190 0 1 1-.01 0z' : `M200 200L${at(i)}A190 190 0 ${n === 2 ? 1 : 0} 1 ${at(i + 1)}z`;
}

export function Wheel({ room }) {
  const { view, me, isHost } = room;
  const pool = view.pool;
  const turning = useRef();
  const pointer = useRef();
  const [landed, setLanded] = useState(() => clock.now() > view.at + SPIN ? view.spin : -1);
  const spinning = view.spin > 0 && view.ids && landed !== view.spin;
  // The wheel keeps the people of the last draw until somebody comes, goes, or has won.
  const [stale, setStale] = useState(false);
  const key = pool.join();
  const before = useRef(key);
  useEffect(() => { if (before.current !== key && !spinning) setStale(true); before.current = key; }, [key, spinning]);
  const showPool = !view.ids || (stale && !spinning);
  const ids = showPool ? pool : view.ids;
  const n = ids.length;

  useLayoutEffect(() => {
    if (!view.ids) { setLanded(view.spin); return; }
    setStale(false);
    const goal = 360 - ((view.winner + view.land) / view.ids.length) * 360;
    const place = (angle) => { if (turning.current) turning.current.style.transform = `rotate(${angle}deg)`; };
    if (landed === view.spin || calm() && clock.now() > view.at + SPIN) { place(goal); return; }
    let frame, last = -1;
    const step = () => {
      const part = Math.min(1, Math.max(0, (clock.now() - view.at) / SPIN));
      const angle = (goal + 360 * 7) * (1 - (1 - part) ** 3.4);
      place(calm() ? goal : angle);
      const slot = Math.floor(angle / Math.max(360 / view.ids.length, 12));
      if (slot !== last && part < 1) { last = slot; sound.tick(); pointer.current?.animate([{ transform: 'rotate(-22deg)' }, { transform: 'none' }], 110); }
      if (part < 1) { frame = requestAnimationFrame(step); return; }
      setLanded(view.spin);
      if (isHost || view.ids[view.winner] === me) confetti(['i/star', 'i/ticket', 'i/crown']); else sound.win();
    };
    step();
    // A page in the background gets no frames. It still has to end.
    const end = setTimeout(() => setLanded(view.spin), Math.max(0, view.at + SPIN - clock.now()) + 400);
    return () => { cancelAnimationFrame(frame); clearTimeout(end); };
  }, [view.spin]);

  const winner = view.spin > 0 && view.ids && !spinning ? room.who(view.ids[view.winner]) : null;
  const won = (view.won || []).slice(spinning ? 1 : 0);
  const size = n > 30 ? 0 : n > 14 ? 34 : 50;
  return html`<div class="wheelSide"><div class="prizewheel">
      <div class="disc" ref=${turning}><svg viewBox="0 0 400 400" aria-hidden="true">
        <circle cx="200" cy="200" r="199" class="tyre" />
        ${ids.map((id, i) => {
          const middle = ((i + 0.5) / n) * 360, who = room.who(id);
          return html`<g key=${id}><path d=${slice(i, n)} fill=${COLORS[(i === n - 1 && n % COLORS.length === 1 ? i + 3 : i) % COLORS.length]} />
            <g transform=${`rotate(${middle} 200 200)`}>${size > 0 && html`<image href=${`/img/a/${who.avatar}.webp`} x=${200 - size / 2} y="18" width=${size} height=${size} />`}
              <text x="0" y="0" transform=${`translate(200 ${size ? size + 28 : 22}) rotate(90)`} dominant-baseline="middle" font-size=${Math.min(n > 50 ? 7 : n > 30 ? 9 : n > 14 ? 12 : 17, (size ? 106 - size : 120) * 1.75 / Math.min(who.name.length, 12))}>${who.name.length > 12 ? who.name.slice(0, 11) + '…' : who.name}</text></g></g>`;
        })}
        ${n === 0 && html`<circle cx="200" cy="200" r="190" fill="#cfc6da" />`}
      </svg></div>
      <div class="pointer" ref=${pointer}></div>
      ${isHost ? html`<button type="button" class="spin" disabled=${spinning || !pool.length} onClick=${() => { sound.go(); room.act('spin', { round: view.spin }); }}>Spin</button>` : html`<div class="spin"><${Pic} of="i/star" size="54" /></div>`}
    </div>
    <div class="beside">
      <div class="verdict" aria-live="polite">${spinning ? html`<h2>Round and round it goes…</h2>` : winner ? html`<div class="winner" key=${view.spin}><${Pic} of="i/crown" size="64" class="crown" /><${Face} who=${winner} size="150" class="bob" /><h2>${winner.id === me ? "It's you!" : winner.name + '!'}</h2></div>`
        : html`<h2>${pool.length ? `${many(pool.length, 'person', 'people')} on the wheel` : 'Nobody is on the wheel'}</h2>${!isHost && html`<p>${room.host.name} will spin it soon. Fingers crossed!</p>`}`}</div>
      ${isHost && html`<div class="panel"><${Switch} on=${view.once} onChange=${(on) => room.act('once', { on })}>Winners leave the wheel, so nobody wins twice<//>
        <p class="small">Tap people on the hill to take them off the wheel, or yourself to get on it.</p></div>`}
      ${won.length > 0 && html`<div class="panel"><h3>Winners so far</h3><ol class="winners" reversed start=${won.length}>${won.slice(0, 20).map((id, i) => html`<li key=${won.length - i}><${Face} who=${room.who(id)} size="32" />${room.who(id).name}</li>`)}</ol></div>`}
    </div></div>
    ${isHost && !spinning && won.length > 0 && html`<${StartOver} sure="Delete the list of winners?" onClick=${() => room.act('clear')} />`}`;
}
