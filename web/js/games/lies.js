import { html, useState, useDo, sound, many, shake, confetti, ranked, Pic, Face, Button, StartOver, Countdown, Playing, Podium, Scores, Waiting } from '../lib.js';

const FRUITS = [['i/strawberry', 'red'], ['i/blueberries', 'blue'], ['i/lemon', 'yellow']];

function Writing({ room }) {
  const { sheet, seconds } = room.view;
  const before = sheet ? [...sheet.truths, sheet.lie] : ['', '', ''];
  const [texts, setTexts] = useState(before);
  const [editing, edit] = useState(!sheet);
  useDo(JSON.stringify(sheet), () => { if (sheet) { setTexts(before); edit(false); } else edit(true); });
  if (sheet?.told) return html`<div class="panel center"><${Pic} of="i/check-mark-button" size="84" /><h2>Yours have been told</h2><p>Now find the lies of the others.</p></div>`;
  if (!editing) return html`<div class="panel center"><${Pic} of="i/shushing-face" size="110" class="bob" /><h2>You're ready!</h2><p>Keep a straight face until it's your turn.</p>
    <${Button} kind="small plain" onClick=${() => edit(true)}>Change my three<//></div>`;
  const field = (i, label, place, of) => html`<label><span class="fieldname"><${Pic} of=${of} size="34" />${label}</span><textarea rows="2" required maxlength="120" value=${texts[i]} placeholder=${place} onInput=${(e) => setTexts(texts.map((t, j) => j === i ? e.target.value : t))}></textarea></label>`;
  return html`<form class="panel" onSubmit=${(e) => { e.preventDefault(); if (room.act('write', { choices: texts })) sound.pop(); }}>
    <h2>Three things about you</h2>
    ${field(0, 'Something true', "I've been on TV.", 'i/smiling-face-with-halo')}${field(1, 'Something else that is true', 'I have six toes.', 'i/smiling-face-with-halo')}${field(2, 'A lie', 'I once met a whale.', 'i/lying-face')}
    <p class="small">The others see them in a random order, and have ${many(seconds, 'second')} to find the lie.</p>
    <button class="btn big">I'm ready</button></form>`;
}

export function Lies({ room }) {
  const { view, me, isHost } = room;
  const [time, setTime] = useState(view.seconds);
  const show = view.phase === 'show', plays = view.pool.includes(me), mine = view.who === me;
  const found = show && view.mine === view.lie;
  const fooled = show ? Object.values(view.votes).filter((n) => n !== view.lie).length : 0;
  const left = view.ready.length;
  useDo(view.phase + view.round, () => {
    if (view.phase === 'guess') sound.go();
    if (show) { if (found || mine && fooled) confetti(); else if (isHost || mine || view.mine === undefined) sound.win(); else sound.sad(); }
    if (view.phase === 'over') confetti(['i/trophy', 'i/star', 'i/lying-face']);
  });
  const next = () => { if (room.act('next', { seconds: Number(time), round: view.round })) scrollTo(0, 0); };
  const over = (children) => html`<${StartOver} sure=${(left > 0 || Object.keys(view.scores).length > 0) && 'Delete all points, and everything that people wrote?'} onClick=${() => room.act('new')}>${children}<//>`;
  const finish = Object.keys(view.scores).length > 0 && html`<${Button} kind="small" onClick=${() => room.act('finish')}>Finish<//>`;

  if (view.phase === 'over') return html`<${Podium} room=${room} people=${ranked(room)} /><${Scores} room=${room} scores=${view.scores} />
    ${isHost && over(html`<${Button} kind="small plain" onClick=${() => { sound.pop(); room.act('resume'); }}>Keep playing<//>`)}`;
  if (view.phase === 'write') return html`
    ${isHost && html`<section class="panel center"><${Pic} of="i/lying-face" size="110" class="bob" /><h2 aria-live="polite">${left} of ${many(view.pool.length, 'player')} ${left === 1 ? 'is' : 'are'} ready</h2>
      <p>Everybody writes two true things and a lie about themselves. Then the others look for the lie.</p>
      <label class="inline seconds">Seconds to guess<input type="number" inputmode="numeric" min="5" max="300" step="1" value=${time} onInput=${(e) => setTime(e.target.value)} /></label>
      <${Button} kind="big" busy=${!left || view.pool.length < 2} onClick=${next}>${finish ? 'Next person' : 'Start with somebody'}<//><${Playing} room=${room} /></section>`}
    ${plays ? html`<${Writing} room=${room} />` : !isHost && html`<${Waiting} of="i/lying-face" title="Who is lying?">You're only watching this time.<//>`}
    <${Scores} room=${room} scores=${view.scores} />
    ${isHost && over(finish)}`;

  const who = room.who(view.who);
  const may = view.phase === 'guess' && plays && !mine;
  return html`<div class="speaker"><${Face} who=${who} size="110" class="bob" data-hop=${who.id} /><h2>${show ? (mine ? 'That was you!' : `That was ${who.name}`) : mine ? 'They are looking at yours!' : `Which one is a lie, ${who.name}?`}</h2></div>
    ${!show && html`<${Countdown} view=${view} key=${view.round} />`}
    <div class="choices three-of">${view.lines.map((line, i) => {
      const voters = show ? room.people.filter((p) => view.votes[p.id] === i) : [];
      const state = show ? (i === view.lie ? 'correct' : 'faded') : may && view.mine !== undefined && view.mine !== i ? 'faded' : '';
      return html`<button type="button" key=${view.round + '-' + i} disabled=${!may} class=${`answer ${FRUITS[i][1]} ${view.mine === i ? 'mine' : ''} ${state}`} onClick=${() => { sound.pop(); shake(20); room.act('vote', { n: i, round: view.round }); }}>
        <${Pic} of=${show && i === view.lie ? 'i/lying-face' : FRUITS[i][0]} size="52" /><span>${line}${voters.length > 0 && html`<span class="voters">${voters.slice(0, 12).map((p) => html`<${Face} key=${p.id} who=${p} size="34" title=${p.name} />`)}${voters.length > 12 && html`<b>+${voters.length - 12}</b>`}</span>`}</span></button>`;
    })}</div>
    <div class="verdict" aria-live="polite">${show ? html`<h2>${mine ? (fooled ? `You fooled ${many(fooled, 'person', 'people')}! +${fooled}` : 'They know you too well.') : found ? 'You found the lie! +1' : view.mine !== undefined ? 'Fooled! That one is true.' : `The lie fooled ${many(fooled, 'person', 'people')}.`}</h2>`
      : html`<h2>${may && view.mine !== undefined ? 'You can still change your mind.' : mine ? 'Look innocent!' : may ? 'Find the lie!' : `${many(view.done.length, 'vote')} so far`}</h2>`}</div>
    ${isHost && html`<div class="row middle">${show ? left > 0 ? html`<${Button} kind="big" onClick=${next}>Next person<//>` : html`<${Button} kind="big" onClick=${() => room.act('finish')}>And the winner is…<//>` : html`<${Button} kind="small plain" onClick=${() => room.act('reveal', { round: view.round })}>Show the lie now<//>`}</div>`}
    ${show && html`<${Scores} room=${room} scores=${view.scores} />`}
    ${show && plays && !view.sheet && html`<${Writing} room=${room} />`}
    ${isHost && over(show && left > 0 && finish)}`;
}
