import { html, useState, useEffect, useDo, useShow, useClock, sound, confetti, shake, Pic, Face, Button, Choice, Stepper, Countdown, StartOver, Waiting } from '../lib.js';

const THINGS = { rock: 'i/rock', paper: 'i/page-facing-up', scissors: 'i/scissors' };
const BEATS = { rock: 'Rock smashes scissors!', paper: 'Paper wraps rock!', scissors: 'Scissors cut paper!' };

function Setup({ room }) {
  const everybody = room.people;
  const [chosen, setChosen] = useState(everybody.length === 2 ? everybody.map((p) => p.id) : room.view.fighters.filter((id) => everybody.some((p) => p.id === id)));
  const [target, setTarget] = useState(room.view.target);
  const [time, setTime] = useState(room.view.seconds);
  // With only one guest, it's clear who fights.
  useEffect(() => { if (everybody.length === 2) setChosen(everybody.map((p) => p.id)); }, [everybody.length]);
  useDo(room.view.round, () => setChosen(room.view.fighters)); // Chance has chosen.
  const fighters = chosen.filter((id) => everybody.some((p) => p.id === id));
  const toggle = (id) => { sound.pop(); setChosen(fighters.includes(id) ? fighters.filter((f) => f !== id) : [...fighters.slice(-1), id]); };
  return html`<div class="panel center">
    <h2>Who fights?</h2>
    ${everybody.length < 2 ? html`<p>You need somebody to fight. Let a guest scan the code first.</p>` : html`
      <div class="pickers">${everybody.map((p) => html`<button type="button" key=${p.id} class="picker" aria-pressed=${fighters.includes(p.id)} onClick=${() => toggle(p.id)}><${Face} who=${p} size="64" />${p.name}</button>`)}</div>
      ${everybody.length > 2 && html`<${Button} kind="small plain" onClick=${() => { sound.hop(); room.act('any'); }}><${Pic} of="i/game-die" size="26" />Any two<//>`}
      <h3>Who wins first</h3><${Choice} label="Wins needed" value=${target} onChange=${setTarget} options=${[[1, 'One round'], [2, '2 rounds'], [3, '3 rounds'], [5, '5 rounds']]} />
      <div class="row middle"><span>Seconds to choose, each round</span><${Stepper} label="Seconds to choose" value=${time} most=${5} onChange=${setTime} /></div>
      <${Button} kind="big" busy=${fighters.length !== 2} onClick=${() => { sound.go(); room.act('start', { ids: fighters, n: target, seconds: time }); }}>Fight!<//>`}
  </div>`;
}

function Fighter({ room, side, face, wins, mood, crown }) {
  const who = room.who(room.view.fighters[side]);
  return html`<div class=${`fighter f${side} ${mood}`}>
    <div class="hand">${face}</div>
    <div class="face">${crown && html`<${Pic} of="i/crown" size="64" class="crown" />`}<${Face} who=${who} size="110" data-hop=${who.id} /></div><b>${who.name}</b>
    <div class="stars" aria-label=${`${wins} of ${room.view.target}`}>${[...Array(room.view.target).keys()].map((i) => html`<${Pic} of="i/star" size="30" key=${i} class=${i >= wins ? 'missing' : mood === 'won' && i === wins - 1 ? 'fresh' : ''} />`)}</div>
  </div>`;
}

export function Rps({ room }) {
  const { view, me } = room;
  const side = view.fighters.indexOf(me);
  const last = view.past?.[view.past.length - 1];
  const picking = view.phase === 'pick';
  const now = useClock(picking ? view.endsAt : 0);
  const early = picking && now < view.openAt, late = picking && view.endsAt > 0 && now >= view.endsAt;
  useDo(picking && !early ? view.round : 0, () => { if (picking && !early && !late) { sound.go(); if (side >= 0) shake(60); } });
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
    else if (result.winner < 0) sound.go();
    else if (result.winner === side) confetti(['i/star', THINGS[result.picks[side]]]);
    else if (side >= 0) sound.sad();
    else sound.win();
  });

  if (view.phase === 'setup') {
    return room.isHost ? html`<${Setup} room=${room} />` : html`<${Waiting} of="i/crossed-swords" title="Who will fight?">${room.host.name} is choosing two fighters. Is it you?<//>`;
  }
  const wins = view.wins.map((n, i) => n - (shaking && last.winner === i ? 1 : 0));
  const face = (i) => {
    if (shaking) return html`<${Pic} of="i/rock" size="120" class="shaking" />`;
    const thing = result ? result.picks[i] : view.picks[i];
    if (result && !thing) return html`<${Pic} of="i/sleeping-face" size="100" class="plop" />`;
    if (thing) return html`<${Pic} of=${THINGS[thing]} size="120" class="plop" key=${view.round + thing} />`;
    return view.ready[i] ? html`<span class="plop ready">Ready!</span>` : html`<${Pic} of="i/thinking-face" size="84" class="bob" />`;
  };
  const mood = (i) => !result || result.winner < 0 ? '' : result.winner === i ? 'won' : 'lost';
  const winner = view.phase === 'over' && result ? room.who(view.fighters[result.winner]) : null;
  const what = () => {
    if (winner) return `${winner.id === me ? 'You win' : winner.name + ' wins'} the fight!`;
    if (!result.picks[0] && !result.picks[1]) return 'Nobody chose in time. Again!';
    if (result.winner < 0) return 'Great minds think alike. Again!';
    const loser = view.fighters[1 - result.winner];
    return result.picks[1 - result.winner] ? BEATS[result.picks[result.winner]] : `${loser === me ? 'You were' : room.who(loser).name + ' was'} too slow!`;
  };
  return html`<div class=${`arena ${result?.winner >= 0 ? 'w' + result.winner : ''} ${winner ? 'final' : ''}`}>
      <${Fighter} room=${room} side=${0} face=${face(0)} wins=${wins[0]} mood=${mood(0)} crown=${winner && result.winner === 0} />
      <div class="versus">${shaking ? html`<${Pic} of="i/collision" size="90" class="shaking" />` : result?.winner >= 0 ? '' : 'VS'}</div>
      <${Fighter} room=${room} side=${1} face=${face(1)} wins=${wins[1]} mood=${mood(1)} crown=${winner && result.winner === 1} />
    </div>
    ${picking && view.endsAt > 0 && html`<${Countdown} view=${view} key=${view.round} />`}
    <div class="verdict" aria-live="polite">
      ${picking && (early ? html`<h2>Get ready…</h2>` : late ? html`<h2>Time's up!</h2>` : side < 0 ? html`<h2>Choose your weapons…</h2>` : view.picks[side] ? html`<h2>Locked in. Look innocent!</h2>` : html`<h2>Your choice?</h2>`)}
      ${shaking && html`<h2>Rock, paper, scissors…</h2>`}
      ${result && html`<h2 class=${winner ? 'big' : ''}>${what()}</h2>`}
    </div>
    ${picking && side >= 0 && !view.picks[side] && html`<div class="weapons">${Object.entries(THINGS).map(([name, pic]) => html`<button type="button" key=${name} class="weapon" disabled=${early || late}
      onClick=${() => { sound.pop(); shake(20); room.act('pick', { text: name, round: view.round }); }}><${Pic} of=${pic} size="110" />${name}</button>`)}</div>`}
    ${result && room.isHost && html`<div class="row middle">${view.phase === 'over' ? html`<${Button} kind="big" onClick=${() => room.act('rematch', { round: view.round })}>Rematch!<//>` : html`<${Button} kind="big" onClick=${() => room.act('next', { round: view.round })}>Next round<//>`}</div>`}
    ${result && !room.isHost && html`<p class="center">${room.host.name} ${view.phase === 'over' ? 'decides what comes next.' : 'starts the next round.'}</p>`}
    ${room.isHost && html`<${StartOver} onClick=${() => room.act('stop')} />`}`;
}
