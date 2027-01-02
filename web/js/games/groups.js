import { html, useState, useDo, sound, many, confetti, Pic, Face, Button, Stepper, StartOver, Choice, Waiting } from '../lib.js';
import { TeamScores } from '../teams.js';

const PLAY = [['quiz', 'Quiz Show'], ['three', 'Three Rounds'], ['top', 'Top Answers'], ['dontsay', "Don't Say It"], ['spies', 'Word Spies'], ['race', 'Doodle Race'], ['tug', 'Tug of War']];

function plan(people, size, fewer) {
  const n = fewer ? Math.max(Math.floor(people / size), 1) : Math.ceil(people / size);
  const sizes = [...Array(n).keys()].map((i) => Math.floor(people / n) + (i < people % n ? 1 : 0));
  return n > 8 ? many(n, 'group') : `${many(n, 'group')}: ${sizes.join(' + ')}`;
}

export function Groups({ room }) {
  const { view, me, isHost } = room;
  const [size, setSize] = useState(view.size);
  const [fewer, setFewer] = useState(view.fewer);
  const [judging, judge] = useState(false);
  const points = room.teams.some((g) => g.points), sure = points && 'All team scores start at zero then. Go on?';
  const groups = [...room.teams].sort((a, b) => b.ids.includes(me) - a.ids.includes(me));
  const mine = groups.find((g) => g.ids.includes(me));
  const people = view.pool.length;
  useDo(view.round, () => { if (groups.length) { if (mine || isHost) confetti(mine ? ['t/' + mine.picture] : groups.map((g) => 't/' + g.picture)); else sound.win(); } });
  const uneven = people % size !== 0 && people > size;
  return html`
    ${isHost && html`<section class="panel center">
      <div class="row middle"><b>People in a group</b><${Stepper} label="People in a group" value=${size} most=${Math.max(size, people, 2)} onChange=${setSize} /></div>
      ${uneven && html`<${Choice} label="If it doesn't work out" value=${fewer} onChange=${setFewer} options=${[[false, `Never more than ${size}`], [true, `Never fewer than ${size}`]]} />`}
      <p>${people < 2 ? 'Groups need at least two people.' : `${people} people make ${plan(people, size, fewer)}`}</p>
      <${Button} kind="big" busy=${people < 2} onClick=${() => { if (sure && !confirm(sure)) return; sound.go(); judge(false); room.act('shuffle', { n: size, on: fewer, round: view.round }); }}>${groups.length ? 'Mix again' : 'Mix them up!'}<//>
      <p class="small">Tap people on the hill to leave them out, or yourself to join in.</p>
    </section>`}
    ${!isHost && !groups.length && html`<${Waiting} of="t/popcorn" title="Who will you end up with?">${room.host.name} is about to mix everybody up.<//>`}
    ${mine && html`<p class="lead center" aria-live="polite">You're in the <b>${mine.name}</b>!</p>`}
    ${!isHost && groups.length > 0 && !mine && html`<p class="lead center">You're not in a group this time.</p>`}
    ${!judging && html`<${TeamScores} room=${room} />`}
    <div class="groups" key=${view.round}>${groups.map((g, i) => html`<section class=${'group' + (g === mine ? ' mine' : '')} style=${{ animationDelay: Math.min(i * 0.12, 2) + 's' }}>
      <${Pic} of=${'t/' + g.picture} size="96" class="mascot" /><h2>${g.name}</h2>
      ${judging && isHost && html`<${Stepper} label=${`Points of the ${g.name}`} value=${g.points} least=${0} most=${9999} onChange=${(n) => room.act('points', { value: g.name, n: n - g.points })} />`}
      <ul>${g.ids.map((id) => html`<li key=${id} class=${id === me ? 'me' : ''}><${Face} who=${room.who(id)} size="44" />${room.who(id).name}</li>`)}</ul></section>`)}</div>
    ${isHost && groups.length > 1 && html`<section class="panel center"><h2>These are your teams</h2><p>They and their scores stay for all team games, until you mix again.</p>
      <div class="row middle">${PLAY.map(([game, name]) => html`<${Button} key=${game} kind="small" onClick=${() => { sound.go(); room.act('goto', { game }); if (game === 'quiz') room.act('teams', { game, on: true }); }}>${name}<//>`)}</div><div class="row middle">
        <${Button} kind="small plain" onClick=${() => { sound.pop(); judge(!judging); }}>${judging ? 'Done' : 'Change the scores'}<//></div></section>`}
    ${isHost && groups.length > 0 && html`<${StartOver} sure=${sure} onClick=${() => room.act('clear')} />`}`;
}
