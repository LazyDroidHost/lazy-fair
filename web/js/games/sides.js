import { html, useState, useDo, sound, many, pick, shake, confetti, picture, Pic, Face, Button, StartOver, Countdown, Limit, Waiting } from '../lib.js';

const PAIRS = `Pizza/Tacos, Cats/Dogs, Beach/Mountains, Coffee/Tea, Summer/Winter, Morning/Night, Books/Movies, Sushi/Hamburgers, Pancakes/Waffles, Train/Airplane, Camping/Hotel, Chocolate/Fries, Guitar/Piano, Rain/Snow,
  Football/Video games, Cake/Ice cream, Bike/Car, Cheese/Cookies, Unicorn/Dragon, Octopus/Penguin, Spaghetti/Rice, Cooking at home/Going to a restaurant, City/Farm, Fly like a parrot/Swim like a dolphin, See the future/Change the past,
  Live in a castle/Live on a rocket, Always sing/Always dance, Too hot/Too cold, Early bird/Night owl, Call/Text, Plan everything/See what happens, Window seat/Aisle seat, Popcorn/Candy, Roller coaster/Ferris wheel,
  Speak every language/Play every instrument, Robot butler/Ghost friend, Socks in bed/No socks in bed, Pineapple on pizza/Never ever, T-rex/Mammoth, Karaoke/Quiz night`.split(',').map((pair) => pair.trim().split('/'));

const look = (text, side) => picture(text, side ? 'i/kite' : 'i/balloon');

function Setup({ room }) {
  const [sides, setSides] = useState(() => pick(PAIRS));
  const [seconds, setSeconds] = useState(room.view.seconds);
  const edit = (i, text) => setSides(sides.map((s, j) => j === i ? text : s));
  return html`<form class="panel" onSubmit=${(e) => { e.preventDefault(); if (room.act('start', { text: sides[0], value: sides[1], seconds, round: room.view.round })) sound.go(); }}>
    <div class="twosides">${sides.map((text, i) => html`<label key=${i}><${Pic} of=${look(text, i)} size="96" />${i ? 'or that' : 'This'}<input value=${text} required maxlength="60" autocomplete="off" onInput=${(e) => edit(i, e.target.value)} /></label>`)}</div>
    <div class="row middle"><${Button} kind="small plain" onClick=${() => { sound.hop(); setSides(pick(PAIRS.filter((p) => p[0] !== sides[0]))); }}><${Pic} of="i/game-die" size="26" />Another pair<//></div>
    <${Limit} value=${seconds} usual=${20} onChange=${setSeconds}>Seconds to choose<//>
    <div class="row middle"><button class="btn big">Choose your side!</button></div>
  </form>`;
}

export function Sides({ room }) {
  const { view, me, isHost } = room;
  const done = view.phase === 'done';
  const on = [0, 1].map((side) => room.people.filter((p) => view.picks?.[p.id] === side));
  const all = on[0].length + on[1].length, best = on[0].length === on[1].length ? -1 : on[0].length > on[1].length ? 0 : 1;
  const texts = [view.this, view.that];
  useDo(view.phase, () => {
    if (view.phase === 'open') sound.go();
    if (done) { if (all && (isHost || view.picks[me] === best)) confetti(['i/star', look(texts[Math.max(best, 0)], best)]); else sound.win(); }
  });
  useDo(on.map((s) => s.length).join(), () => { if (view.phase === 'open') sound.hop(); });
  if (view.phase === 'setup') return isHost ? html`<${Setup} room=${room} key=${view.round} />` : html`<${Waiting} of="i/balance-scale" title="This or that?">${room.host.name} is thinking of two things. Get ready to run!<//>`;
  return html`${!done && view.endsAt > 0 && html`<${Countdown} view=${view} key=${view.round} />`}<div class=${'field' + (done ? ' done' : '')}>${texts.map((text, side) => html`<section key=${side} class=${`side n${side} ${done && best === side ? 'best' : ''}`}>
      <button type="button" class="sideBtn" aria-pressed=${view.picks[me] === side} disabled=${done} onClick=${() => { shake(20); room.act('pick', { n: side, round: view.round }); }}>
        <${Pic} of=${look(text, side)} size="140" class=${done && best !== side ? '' : 'bob'} /><span>${text}</span></button>
      <b class="count" aria-live="polite">${done && all ? Math.round(on[side].length / all * 100) + '%' : on[side].length}</b>
      <div class="herd">${on[side].map((p) => html`<span key=${p.id} title=${p.name} class=${p.id === me ? 'me' : ''}><${Face} who=${p} size="56" /></span>`)}</div></section>`)}
      <b class="or" aria-hidden="true">or</b></div>
    <div class="verdict" aria-live="polite">${done ? html`<h2 class="big">${!all ? 'Nobody moved!' : best < 0 ? 'Exactly half and half!' : on[1 - best].length ? `${texts[best]}!` : `Everybody: ${texts[best]}!`}</h2>`
      : view.picks[me] === undefined ? html`<h2>Tap your side!</h2>` : html`<p>You can still run to the other side.</p>`}</div>
    ${isHost && html`<div class="row middle">${done ? html`<${Button} kind="big" onClick=${() => room.act('new')}>Next pair<//>` : html`<${Button} kind="big" busy=${!all} onClick=${() => room.act('reveal', { round: view.round })}>Stop! Nobody moves<//>`}</div>
      ${!done && html`<p class="center">${many(all, 'person has', 'people have')} a side.</p>`}
      ${!done && html`<${StartOver} onClick=${() => room.act('new')} />`}`}`;
}
