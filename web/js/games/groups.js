import { html, useState, useDo, sound, many, confetti, Pic, Face, Button, Stepper, StartOver, Choice, Waiting } from '../lib.js';

function plan(people, size, fewer) {
  const n = fewer ? Math.max(Math.floor(people / size), 1) : Math.ceil(people / size);
  const sizes = [...Array(n).keys()].map((i) => Math.floor(people / n) + (i < people % n ? 1 : 0));
  return n > 8 ? many(n, 'group') : `${many(n, 'group')}: ${sizes.join(' + ')}`;
}

export function Groups({ room }) {
  const { view, me, isHost } = room;
  const [size, setSize] = useState(view.size);
  const [fewer, setFewer] = useState(view.fewer);
  const groups = [...(view.groups || [])].sort((a, b) => b.ids.includes(me) - a.ids.includes(me));
  const mine = groups.find((g) => g.ids.includes(me));
  const people = view.pool.length;
  useDo(view.round, () => { if (groups.length) { if (mine || isHost) confetti(mine ? ['t/' + mine.picture] : groups.map((g) => 't/' + g.picture)); else sound.win(); } });
  const uneven = people % size !== 0 && people > size;
  return html`
    ${isHost && html`<section class="panel center">
      <div class="row middle"><b>People in a group</b><${Stepper} label="People in a group" value=${size} most=${Math.max(size, people, 2)} onChange=${setSize} /></div>
      ${uneven && html`<${Choice} label="If it doesn't work out" value=${fewer} onChange=${setFewer} options=${[[false, `Never more than ${size}`], [true, `Never fewer than ${size}`]]} />`}
      <p>${people < 2 ? 'Groups need at least two people.' : `${people} people make ${plan(people, size, fewer)}`}</p>
      <${Button} kind="big" busy=${people < 2} onClick=${() => { sound.go(); room.act('shuffle', { n: size, on: fewer, round: view.round }); }}>${groups.length ? 'Mix again' : 'Mix them up!'}<//>
      <p class="small">Tap people on the hill to leave them out, or yourself to join in.</p>
    </section>`}
    ${!isHost && !groups.length && html`<${Waiting} of="t/popcorn" title="Who will you end up with?">${room.host.name} is about to mix everybody up.<//>`}
    ${mine && html`<p class="lead center" aria-live="polite">You're in the <b>${mine.name}</b>!</p>`}
    ${!isHost && groups.length > 0 && !mine && html`<p class="lead center">You're not in a group this time.</p>`}
    <div class="groups" key=${view.round}>${groups.map((g, i) => html`<section class=${'group' + (g === mine ? ' mine' : '')} style=${{ animationDelay: Math.min(i * 0.12, 2) + 's' }}>
      <${Pic} of=${'t/' + g.picture} size="96" class="mascot" /><h2>${g.name}</h2>
      <ul>${g.ids.map((id) => html`<li key=${id} class=${id === me ? 'me' : ''}><${Face} who=${room.who(id)} size="44" />${room.who(id).name}</li>`)}</ul></section>`)}</div>
    ${isHost && groups.length > 0 && html`<${StartOver} onClick=${() => room.act('clear')} />`}`;
}
