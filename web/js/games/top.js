import { html, useState, useDo, sound, many, shake, confetti, Pic, Button, Countdown, Limit, Playing, Waiting } from '../lib.js';
import { Ending, GameScores, Ready, Team, TeamPic, TeamScores, TeamWin, cheer, mine, wake } from '../teams.js';

function Setup({ room, seconds, setSeconds, onStart }) {
  return html`<section class="panel center"><${Pic} of="i/clipboard" size="120" class="bob" /><h2>What comes to mind first?</h2>
    <p>Each question has six hidden answers, and the best one is worth the most. The teams take turns with one answer each. After two wrong ones, a team is out until the next question.</p>
    <${Limit} value=${seconds} usual=${30} onChange=${setSeconds}>Seconds for each answer<//>
    <${Ready} room=${room} onClick=${onStart}>Ask the first question<//><${Playing} room=${room} /></section>`;
}

function Answer({ room }) {
  const [text, setText] = useState('');
  return html`<form class="panel center" onSubmit=${(e) => { e.preventDefault(); if (text.trim() && room.act('answer', { text, round: room.view.round })) { sound.pop(); setText(''); } }}>
    <label class="full">Talk it over. Then one of you types your answer<input value=${text} required maxlength="40" autocomplete="off" onInput=${(e) => setText(e.target.value)} /></label>
    <button class="btn big">That's our answer</button></form>`;
}

export function Top({ room }) {
  const { view, isHost } = room;
  const { phase, round, last } = view, ours = phase === 'ask' && mine(room, view.team);
  const [seconds, setSeconds] = useState(view.seconds);
  useDo(phase + round, () => {
    if (phase === 'over') { cheer(room, view.won); return; }
    if (last?.team && last.right) { if (mine(room, last.team)) confetti(['i/star', 't/' + room.team(last.team).picture]); else sound.win(); }
    else if (last?.team) { sound.buzz(); if (mine(room, last.team)) shake(200); }
    else if (ours) wake(); else sound.go();
  });
  const next = () => { if (room.act('next', { seconds, round })) scrollTo(0, 0); };
  if (phase === 'setup') return isHost ? html`<${Setup} room=${room} seconds=${seconds} setSeconds=${setSeconds} onStart=${next} />`
    : html`<${Waiting} of="i/clipboard" title="What comes to mind first?">${room.host.name} is about to ask the teams.<//>`;
  const sure = 'Delete the points of this game?';
  if (phase === 'over') return html`<${TeamWin} room=${room} won=${view.won}>${many(view.scores[view.won[0]], 'point')} in ${many(view.asked, 'question')}. <//><${GameScores} room=${room} title="This game" /><${TeamScores} room=${room} /><${Ending} room=${room} sure=${sure} resume />`;

  const show = phase === 'show', misses = (name) => html`<span class="misses" aria-label=${many(view.misses[name] || 0, 'wrong answer')}>${[...Array(view.misses[name] || 0).keys()].map((i) => html`<${Pic} key=${i} of="i/cross-mark" size="24" />`)}</span>`;
  return html`<p class="progress">Question ${view.asked}</p><h2 class="question" key=${view.asked}>${view.text}</h2>
    ${!show && view.endsAt > 0 && html`<${Countdown} view=${view} key=${round} />`}
    <ol class="topboard">${view.answers.map((a, i) => html`<li key=${i} class=${a.team ? 'found' : a.text ? 'missed' : ''}><b class="place">${i + 1}</b><span>${a.text}</span>${a.team && html`<${TeamPic} room=${room} name=${a.team} size="36" title=${a.team} />`}<b class="worth">${a.points}</b></li>`)}</ol>
    <p class="lead center" aria-live="polite">${last.team && (last.right ? html`<b>${last.text}</b> is on the board!` : last.text ? html`<b>${last.text}</b> is not on the board.` : `The ${last.team} had no answer.`)}</p>
    ${!show && html`<section class="panel center"><${Team} room=${room} name=${view.team} /><h2>${ours ? "It's your turn!" : 'Their turn. What would you say?'}</h2></section>${ours && html`<${Answer} room=${room} key=${round} />`}`}
    ${isHost && html`<div class="row middle">${show ? html`<${Button} kind="big" onClick=${next}>Next question<//>`
      : html`<${Button} kind="small plain" onClick=${() => room.act('skip', { round })}>They don't know<//><${Button} kind="small plain" onClick=${() => room.act('reveal', { round })}>Show all answers<//>`}</div>`}
    <section class="panel"><h2>Points so far</h2><ul class="scores">${[...view.teams].sort((a, b) => (view.scores[b] || 0) - (view.scores[a] || 0)).map((name) => html`<li key=${name} class=${mine(room, name) ? 'me' : ''}><${TeamPic} room=${room} name=${name} />${name}<b>${view.scores[name] || 0}</b>${misses(name)}</li>`)}</ul></section>
    <${Ending} room=${room} sure=${sure} finish=${show} />`;
}
