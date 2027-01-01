import { html, useState, useDo, sound, many, shake, confetti, Pic, Face, Button, Stepper, StartOver, Champions, Countdown, Limit, Playing, Waiting } from '../lib.js';

function Setup({ room }) {
  const { view } = room;
  const [hints, setHints] = useState(view.hints);
  const [seconds, setSeconds] = useState(view.seconds);
  const few = view.pool.length < 3;
  return html`<section class="panel center"><${Pic} of="i/ewe" size="130" class="bob" /><h2>Who is only pretending?</h2>
    <p>Everybody gets the same secret word, except one. Each says one word about it, and then you vote.</p>
    <div class="row middle"><span>Hints from each player</span><${Stepper} label="Hints from each player" value=${hints} most=${3} onChange=${setHints} /></div>
    <${Limit} value=${seconds} usual=${30} onChange=${setSeconds}>Seconds for each word<//>
    <${Button} kind="big" busy=${few} onClick=${() => { if (room.act('start', { n: hints, seconds, round: view.round })) sound.go(); }}>Hand out the words<//>
    ${few && html`<p>This needs at least three players.</p>`}<${Playing} room=${room} /></section>`;
}

function Hint({ room }) {
  const [text, setText] = useState('');
  return html`<form class="panel center" onSubmit=${(e) => { e.preventDefault(); if (text.trim() && room.act('hint', { text, round: room.view.round })) { setText(''); sound.pop(); } }}>
    <label class="full">Your turn! One word, please<input value=${text} required maxlength="24" autocomplete="off" autofocus onInput=${(e) => setText(e.target.value)} /></label>
    <p class="small">${room.view.odd ? "Listen to the others, and say something that could fit." : "Not too easy, or the odd one finds out. Not too strange, or they think it's you."}</p>
    <button class="btn big">Say it</button></form>`;
}

const Said = ({ room }) => html`<ol class="bubbles">${(room.view.said || []).map((s, i) => html`<li key=${i}><${Face} who=${room.who(s.id)} size="52" title=${room.who(s.id).name} /><span class=${s.text ? '' : 'nothing'}><small>${room.who(s.id).name}</small>${s.text || 'said nothing'}</span></li>`)}</ol>`;

export function Odd({ room }) {
  const { view, me, isHost } = room;
  const turn = view.queue?.[0], who = room.who(turn), plays = view.players?.includes(me), done = view.phase === 'done';
  useDo(turn === me ? view.queue.length : 0, () => { if (turn === me && view.phase === 'hints') { sound.go(); shake([60, 60, 60]); } });
  useDo(view.said?.length, () => { if (turn !== me && view.phase !== 'setup') sound.hop(); });
  useDo(view.phase + view.round, () => {
    if (done) { if (isHost || (view.who === me) !== view.caught && plays) confetti(['i/ewe', 'i/star', 'i/disguised-face']); else sound.sad(); }
    if (view.phase === 'vote') { sound.win(); shake(60); }
  });
  if (view.phase === 'setup') return isHost ? html`<${Setup} room=${room} />` : html`<${Waiting} of="i/ewe" title="One of you doesn't know">${room.host.name} is about to hand out the secret words. Don't show yours to anybody!<//>`;
  const over = (sure) => isHost && html`<${StartOver} sure=${sure} onClick=${() => room.act('new')} />`;

  if (done) {
    const counts = {};
    for (const id of Object.values(view.votes || {})) counts[id] = (counts[id] || 0) + 1;
    const rows = Object.entries(counts).sort((a, b) => b[1] - a[1]);
    const name = view.who === me ? 'You were' : room.who(view.who).name + ' was';
    return html`${view.gone ? html`<${Waiting} of="i/flying-saucer" title="The odd one out has run away!">That settles it.<//>` : html`<${Champions} room=${room} ids=${[view.who]} crown=${!view.caught}><p class="lead">${name} the odd one out</p><h2 class="big" aria-live="polite">${view.caught ? 'Caught!' : 'And nobody noticed!'}</h2><//>`}
      <section class="panel center"><p>The secret word was</p><p class="huge word plop">${view.word}</p></section>
      ${rows.length > 0 && html`<section class="panel"><h2>The votes</h2><ol class="ranking">${rows.map(([id, n]) => html`<li key=${id} class=${id === view.who ? 'right' : ''}><${Face} who=${room.who(id)} size="48" /><b class="name">${room.who(id).name}</b>
        <span class="voters">${view.players.filter((p) => view.votes[p] === id).slice(0, 8).map((p) => html`<${Face} key=${p} who=${room.who(p)} size="32" title=${room.who(p).name} />`)}</span><b class="value">${n}</b></li>`)}</ol></section>`}
      <section class="panel"><h2>The hints</h2><${Said} room=${room} /></section>
      ${isHost && html`<div class="row middle"><${Button} kind="big" onClick=${() => { if (room.act('start', { seconds: view.seconds, round: view.round })) sound.go(); }}>Next round<//></div>`}${over()}`;
  }

  return html`${plays ? html`<section class=${'panel center secretcard' + (view.odd ? ' odd' : '')}>${view.odd ? html`<${Pic} of="i/ewe" size="96" class="bob" /><h2>You're the odd one out!</h2><p>The others know a secret word. Act as if you knew it, too.</p><p class="lead">Topic: ${view.topic}</p>`
      : html`<p>The secret word. Topic: ${view.topic}</p><p class="huge word">${view.word}</p><p class="small">One of you doesn't know it.</p>`}</section>`
      : html`<section class="panel center"><p class="lead">Topic: <b>${view.topic}</b></p><p>${isHost ? 'The players have the word on their phones.' : "You're only watching this time."}</p></section>`}
    ${view.endsAt > 0 && html`<${Countdown} view=${view} key=${view.round + view.phase + view.queue.length} />`}
    ${view.phase === 'hints' && (turn === me ? html`<${Hint} room=${room} key=${view.queue.length} />` : html`<div class="speaker"><${Face} who=${who} size="96" class="bob" data-hop=${turn} /><h2 aria-live="polite">It's ${who.name}'s turn</h2></div>`)}
    ${view.said?.length > 0 && html`<section class="panel"><${Said} room=${room} /></section>`}
    ${view.phase === 'vote' && html`<section class="panel center"><h2>${plays ? 'Who is the odd one out?' : 'The players are voting'}</h2>
      ${plays && html`<div class="pickers">${view.players.filter((id) => id !== me).map((id) => html`<button type="button" key=${id} class="picker" aria-pressed=${view.mine === id} onClick=${() => { sound.pop(); room.act('vote', { id, round: view.round }); }}><${Face} who=${room.who(id)} size="64" />${room.who(id).name}</button>`)}</div>`}
      <p aria-live="polite">${view.done.length} of ${many(view.players.length, 'player')} voted</p></section>`}
    ${isHost && html`<div class="row middle">${view.phase === 'hints' ? html`<${Button} kind="small plain" onClick=${() => room.act('skip', { id: turn, round: view.round })}>Skip ${who.name}<//>` : html`<${Button} kind="big" onClick=${() => room.act('reveal', { round: view.round })}>Show who it was<//>`}</div>`}
    ${over('Stop this round?')}`;
}
