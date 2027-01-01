import { html, useState, useEffect, useRef, useDo, useClock, quick, ranked, sound, many, shake, confetti, Pic, Face, Button, StartOver, Countdown, Playing, Podium, Scores, Waiting } from '../lib.js';

const COLORS = [['#33184a', 'Black'], ['#e63f4e', 'Red'], ['#ff914d', 'Orange'], ['#ffc933', 'Yellow'], ['#43a047', 'Green'], ['#2f8fe0', 'Blue'], ['#8a5cf0', 'Purple'], ['#8d5a3b', 'Brown'], ['#ffffff', 'Eraser']];
const WIDTHS = [6, 14, 32, 70], ERASER = 8;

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

// Paper shows the drawing. The page of the artist draws its own lines at once, and doesn't wait for the server.
function Paper({ room, drawing }) {
  const canvas = useRef(), own = useRef(new Map()), line = useRef(null);
  const [color, setColor] = useState(0);
  const [width, setWidth] = useState(1);
  const { round } = room.view;
  const pen = () => canvas.current.getContext('2d');
  useEffect(() => quick.listen('doodle', (news) => {
    if (news.round !== round) return;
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
    for (const one of e.getCoalescedEvents?.() || []) steps.push(...at(one));
    if (!steps.length) steps.push(...at(e));
    l.points.push(...steps);
    stroke(pen(), { c: l.c, w: l.w, p: [...before, ...steps] });
    if (l.points.length > 400) send();
  };
  const end = (e) => { if (line.current?.id === e.pointerId) { send(); line.current = null; } };
  const take = (what) => { sound.pop(); line.current = null; own.current.clear(); room.act(what, { round }); };
  return html`<div class="easel"><canvas ref=${canvas} width="1000" height="750" class=${drawing ? 'mine' : ''} aria-label="The drawing" role="img" onPointerDown=${start} onPointerMove=${move} onPointerUp=${end} onPointerCancel=${end} onContextMenu=${(e) => e.preventDefault()}></canvas>
    ${drawing && html`<div class="paints"><div role="radiogroup" aria-label="Color">${COLORS.map(([of, name], i) => html`<button type="button" key=${i} role="radio" class="paint" aria-checked=${color === i} aria-label=${name} onClick=${() => { sound.pop(); setColor(i); }}>${i === ERASER ? html`<span class="rubber"></span>` : html`<span style=${{ background: of }}></span>`}</button>`)}</div>
      <div role="radiogroup" aria-label="Width">${[0, 1, 2].map((i) => html`<button type="button" key=${i} role="radio" class="paint" aria-checked=${width === i} aria-label=${['Thin', 'Medium', 'Thick'][i]} onClick=${() => { sound.pop(); setWidth(i); }}><i style=${{ width: [6, 13, 24][i] + 'px', height: [6, 13, 24][i] + 'px' }}></i></button>`)}
        <button type="button" class="chip" onClick=${() => take('undo')}>Undo</button><button type="button" class="chip" aria-label="Empty the paper" onClick=${() => take('wipe')}><${Pic} of="i/wastebasket" size="24" /></button></div></div>`}</div>`;
}

function Guess({ room }) {
  const [text, setText] = useState('');
  return html`<form class="guessform" onSubmit=${(e) => { e.preventDefault(); if (text.trim() && room.act('guess', { text, round: room.view.round })) { setText(''); sound.pop(); } }}>
    <input value=${text} maxlength="40" aria-label="Your guess" placeholder="What is it?" autocomplete="off" autocapitalize="none" enterkeyhint="send" onInput=${(e) => setText(e.target.value)} /><button class="btn" disabled=${!text.trim()}>Guess</button></form>`;
}

export function Doodle({ room }) {
  const { view, me, isHost } = room;
  const [time, setTime] = useState(view.seconds);
  const plays = view.pool.includes(me), drawing = view.artist === me, who = room.who(view.artist), show = view.phase === 'show';
  const found = view.found?.[me], ended = useClock(view.phase === 'draw' ? view.endsAt : 0) >= (view.endsAt || 0);
  useDo(found ? view.round : 0, () => { if (found) confetti(['i/crayon', 'i/star', 'i/artist-palette']); });
  useDo(view.done.length, () => { if (view.done.length && !found) sound.hop(); });
  useDo(view.phase + view.round, () => {
    if (view.phase === 'choose' && drawing) { sound.go(); shake([60, 60, 60]); }
    if (view.phase === 'draw') sound.go();
    if (show && !found) sound.win();
    if (view.phase === 'over') confetti(['i/trophy', 'i/star', 'i/framed-picture']);
  });
  const next = () => { if (room.act('next', { seconds: Number(time), round: view.round })) scrollTo(0, 0); };
  const scored = Object.keys(view.scores).length > 0;
  const over = (children) => html`<${StartOver} sure=${scored && 'Delete all points?'} onClick=${() => room.act('new')}>${children}<//>`;

  if (view.phase === 'over') return html`<${Podium} room=${room} people=${ranked(room)} /><${Scores} room=${room} scores=${view.scores} />
    ${isHost && over(html`<${Button} kind="small plain" onClick=${() => { sound.pop(); room.act('resume'); }}>Keep playing<//>`)}`;
  if (view.phase === 'setup') {
    const few = view.pool.length < 2;
    return isHost ? html`<section class="panel center"><${Pic} of="i/artist-palette" size="130" class="bob" /><h2>Who can draw a hedgehog?</h2><p>One player draws a word, and the others type what they see. Everybody gets a turn.</p>
      <label class="inline seconds">Seconds to draw<input type="number" inputmode="numeric" min="20" max="300" step="1" value=${time} onInput=${(e) => setTime(e.target.value)} /></label>
      <${Button} kind="big" busy=${few} onClick=${next}>Choose the first artist<//>${few && html`<p>This needs at least two players.</p>`}<${Playing} room=${room} /></section>
      <${Scores} room=${room} scores=${view.scores} />${scored && over()}` : html`<${Waiting} of="i/artist-palette" title="Sharpen your pencil">${room.host.name} is about to choose the first artist.<//>`;
  }
  if (view.phase === 'choose') return html`${drawing ? html`<section class="panel center"><${Pic} of="i/crayon" size="96" class="bob" /><h2>You draw! Choose a word</h2>
      <div class="words">${view.words.map((word, i) => html`<${Button} key=${word} kind="big" onClick=${() => room.act('choose', { n: i, round: view.round })}>${word}<//>`)}</div><p class="small">No letters, please. The others have ${many(view.seconds, 'second')}.</p></section>`
      : html`<div class="speaker"><${Face} who=${who} size="130" class="bob" data-hop=${view.artist} /><h2 aria-live="polite">${who.name} is choosing a word…</h2></div>`}
    ${isHost && html`<div class="row middle"><${Button} kind="small plain" onClick=${next}>Somebody else, please<//></div>${over()}`}`;

  return html`<div class="doodle"><div class="canvasside">
      <p class="progress">${drawing ? 'You draw' : `${who.name} draws`}</p>
      <h2 class="wordline" aria-live="polite">${view.word || html`<span aria-label=${`A word with ${view.letters.join(' and ')} letters`}>${view.letters.map((n, i) => html`<span key=${i} class="blanks">${[...Array(n).keys()].map((j) => html`<i key=${j}></i>`)}</span>`)}</span>`}</h2>
      ${!show && html`<${Countdown} view=${view} key=${view.round} />`}
      <${Paper} room=${room} drawing=${drawing && !show && !ended} key=${view.round} /></div>
    <div class="guesses">
      ${!show && !drawing && plays && (found ? html`<p class="lead center plop">You've got it! +${found}</p>` : html`<${Guess} room=${room} />`)}
      ${view.done.length > 0 && html`<ul class="scores finders">${view.done.map((id) => html`<li key=${id} class=${id === me ? 'me' : ''}><${Face} who=${room.who(id)} size="36" />${room.who(id).name}<b>+${view.found[id]}</b></li>`)}</ul>`}
      ${show && !view.done.length && html`<p class="lead center">Nobody got it. Modern art is hard!</p>`}
      ${view.tries.length > 0 && html`<ol class="bubbles" aria-live="polite">${view.tries.slice(-8).reverse().map((t, i) => html`<li key=${view.tries.length - i}><${Face} who=${room.who(t.id)} size="40" title=${room.who(t.id).name} /><span><small>${room.who(t.id).name}</small>${t.text}</span></li>`)}</ol>`}
    </div></div>
    ${isHost && html`<div class="row middle">${show ? html`<${Button} kind="big" onClick=${next}>Next artist<//>` : html`<${Button} kind="small plain" onClick=${() => room.act('reveal', { round: view.round })}>Show the word now<//>`}</div>`}
    ${show && html`<${Scores} room=${room} scores=${view.scores} />`}
    ${isHost && over(show && scored && html`<${Button} kind="small" onClick=${() => room.act('finish')}>Finish<//>`)}`;
}
