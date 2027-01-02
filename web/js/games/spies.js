import { html, useState, useDo, sound, many, shake, confetti, Pic, Face, Button, Choice, Countdown, Limit, Playing, StartOver, Waiting } from '../lib.js';
import { Ready, Rivals, Team, TeamPic, TeamScores, TeamWin, cheer, mine, wake } from '../teams.js';

const KINDS = ['a word of the first team', 'a word of the second team', 'nobody', 'the trap'];

function Setup({ room, seconds, setSeconds, onStart }) {
  return html`<section class="panel center"><${Pic} of="i/ninja" size="120" class="bob" /><h2>Who finds all of their words first?</h2>
    <p>Two teams look for their own words on the table. Each has a chief who knows where they are, and who may only say one word and a number. But one word is a trap: whoever turns it over has lost!</p>
    <${Rivals} room=${room} names=${room.view.names} /><${Limit} value=${seconds} usual=${90} onChange=${setSeconds}>Seconds for a clue, and for the guesses<//>
    <${Ready} room=${room} onClick=${onStart}>Put the words on the table<//><${Playing} room=${room} /></section>`;
}

function Clue({ room }) {
  const { view } = room;
  const [text, setText] = useState('');
  const [n, setN] = useState(2);
  return html`<form class="panel center" onSubmit=${(e) => { e.preventDefault(); if (text.trim() && room.act('clue', { text, n, round: view.round })) sound.pop(); }}>
    <label class="full">One word that leads your team to some of its words<input value=${text} required maxlength="24" autocomplete="off" onInput=${(e) => setText(e.target.value)} /></label>
    <p><b>How many words do you mean?</b></p><${Choice} label="How many words" value=${n} onChange=${setN} options=${[1, 2, 3, 4, 5, 6, 7, 8, 9].slice(0, Math.max(1, view.left[view.side])).map((i) => [i, String(i)])} />
    <button class="btn big">Give this clue</button></form>`;
}

export function Spies({ room }) {
  const { view, me, isHost } = room;
  const { phase, round, side, names } = view;
  const [seconds, setSeconds] = useState(view.seconds);
  const [chosen, choose] = useState(-1);
  const over = phase === 'over', chief = view.chiefs?.[side], chiefs = view.chiefs?.includes(me), ours = phase !== 'setup' && mine(room, names[side]);
  const may = phase === 'guess' && ours && !chiefs && !view.knew && view.pool.includes(me), now = may && chosen >= 0 && !view.cards[chosen].open ? chosen : -1;
  const open = view.cards?.filter((c) => c.open).length || 0, clue = view.clues?.[view.clues.length - 1];
  useDo(open, () => { if (open && !over) sound.knock(); });
  useDo(phase + side, () => {
    if (over) { if (view.trap) sound.buzz(); cheer(room, [names[view.winner]]); }
    else if (phase === 'clue' && chief === me || may) wake(); else if (phase !== 'setup') sound.hop();
  });
  useDo(round, () => choose(-1));
  const start = () => { if (room.act('start', { seconds, round })) scrollTo(0, 0); };
  if (phase === 'setup') return isHost ? html`<${Setup} room=${room} seconds=${seconds} setSeconds=${setSeconds} onStart=${start} /><${TeamScores} room=${room} />`
    : html`<${Waiting} of="i/ninja" title="Top secret">${room.host.name} is about to put 24 words on the table.<//>`;

  const Side = (i) => html`<section key=${i} class=${`spyteam n${i}${!over && side === i ? ' on' : ''}`}><${TeamPic} room=${room} name=${names[i]} size="44" /><b>${names[i]}</b><b class="count">${view.left[i]}</b>
    <small><${Face} who=${room.who(view.chiefs[i])} size="26" /><span>Chief: ${room.who(view.chiefs[i]).name}</span></small></section>`;
  const board = html`<div class="spyboard">${view.cards.map((card, i) => html`<button type="button" key=${i} class=${`spy k${card.kind}${card.open ? ' open' : ''}`} disabled=${!may || card.open} aria-pressed=${now === i} aria-label=${card.word + (card.kind >= 0 ? `, ${KINDS[card.kind]}` : '')}
      onClick=${() => { sound.pop(); choose(now === i ? -1 : i); }}>${card.kind === 3 && html`<${Pic} of="i/collision" size="22" />`}<span>${card.word}</span></button>`)}</div>`;
  return html`${over && html`<${TeamWin} room=${room} won=${[names[view.winner]]}>${view.trap ? `The ${names[1 - view.winner]} ran into the trap! ` : 'They found all of their words. '}<//>${isHost && html`<div class="row middle"><${Button} kind="big" onClick=${start}>Play again<//></div>`}`}
    <div class="spyteams">${[0, 1].map(Side)}</div>
    ${!over && view.endsAt > 0 && html`<${Countdown} view=${view} key=${view.openAt} />`}
    ${!over && html`<section class="panel center spyclue" aria-live="polite">${phase === 'clue' ? html`<h2>${chief === me ? "It's your turn! They need a clue" : `${room.who(chief).name} is thinking of a clue`}</h2>`
      : html`<p class="small">The clue for the ${names[side]}</p><p class="huge word">${clue.text} <span>${clue.number}</span></p><p>${may ? `Tap a word. You can turn over ${view.tries === 1 ? 'one more' : `up to ${view.tries}`}.` : `They can turn over ${view.tries === 1 ? 'one more' : `up to ${view.tries}`}.`}</p>`}</section>`}
    ${phase === 'clue' && chief === me && html`<${Clue} room=${room} key=${round} />`}
    ${board}
    ${may && html`<div class="row middle spychoice"><${Button} kind="big" busy=${now < 0} onClick=${() => { shake(20); room.act('turn', { n: now, round }); }}>${now < 0 ? 'Which one?' : `Turn over “${view.cards[now].word}”`}<//><${Button} kind="plain" onClick=${() => room.act('enough', { round })}>Enough<//></div>`}
    ${!over && view.knew && html`<p class="small center onsky">You were the chief and know the colors, so you only watch until the next game.</p>`}
    ${!over && view.knows && html`<p class="small center onsky">Only the chiefs see all colors. Keep your phone to yourself, and your face straight!</p>`}
    ${view.clues.length > 0 && html`<section class="panel"><h2>All clues</h2><ul class="scores">${view.clues.map((c, i) => html`<li key=${i}><${TeamPic} room=${room} name=${names[c.side]} size="32" />${c.text}<b>${c.number}</b></li>`)}</ul></section>`}
    ${over && html`<${TeamScores} room=${room} />${isHost && room.teams.length > 2 && html`<section class="panel center"><h2>Who is next?</h2><${Rivals} room=${room} names=${names} /></section>`}`}
    ${isHost && !over && html`<div class="row middle">${phase === 'clue' && html`<${Button} kind="small plain" onClick=${() => { sound.hop(); room.act('other', { round }); }}>Another chief<//>`}<${Button} kind="small plain" onClick=${() => room.act('skip', { round })}>End this turn<//></div>`}
    ${isHost && html`<${StartOver} sure=${!over && 'Stop this game?'} onClick=${() => room.act('new')} />`}`;
}
