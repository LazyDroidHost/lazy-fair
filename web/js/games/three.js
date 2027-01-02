import { html, useState, useDo, sound, many, shake, Pic, Face, Button, Stepper, Countdown, Playing, Waiting } from '../lib.js';
import { Ending, GameScores, Judged, Ready, Speaker, Team, TeamPic, TeamScores, TeamWin, cheer, mine as ofMine, wake } from '../teams.js';

const STAGES = [
  ['Explain it', 'i/megaphone', 'Say whatever you like, but not the word, or a part of it.'],
  ['Only one word', 'i/speech-balloon', 'The same words again. But now you have just one word for each, so choose it well!'],
  ['Act it out', 'i/zany-face', 'The same words once more. No talking and no sounds!'],
];

function Writing({ room }) {
  const { mine, each } = room.view;
  const [texts, setTexts] = useState(mine || []);
  const [editing, edit] = useState(!mine);
  useDo(JSON.stringify(mine), () => { setTexts(mine || []); edit(!mine); });
  if (!editing) return html`<section class="panel center"><${Pic} of="i/shushing-face" size="110" class="bob" /><h2>You're ready!</h2><p>Don't tell anybody what you wrote.</p>
    <${Button} kind="small plain" onClick=${() => edit(true)}>Change my words<//></section>`;
  const fields = [...Array(Math.max(each, mine?.length || 0)).keys()];
  return html`<form class="panel" onSubmit=${(e) => { e.preventDefault(); if (room.act('write', { choices: fields.map((i) => texts[i] || '') })) sound.pop(); }}>
    <h2>${each === 1 ? 'Write a word' : `Write ${each} words`}</h2><p>Things, animals, places, or people that everybody here knows. Your own team may have to guess them, too.</p>
    ${fields.map((i) => html`<label key=${i}>Word ${i + 1}<input value=${texts[i] || ''} required=${i < each} maxlength="40" autocomplete="off" onInput=${(e) => setTexts(Object.assign([...texts], { [i]: e.target.value }))} /></label>`)}
    <button class="btn big">I'm ready</button></form>`;
}

function Setup({ room, time, setTime, onStart }) {
  const { view } = room, n = view.done.length, teams = room.teams.length;
  return html`<section class="panel center"><${Pic} of="i/megaphone" size="120" class="bob" /><h2 aria-live="polite">${n} of ${many(view.pool.length, 'player')} ${n === 1 ? 'is' : 'are'} ready</h2>
    <p>Everybody writes some words. Then the teams guess all of them three times: explained, with only one word, and acted out.</p>
    <div class="row middle"><span>Words from each of you</span><${Stepper} label="Words from each of you" value=${view.each} most=${5} onChange=${(n) => room.act('each', { n })} /></div>
    <label class="inline seconds">Seconds for a turn<input type="number" inputmode="numeric" min="10" max="300" step="1" value=${time} onInput=${(e) => setTime(e.target.value)} /></label>
    <${Ready} room=${room} busy=${!n} onClick=${onStart}>Start the first round<//>${teams < 2 && html`<p class="small">What people have written stays here.</p>`}
    <${Playing} room=${room} /></section>`;
}

// Stage says which of the three rounds it is, and what is allowed in it.
const Stage = ({ view }) => html`<section class="panel center stage"><p class="small">Round ${view.stage} of 3</p><h2><${Pic} of=${STAGES[view.stage - 1][1]} size="44" />${STAGES[view.stage - 1][0]}</h2><p>${STAGES[view.stage - 1][2]}</p></section>`;

const Words = ({ room }) => html`<${GameScores} room=${room} title=${room.view.phase === 'over' ? 'All words' : 'Words so far'} />`;

export function Three({ room }) {
  const { view, me, isHost } = room;
  const { phase, round } = view, mine = view.speaker === me, who = room.who(view.speaker), ours = ofMine(room, view.team);
  const [time, setTime] = useState(view.seconds);
  useDo(phase + round, () => {
    if (phase === 'ready') { if (mine) wake(); else sound.go(); }
    if (phase === 'play') sound.go();
    if (phase === 'show') { sound.knock(); if (mine) shake(200); }
    if (phase === 'over') cheer(room, view.won);
  });
  useDo(view.count, () => { if (phase === 'play' && view.count) sound.pop(); });
  const go = (what) => { if (room.act(what, { seconds: Number(time), round })) scrollTo(0, 0); };
  const over = (more) => html`<${Ending} room=${room} sure=${(phase !== 'write' || view.done.length > 0) && 'Delete all words of this game?'} ...${more} />`;

  if (phase === 'write') return html`${isHost && html`<${Setup} room=${room} time=${time} setTime=${setTime} onStart=${() => go('start')} />`}
    ${view.pool.includes(me) ? html`<${Writing} room=${room} />` : !isHost && html`<${Waiting} of="i/megaphone" title="Three rounds, the same words">You're only watching this time.<//>`}
    ${view.done.length > 0 && over()}`;

  if (phase === 'over') return html`<${TeamWin} room=${room} won=${view.won}>${many(view.scores[view.won[0]], 'word')}${view.won.length > 1 ? ' each' : ''}! <//><${Words} room=${room} /><${TeamScores} room=${room} />${over({ resume: !view.ended })}`;

  if (phase === 'show') {
    const right = view.got.filter((w) => w.right).length, last = view.stage === 3;
    return html`<section class="panel center" aria-live="polite"><${TeamPic} room=${room} name=${view.team} size="110" class="bob" /><h2>${right ? `${many(right, 'word')} for the ${view.team}!` : `No words for the ${view.team}`}</h2><${Judged} room=${room} got=${view.got} />
        <p class="lead">${view.left ? `${many(view.left, 'word')} left in round ${view.stage}` : last ? 'That was the very last word!' : `That was the last word of round ${view.stage}!`}</p></section>
      ${isHost && html`<div class="row middle"><${Button} kind="big" onClick=${() => go('next')}>${view.left ? 'Next team' : last ? 'And the winner is…' : `On to round ${view.stage + 1}`}<//></div>`}
      <${Words} room=${room} />
      ${over({ finish: view.left > 0 || !last })}`;
  }

  if (phase === 'ready') return html`<${Stage} view=${view} />
    <${Speaker} room=${room} button="Show me the first word">${mine ? `You have ${many(view.seconds, 'second')}. Your team has to hear and see you, but not your phone.` : ours ? 'You guess. Shout out whatever comes to mind!' : 'The others only listen, and make sure that nobody cheats.'}<//>
    <${Words} room=${room} />${over()}`;

  const send = (what) => { shake(20); if (what === 'pass') sound.hop(); room.act(what, { n: view.card, round }); };
  return html`<p class="progress needed">Round ${view.stage}: ${STAGES[view.stage - 1][0]}</p><${Countdown} view=${view} key=${round} />
    ${mine ? html`<section class="panel center secretcard"><p class="huge word" key=${view.card}>${view.word}</p></section>
        <div class="guessed"><${Button} kind="big" onClick=${() => send('got')}>They got it!<//><${Button} kind="plain" busy=${view.left < 2} onClick=${() => send('pass')}>Skip<//></div>`
      : html`<section class="panel center"><${Team} room=${room} name=${view.team} /><${Face} who=${who} size="130" class="bob" data-hop=${view.speaker} />
        <h2>${ours ? `What does ${who.name} mean?` : `It's the turn of ${who.name}`}</h2></section>`}
    <p class="lead center" aria-live="polite">${many(view.count, 'word')} in this turn, and ${view.left} left</p>
    ${isHost && html`<div class="row middle"><${Button} kind="small plain" onClick=${() => room.act('stop', { round })}>Stop this turn<//></div>`}`;
}
