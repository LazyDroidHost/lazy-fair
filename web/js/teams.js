// What the team games share. The teams come from Group Mixer, and room.teams has them with their points.
import { html, sound, shake, confetti, many, places, medal, Pic, Face, Button, Champions, StartOver, Waiting } from './lib.js';

export const TeamPic = ({ room, name, size = 40, ...more }) => html`<${Pic} of=${'t/' + room.team(name).picture} size=${size} ...${more} />`;

export const mine = (room, name) => room.team(name).ids.includes(room.me);

// TeamScores are the points of the room, as soon as a team has some.
export function TeamScores({ room }) {
  const teams = places(room.teams.map((t) => ({ ...t, score: t.points })).sort((a, b) => b.score - a.score));
  return teams.length > 1 && teams[0].score > 0 && html`<section class="panel"><h2>Team scores</h2><ol class="ranking teamscores">${teams.slice(0, 10).map((t) => html`<li key=${t.name} class=${t.ids.includes(room.me) ? 'me' : ''}>${medal(t.place - 1)}<${Pic} of=${'t/' + t.picture} size="44" />
    <span class="name">${t.name}</span><b class="value">${t.score.toLocaleString('en-US')}</b></li>`)}</ol>${teams.length > 10 && html`<p class="small">and ${teams.length - 10} more</p>`}</section>`;
}

// GameScores are those of one game, the best first.
export const GameScores = ({ room, title, scores = room.view.scores, plus = {} }) => html`<section class="panel"><h2>${title}</h2><ul class="scores">${room.view.teams.map((name) => [name, scores[name] || 0]).sort((a, b) => b[1] - a[1]).map(([name, n]) => html`
  <li key=${name} class=${mine(room, name) ? 'me' : ''}><${TeamPic} room=${room} name=${name} />${name}<b>${n.toLocaleString('en-US')}</b>${plus[name] > 0 && html`<small class="plus">+${plus[name]}</small>`}</li>`)}</ul></section>`;

// TeamWin is the end of a game. Without a winner, nobody had a point.
export function TeamWin({ room, won, children }) {
  const people = won.flatMap((name) => room.team(name).ids);
  return people.length ? html`<${Champions} room=${room} ids=${people}><h2 class="big">The ${won.join(' and the ')} win!</h2><p>${children}${won.length > 1 ? 'Each of them gets' : 'The winners get'} 3 points for the team scores.</p><//>`
    : html`<${Waiting} of="i/loudly-crying-face" title="Nobody got a point">There is always a next time.<//>`;
}
// wonWith is how many points the winners have. Without a winner it's 0, and nobody sees it.
export const wonWith = ({ scores, won }) => scores[won[0]] || 0;
export const cheer = (room, won) => { if (room.isHost || won.some((name) => mine(room, name))) confetti(['i/trophy', 'i/star', ...won.map((name) => 't/' + room.team(name).picture)]); else sound.sad(); };

// Ready is the button that starts, or the way to get teams first.
export const Ready = ({ room, busy, children, onClick }) => room.teams.length > 1 ? html`<p class="lead">${many(room.teams.length, 'team')} are ready to play.</p><${Button} kind="big" busy=${busy} onClick=${onClick}>${children}<//>`
  : html`<p class="lead">First, you need teams.</p><${Button} kind="big" onClick=${() => { sound.hop(); room.act('goto', { game: 'groups' }); }}>To the Group Mixer<//>`;

// Rivals chooses the two teams that play against each other. With only two, there is nothing to choose.
export const Rivals = ({ room, names }) => room.teams.length > 2 && html`<div class="pickers">${room.teams.map((t) => html`<button type="button" key=${t.name} class="picker" aria-pressed=${names.includes(t.name)} onClick=${() => { sound.pop(); room.act('team', { value: t.name }); }}><${Pic} of=${'t/' + t.picture} size="56" />${t.name}</button>`)}</div>`;

export const Team = ({ room, name }) => html`<p class="lead turnof"><${TeamPic} room=${room} name=${name} size="48" />${name}</p>`;

// Speaker is before a turn: who is next, and the button with which they start.
export function Speaker({ room, button, children }) {
  const { speaker, team, round } = room.view, me = speaker === room.me, who = room.who(speaker);
  return html`<section class="panel center"><${Team} room=${room} name=${team} /><${Face} who=${who} size="130" class="bob" data-hop=${speaker} />
      <h2 aria-live="polite">${me ? "It's your turn!" : `${who.name} is next`}</h2><p>${children}</p>
      ${me && html`<${Button} kind="big" onClick=${() => room.act('go', { round })}>${button}<//>`}</section>
    ${room.isHost && html`<div class="row middle"><${Button} kind="small plain" onClick=${() => { sound.hop(); room.act('other', { round }); }}>Somebody else from this team<//><${Button} kind="small plain" onClick=${() => room.act('stop', { round })}>Skip this team<//></div>`}`;
}

// Judged is what came out of a turn. The host can tap the marks.
export const Judged = ({ room, got }) => got.length > 0 && html`<ul class="scores gotten">${got.map((w, n) => {
  const mark = html`<${Pic} of=${w.right ? 'i/check-mark-button' : 'i/cross-mark'} size="32" />`;
  return html`<li key=${n}>${room.isHost ? html`<button type="button" class="tick" aria-pressed=${w.right} aria-label=${`${w.word} counts`} onClick=${() => { sound.pop(); room.act('mark', { n, on: !w.right, round: room.view.round }); }}>${mark}</button>` : mark}${w.right ? w.word : html`<s>${w.word}</s>`}</li>`;
})}</ul>${room.isHost && html`<p class="small">Something should count, or not? Tap its mark.</p>`}`;

// Ending has the buttons below a game: to finish it or to go on, and to start over.
export const Ending = ({ room, sure, finish, resume }) => room.isHost && html`<${StartOver} sure=${sure} onClick=${() => room.act('new')}>
  ${finish && html`<${Button} kind="small" onClick=${() => { if (room.act('finish')) scrollTo(0, 0); }}>Finish<//>`}${resume && html`<${Button} kind="small plain" onClick=${() => { sound.pop(); room.act('resume'); }}>Keep playing<//>`}<//>`;

export const wake = () => { sound.go(); shake([60, 60, 60]); };
