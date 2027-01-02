// Drawing and guessing, for Doodle Guess and Doodle Race.
import { html, useState, useEffect, useRef, quick, sound, Pic } from './lib.js';

const COLORS = [['#33184a', 'Black'], ['#e63f4e', 'Red'], ['#ff914d', 'Orange'], ['#ffc933', 'Yellow'], ['#43a047', 'Green'], ['#2f8fe0', 'Blue'], ['#8a5cf0', 'Purple'], ['#8d5a3b', 'Brown'], ['#ffffff', 'Eraser']];
const WIDTHS = [6, 14, 32, 70], ERASER = 8;
const STEP = 4; // Nobody can see shorter steps, but some phones report hundreds of them in a second.

function stroke(pen, { c, w, p }) {
  pen.strokeStyle = pen.fillStyle = COLORS[c][0];
  pen.lineWidth = WIDTHS[w];
  pen.lineCap = pen.lineJoin = 'round';
  pen.beginPath();
  if (p.length === 2) { pen.arc(p[0], p[1], WIDTHS[w] / 2, 0, 7); pen.fill(); return; }
  pen.moveTo(p[0], p[1]);
  for (let i = 2; i < p.length; i += 2) pen.lineTo(p[i], p[i + 1]);
  pen.stroke();
}

// Paper shows a drawing. With "of", it's the one of that team. The page of the artist draws its own lines at once, and doesn't wait for the server.
export function Paper({ room, game, of, drawing }) {
  const canvas = useRef(), own = useRef(new Map()), line = useRef(null);
  const [color, setColor] = useState(0);
  const [width, setWidth] = useState(1);
  const { round } = room.view;
  const pen = () => canvas.current.getContext('2d');
  useEffect(() => quick.listen(game, (all) => {
    const news = of ? all.papers[of] : all;
    if (all.round !== round || !news) return;
    const board = pen();
    if (!news.from) {
      board.fillStyle = '#fff';
      board.fillRect(0, 0, 1000, 750);
    }
    for (const ink of news.ink) { if (!own.current.delete(ink.k) || !news.from) stroke(board, ink); }
    if (!news.from) { // What the server doesn't have yet, and what isn't even sent.
      own.current.forEach((ink) => stroke(board, ink));
      if (line.current) stroke(board, { c: line.current.c, w: line.current.w, p: line.current.points });
    }
  }), [round]);

  const send = () => {
    const l = line.current;
    if (!l || l.points.length < 2 || !l.first && l.points.length < 4) return;
    const ink = { k: 1 + Math.floor(Math.random() * 2e9), f: l.first, c: l.c, w: l.w, p: l.points };
    if (room.act('ink', { ink, round })) own.current.set(ink.k, ink);
    l.first = false;
    l.points = l.points.slice(-2); // The next piece starts where this one ends.
  };
  useEffect(() => { if (!drawing) { line.current = null; return; } const timer = setInterval(send, 90); return () => clearInterval(timer); }, [drawing, round]);
  const at = (e) => { const box = canvas.current.getBoundingClientRect(); return [Math.round((e.clientX - box.left) / box.width * 1000), Math.round((e.clientY - box.top) / box.height * 750)].map((n, i) => Math.min(1000 - i * 250, Math.max(0, n))); };
  const start = (e) => {
    if (!drawing || line.current || e.button) return;
    e.preventDefault();
    try { canvas.current.setPointerCapture(e.pointerId); } catch { /* Then a line ends at the edge. */ }
    line.current = { id: e.pointerId, first: true, c: color, w: color === ERASER ? width + 1 : width, points: at(e) };
    stroke(pen(), { c: line.current.c, w: line.current.w, p: at(e) });
  };
  const move = (e) => {
    const l = line.current;
    if (!l || l.id !== e.pointerId) return;
    const before = l.points.slice(-2), steps = [];
    let [x, y] = before;
    const all = e.getCoalescedEvents?.() || [];
    for (const one of all.length ? all : [e]) {
      const [nx, ny] = at(one);
      if (Math.hypot(nx - x, ny - y) < STEP) continue;
      steps.push(x = nx, y = ny);
    }
    if (!steps.length) return;
    l.points.push(...steps);
    stroke(pen(), { c: l.c, w: l.w, p: [...before, ...steps] });
    if (l.points.length > 400) send();
  };
  const end = (e) => { if (line.current?.id === e.pointerId) { send(); line.current = null; } };
  const take = (what) => { sound.pop(); line.current = null; own.current.clear(); room.act(what, { round }); };
  return html`<div class="easel"><canvas ref=${canvas} width="1000" height="750" class=${drawing ? 'mine' : ''} aria-label=${of ? `The drawing of the ${of}` : 'The drawing'} role="img" onPointerDown=${start} onPointerMove=${move} onPointerUp=${end} onPointerCancel=${end} onContextMenu=${(e) => e.preventDefault()}></canvas>
    ${drawing && html`<div class="paints"><div role="radiogroup" aria-label="Color">${COLORS.map(([of, name], i) => html`<button type="button" key=${i} role="radio" class="paint" aria-checked=${color === i} aria-label=${name} onClick=${() => { sound.pop(); setColor(i); }}>${i === ERASER ? html`<span class="rubber"></span>` : html`<span style=${{ background: of }}></span>`}</button>`)}</div>
      <div role="radiogroup" aria-label="Width">${[0, 1, 2].map((i) => html`<button type="button" key=${i} role="radio" class="paint" aria-checked=${width === i} aria-label=${['Thin', 'Medium', 'Thick'][i]} onClick=${() => { sound.pop(); setWidth(i); }}><i style=${{ width: [6, 13, 24][i] + 'px', height: [6, 13, 24][i] + 'px' }}></i></button>`)}
        <button type="button" class="chip" onClick=${() => take('undo')}>Undo</button><button type="button" class="chip" aria-label="Empty the paper" onClick=${() => take('wipe')}><${Pic} of="i/wastebasket" size="24" /></button></div></div>`}</div>`;
}

export function Guess({ room }) {
  const [text, setText] = useState('');
  return html`<form class="guessform" onSubmit=${(e) => { e.preventDefault(); if (text.trim() && room.act('guess', { text, round: room.view.round })) { setText(''); sound.pop(); } }}>
    <input value=${text} maxlength="40" aria-label="Your guess" placeholder="What is it?" autocomplete="off" autocapitalize="none" enterkeyhint="send" onInput=${(e) => setText(e.target.value)} /><button class="btn" disabled=${!text.trim()}>Guess</button></form>`;
}

// Blanks is a word that one has to find: a line for each letter.
export const Blanks = ({ letters }) => html`<span aria-label=${`A word with ${letters.join(' and ')} letters`}>${letters.map((n, i) => html`<span key=${i} class="blanks">${[...Array(n).keys()].map((j) => html`<i key=${j}></i>`)}</span>`)}</span>`;
