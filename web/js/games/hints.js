import { html, useState, useDo, sound, many, shake, confetti, Pic, Face, Button, StartOver, Champions, Countdown, Limit, Playing, Waiting } from '../lib.js';

const praise = (part) => part === 1 ? 'Perfect! You can read each other\'s minds.' : part >= 0.7 ? 'What a team!' : part >= 0.4 ? 'Not bad at all!' : part > 0 ? 'The next one will be better!' : 'Well, at least you had fun!';

const Score = ({ view }) => view.words > 0 && html`<p class="lead center">${view.points} of ${many(view.words, 'word')} so far</p>`;

function Setup({ room, onNext }) {
  const { view } = room;
  const [seconds, setSeconds] = useState(view.seconds);
  const few = view.pool.length < 3;
  return html`<section class="panel center"><${Pic} of="i/light-bulb" size="130" class="bob" /><h2>Can you all think of something different?</h2>
    <p>One of you looks for a secret word. Everybody else writes one hint. But hints that are the same are gone! You play together, not against each other.</p>
    <${Limit} value=${seconds} usual=${60} onChange=${setSeconds}>Seconds for the hints, and for the guess<//>
    <${Button} kind="big" busy=${few} onClick=${() => onNext(seconds)}>Choose who guesses<//>
    ${few && html`<p>This needs at least three players.</p>`}<${Playing} room=${room} /><${Score} view=${view} /></section>`;
}

function Write({ room }) {
  const { view } = room;
  const [text, setText] = useState('');
  return html`<form class="panel center" onSubmit=${(e) => { e.preventDefault(); if (text.trim() && room.act('hint', { text, round: view.round })) { setText(''); sound.pop(); } }}>
    ${view.mine && html`<p class="lead" aria-live="polite">Your hint: <b>${view.mine}</b></p>`}
    <label class="full">${view.mine ? 'Another idea? It takes the place of this one' : 'One word as a hint'}<input value=${text} required maxlength="24" autocomplete="off" autofocus onInput=${(e) => setText(e.target.value)} /></label>
    <p class="small">If somebody else has the same hint, both are gone.</p>
    <button class=${'btn ' + (view.mine ? 'small plain' : 'big')}>${view.mine ? 'Change it' : 'Send it'}</button></form>`;
}

function Guess({ room }) {
  const [text, setText] = useState('');
  const { round } = room.view;
  return html`<form class="panel center" onSubmit=${(e) => { e.preventDefault(); if (text.trim() && room.act('guess', { text, round })) sound.pop(); }}>
    <label class="full">What is the word? You have one guess<input value=${text} required maxlength="40" autocomplete="off" autofocus onInput=${(e) => setText(e.target.value)} /></label>
    <div class="row middle"><button class="btn big">That's it!</button><${Button} kind="small plain" onClick=${() => room.act('pass', { round })}>No idea<//></div></form>`;
}

const List = ({ room }) => html`<ol class="bubbles">${room.view.hints.map((h) => {
  const who = room.who(h.id), gone = room.view.gone.includes(h.id);
  return html`<li key=${h.id}><${Face} who=${who} size="52" title=${who.name} /><span class=${gone ? 'nothing' : ''}><small>${who.name}</small>${gone ? html`<s>${h.text}</s>` : h.text}</span></li>`;
})}</ol>`;

export function Hints({ room }) {
  const { view, me, isHost } = room;
  const { phase, round } = view, mine = view.guesser === me, who = room.who(view.guesser), writes = view.writers?.includes(me);
  useDo(phase + round, () => {
    if (phase === 'write') { sound.go(); if (mine) shake([60, 60, 60]); }
    if (phase === 'guess') { sound.win(); if (mine) shake([60, 60, 60]); }
    if (phase === 'show' && !view.right) sound.sad();
    if (phase === 'over') confetti(['i/light-bulb', 'i/star', 'i/handshake']);
  });
  useDo(phase === 'show' && view.right ? round : 0, () => { if (phase === 'show' && view.right) confetti(['i/light-bulb', 'i/star', 'i/handshake']); });
  useDo(view.done.length, () => { if (phase === 'write' && view.done.length) sound.hop(); });
  const next = (seconds) => { if (room.act('next', { seconds, round })) scrollTo(0, 0); };
  const over = (children) => isHost && html`<${StartOver} sure=${view.words > 0 && 'Delete the words so far?'} onClick=${() => room.act('new')}>${children}<//>`;
  const finish = view.words > 0 && html`<${Button} kind="small" onClick=${() => { if (room.act('finish')) scrollTo(0, 0); }}>Finish<//>`;

  if (phase === 'setup') return isHost ? html`<${Setup} room=${room} onNext=${next} key=${round} />${view.words > 0 && over(finish)}`
    : html`<${Waiting} of="i/light-bulb" title="One word, many hints">${room.host.name} is about to choose who has to guess.<//><${Score} view=${view} />`;

  if (phase === 'over') return html`<${Champions} room=${room} ids=${view.pool.length ? view.pool : [room.host.id]} crown=${view.points > 0}><p class="huge">${view.points} of ${view.words}</p><p class="call">${praise(view.points / view.words)}</p><//>
    <section class="panel"><h2>Your words</h2><ul class="scores">${view.past.map((p, i) => html`<li key=${i}><${Pic} of=${p.right ? 'i/check-mark-button' : 'i/cross-mark'} size="32" />${p.word}</li>`)}</ul></section>
    ${over(html`<${Button} kind="small plain" onClick=${() => { sound.pop(); room.act('resume'); }}>Keep playing<//>`)}`;

  if (phase === 'show') return html`<section class="panel center" aria-live="polite"><${Face} who=${who} size="110" class="bob" data-hop=${view.guesser} />
      <h2>${view.right ? 'Right!' : view.guess ? 'Not quite!' : `${mine ? 'You have' : who.name + ' has'} no idea`}</h2><p>The secret word was</p><p class="huge word plop">${view.word}</p>
      ${view.guess && !view.right && html`<p>${mine ? 'You' : who.name} said <b>${view.guess}</b></p>`}<${Score} view=${view} />
      ${isHost && view.guess && html`<${Button} kind="small plain" onClick=${() => { sound.pop(); room.act('mark', { on: !view.right, round }); }}>${view.right ? "That doesn't count" : 'Close enough, it counts'}<//>`}</section>
    <section class="panel"><h2>The hints</h2>${view.hints.length ? html`<${List} room=${room} />` : html`<p>Nobody has written one.</p>`}</section>
    ${isHost && html`<div class="row middle"><${Button} kind="big" onClick=${() => next(view.seconds)}>Next word<//></div>`}${over(finish)}`;

  const gone = phase === 'guess' ? view.gone.length : 0;
  return html`${view.knows ? html`<section class="panel center secretcard"><p>${who.name} has to guess this word</p><p class="huge word">${view.word}</p><p class="small">Don't say it, and don't show it!</p></section>`
      : html`<div class="speaker"><${Face} who=${who} size="110" class="bob" data-hop=${view.guesser} /><h2 aria-live="polite">${mine ? phase === 'write' ? "You guess! Don't look at the other phones" : 'Your turn!' : phase === 'write' ? `${who.name} has to guess` : `${who.name} is thinking…`}</h2></div>`}
    ${view.endsAt > 0 && html`<${Countdown} view=${view} key=${round + phase} />`}
    ${phase === 'write' && html`${writes && html`<${Write} room=${room} key=${round} />`}<p class="center" aria-live="polite">${view.done.length} of ${many(view.writers.length, 'hint')} ${view.done.length === 1 ? 'is' : 'are'} here</p>`}
    ${phase === 'guess' && html`<section class="panel"><h2>${view.hints.length > gone || !view.knows && view.hints.length ? 'The hints' : gone ? 'All hints were the same!' : 'There are no hints'}</h2>${view.hints.length > 0 && html`<${List} room=${room} />`}
        ${gone > 0 && html`<p class="small">${gone} hints were the same, so ${view.knows ? `${who.name} can't see them` : 'they are gone'}.</p>`}</section>${mine && html`<${Guess} room=${room} key=${round} />`}`}
    ${isHost && html`<div class="row middle"><${Button} kind="small plain" onClick=${() => room.act('skip', { value: phase, round })}>${phase === 'write' ? 'Go on without the rest' : 'Show the word now'}<//></div>`}${over()}`;
}
