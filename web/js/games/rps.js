import { html, useState, useEffect, useDo, useShow, pick, sound, confetti, shake, Pic, Face, Button, Choice, Waiting } from '../lib.js';

const THINGS = { rock: 'i/rock', paper: 'i/page-facing-up', scissors: 'i/scissors' };
const BEATS = { rock: 'Rock smashes scissors!', paper: 'Paper wraps rock!', scissors: 'Scissors cut paper!' };

function Setup({ room }) {
  const everybody = room.people;
  const [chosen, setChosen] = useState(everybody.length === 2 ? everybody.map((p) => p.id) : room.view.fighters.filter((id) => everybody.some((p) => p.id === id)));
  const [target, setTarget] = useState(room.view.target);
  // With only one guest, it's clear who fights.
  useEffect(() => { if (everybody.length === 2) setChosen(everybody.map((p) => p.id)); }, [everybody.length]);
  const fighters = chosen.filter((id) => everybody.some((p) => p.id === id));
  const toggle = (id) => { sound.pop(); setChosen(fighters.includes(id) ? fighters.filter((f) => f !== id) : [...fighters.slice(-1), id]); };
  return html`<div class="panel center">
    <h2>Who fights?</h2>
    ${everybody.length < 2 ? html`<p>You need somebody to fight. Let a guest scan the code first.</p>` : html`
      <div class="pickers">${everybody.map((p) => html`<button type="button" key=${p.id} class="picker" aria-pressed=${fighters.includes(p.id)} onClick=${() => toggle(p.id)}><${Face} who=${p} size="64" />${p.name}</button>`)}</div>
      ${everybody.length > 2 && html`<${Button} kind="small plain" onClick=${() => { sound.hop(); setChosen([...everybody].sort(() => Math.random() - 0.5).slice(0, 2).map((p) => p.id)); }}><${Pic} of="i/game-die" size="26" />Any two<//>`}
      <h3>Who wins first</h3><${Choice} label="Wins needed" value=${target} onChange=${setTarget} options=${[[1, 'One round'], [2, '2 rounds'], [3, '3 rounds'], [5, '5 rounds']]} />
      <${Button} kind="big" busy=${fighters.length !== 2} onClick=${() => { sound.go(); room.act('start', { ids: fighters, n: target }); }}>Fight!<//>`}
  </div>`;
}

function Fighter({ room, side, face, wins, mood }) {
  const who = room.who(room.view.fighters[side]);
  return html`<div class=${`fighter f${side} ${mood}`}>
    <div class="hand">${face}</div>
    <${Face} who=${who} size="110" data-hop=${who.id} /><b>${who.name}</b>
    <div class="stars" aria-label=${`${wins} of ${room.view.target}`}>${[...Array(room.view.target).keys()].map((i) => html`<${Pic} of="i/star" size="30" class=${i < wins ? '' : 'missing'} />`)}</div>
  </div>`;
}

export function Rps({ room }) {
  const { view, me } = room;
  const side = view.fighters.indexOf(me);
  const last = view.past?.[view.past.length - 1];
  const done = view.phase === 'show' || view.phase === 'over';
  const shaking = useShow(done ? view.round : 0, 1900) && done;
  const result = done && !shaking ? last : null;
  useEffect(() => {
    if (!shaking) return;
    const beats = [0, 480, 960].map((at) => setTimeout(() => { sound.knock(); shake(30); }, at));
    return () => beats.forEach(clearTimeout);
  }, [shaking]);
  useDo(result ? view.round : 0, () => {
    if (!result) return;
    if (view.phase === 'over') confetti(['i/star', 'i/trophy', 'i/rock', 'i/scissors']);
    else if (side >= 0 && result.winner === 1 - side) sound.sad();
    else sound.go();
  });

  if (view.phase === 'setup') {
    return room.isHost ? html`<${Setup} room=${room} />` : html`<${Waiting} of="i/crossed-swords" title="Who will fight?">${room.host.name} is choosing two fighters. Is it you?<//>`;
  }
  const wins = view.wins.map((n, i) => n - (shaking && last.winner === i ? 1 : 0));
  const face = (i) => {
    if (shaking) return html`<${Pic} of="i/rock" size="120" class="shaking" />`;
    const thing = result ? result.picks[i] : view.picks[i];
    if (thing) return html`<${Pic} of=${THINGS[thing]} size="120" class="plop" key=${view.round + thing} />`;
    return view.ready[i] ? html`<span class="plop ready">Ready!</span>` : html`<${Pic} of="i/thinking-face" size="84" class="bob" />`;
  };
  const mood = (i) => !result || result.winner < 0 ? '' : result.winner === i ? 'won' : 'lost';
  const winner = view.phase === 'over' && result ? room.who(view.fighters[result.winner]) : null;
  const may = room.isHost || side >= 0;
  return html`<div class="arena">
      <${Fighter} room=${room} side=${0} face=${face(0)} wins=${wins[0]} mood=${mood(0)} />
      <div class="versus">${shaking ? html`<${Pic} of="i/collision" size="90" class="shaking" />` : 'VS'}</div>
      <${Fighter} room=${room} side=${1} face=${face(1)} wins=${wins[1]} mood=${mood(1)} />
    </div>
    <div class="verdict" aria-live="polite">
      ${view.phase === 'pick' && (side < 0 ? html`<h2>Choose your weapons…</h2>` : view.picks[side] ? html`<h2>Locked in. Look innocent!</h2>` : html`<h2>Your choice?</h2>`)}
      ${shaking && html`<h2>Rock, paper, scissors…</h2>`}
      ${result && html`<h2>${winner ? `${winner.id === me ? 'You win' : winner.name + ' wins'} the fight!` : result.winner < 0 ? 'Great minds think alike. Again!' : BEATS[result.picks[result.winner]]}</h2>`}
    </div>
    ${view.phase === 'pick' && side >= 0 && !view.picks[side] && html`<div class="weapons">${Object.entries(THINGS).map(([name, pic]) => html`<button type="button" key=${name} class="weapon"
      onClick=${() => { sound.pop(); shake(20); room.act('pick', { text: name, round: view.round }); }}><${Pic} of=${pic} size="110" />${name}</button>`)}</div>`}
    ${result && may && html`<div class="row middle">${view.phase === 'over' ? html`<${Button} kind="big" onClick=${() => room.act('rematch', { round: view.round })}>Rematch!<//>` : html`<${Button} kind="big" onClick=${() => room.act('next', { round: view.round })}>Next round<//>`}</div>`}
    ${room.isHost && html`<div class="row middle"><${Button} kind="small plain" onClick=${() => room.act('stop')}>Other fighters<//></div>`}`;
}
