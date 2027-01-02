import { html, useState, useDo, sound, many, shake, Pic, Face, Button, Stepper, Countdown, Playing, Waiting } from '../lib.js';
import { Ending, GameScores, Judged, Ready, Speaker, Team, TeamPic, TeamScores, TeamWin, cheer, mine as ofMine, wake } from '../teams.js';

function Setup({ room }) {
  const { view } = room;
  const [turns, setTurns] = useState(view.each);
  const [seconds, setSeconds] = useState(view.seconds);
  return html`<section class="panel center"><${Pic} of="i/shushing-face" size="120" class="bob" /><h2>How do you explain a banana?</h2>
    <p>Without <b>yellow</b>, <b>fruit</b>, <b>monkey</b>, <b>peel</b> and <b>bent</b>! One of you explains, and their team guesses. The other teams see the forbidden words, too, and press the bell.</p>
    <div class="row middle"><span>Turns for each team</span><${Stepper} label="Turns for each team" value=${turns} most=${10} onChange=${setTurns} /></div>
    <label class="inline seconds">Seconds for a turn<input type="number" inputmode="numeric" min="10" max="300" step="1" value=${seconds} onInput=${(e) => setSeconds(e.target.value)} /></label>
    <${Ready} room=${room} onClick=${() => { if (room.act('start', { n: turns, seconds: Number(seconds), round: view.round })) scrollTo(0, 0); }}>Start with a team<//><${Playing} room=${room} /></section>`;
}

const Card = ({ card }) => html`<section class="panel center secretcard talkcard"><p class="huge word">${card.word}</p><p class="small">Don't say</p><ul>${card.not.map((word) => html`<li key=${word}>${word}</li>`)}</ul></section>`;

export function Dontsay({ room }) {
  const { view, me, isHost } = room;
  const { phase, round } = view, mine = view.speaker === me, who = room.who(view.speaker), ours = ofMine(room, view.team);
  useDo(phase + round, () => {
    if (phase === 'ready') { if (mine) wake(); else sound.go(); }
    if (phase === 'play') sound.go();
    if (phase === 'show') { sound.knock(); if (mine) shake(200); }
    if (phase === 'over') cheer(room, view.won);
  });
  const points = view.scores?.[view.team] || 0, wrong = phase === 'play' ? view.wrong : 0;
  useDo(points, () => { if (phase === 'play') sound.win(); });
  useDo(wrong, () => { if (wrong) { sound.buzz(); if (mine) shake(200); } });
  if (phase === 'setup') return isHost ? html`<${Setup} room=${room} key=${round} />` : html`<${Waiting} of="i/shushing-face" title="Watch your words!">${room.host.name} is about to start.<//>`;
  const sure = 'Delete the points of this game?';
  if (phase === 'over') return html`<${TeamWin} room=${room} won=${view.won}>${many(view.scores[view.won[0]], 'word')}! <//><${GameScores} room=${room} title="All words" /><${TeamScores} room=${room} /><${Ending} room=${room} sure=${sure} resume=${!view.ended} />`;
  const scores = html`<${GameScores} room=${room} title="Words so far" />`;

  if (phase === 'ready') return html`<p class="progress needed">Turn ${view.taken + 1} of ${view.each}</p><${Speaker} room=${room} button="Show me the first card">${mine ? `You have ${many(view.seconds, 'second')}. Keep your phone away from your team, and don't use any part of a forbidden word.`
    : ours ? 'You guess. Shout out whatever comes to mind!' : view.pool.includes(me) ? 'You see the cards, too. Press the bell as soon as you hear a forbidden word!' : 'The other teams listen for forbidden words.'}<//>${scores}<${Ending} room=${room} sure=${sure} />`;

  if (phase === 'show') {
    const right = view.got.filter((w) => w.right).length;
    return html`<section class="panel center" aria-live="polite"><${TeamPic} room=${room} name=${view.team} size="110" class="bob" /><h2>${right ? `${many(right, 'word')} for the ${view.team}!` : `No words for the ${view.team}`}</h2><${Judged} room=${room} got=${view.got} /></section>
      ${isHost && html`<div class="row middle"><${Button} kind="big" onClick=${() => { if (room.act('next', { round })) scrollTo(0, 0); }}>${view.ended ? 'And the winner is…' : 'Next team'}<//></div>`}
      ${scores}<${Ending} room=${room} sure=${sure} finish=${!view.ended} />`;
  }

  const send = (what) => { shake(20); if (what === 'pass') sound.hop(); room.act(what, { n: view.number, round }); };
  return html`<${Countdown} view=${view} key=${round} />
    ${view.card && html`<${Card} card=${view.card} key=${view.number} />`}
    ${mine ? html`<div class="guessed"><${Button} kind="big" onClick=${() => send('got')}>They got it!<//><${Button} kind="plain" onClick=${() => send('pass')}>Skip<//></div>`
      : view.card ? html`<${Button} kind="big danger bell" onClick=${() => send('said')}><${Pic} of="i/bellhop-bell" size="56" /><span>${who.name} said it!</span><//>`
      : html`<section class="panel center"><${Team} room=${room} name=${view.team} /><${Face} who=${who} size="130" class="bob" data-hop=${view.speaker} /><h2>${ours ? `What does ${who.name} mean?` : `It's the turn of ${who.name}`}</h2></section>`}
    <p class="lead center" aria-live="polite">${many(points, 'word')} for the ${view.team}</p>
    ${isHost && html`<div class="row middle"><${Button} kind="small plain" onClick=${() => room.act('stop', { round })}>Stop this turn<//></div>`}`;
}
