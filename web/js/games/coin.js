import { html, useState, useDo, useShow, sound, many, shake, confetti, Pic, Face, Button, StartOver, Champions, Countdown, Playing, Waiting } from '../lib.js';

const SIDES = [['Heads', 'a/lion'], ['Tails', 'a/peacock']]; // One has a big head, the other one a big tail.
const FLIGHT = 2200; // style.css has the same number.

// The side that it lands on comes first. The other one is only there while it flies.
const Money = ({ side = 0, flying }) => html`<div class=${'coin' + (flying ? ' flying' : '')} aria-hidden="true"><div>${[side, 1 - side].map((i) => html`<span key=${i}><${Pic} of=${SIDES[i][1]} size="110" /></span>`)}</div></div>`;

function Setup({ room, onStart }) {
  const { view } = room;
  const [seconds, setSeconds] = useState(view.seconds);
  const few = view.pool.length < 2;
  return html`<section class="panel center"><${Money} /><h2>Who is the last one standing?</h2>
    <p>Everybody picks heads or tails, and then the coin flies. Whoever is wrong is out. It works for two people, and even better for a hundred.</p>
    <label class="inline seconds">Seconds to pick<input type="number" inputmode="numeric" min="5" max="60" step="1" value=${seconds} onInput=${(e) => setSeconds(e.target.value)} /></label>
    <${Button} kind="big" busy=${few} onClick=${() => onStart(Number(seconds))}>Everybody, stand up!<//>
    ${few && html`<p>This needs at least two players.</p>`}<${Playing} room=${room} /></section>`;
}

export function Coin({ room }) {
  const { view, me, isHost } = room;
  const { phase, round, side } = view, landed = phase === 'show' || phase === 'done';
  const flying = useShow(view.flips || 0, FLIGHT) && landed && view.flips > 0;
  const standing = view.in?.includes(me), played = view.players?.includes(me), picked = view.mine !== undefined;
  useDo(phase + round, () => { if (phase === 'pick') { sound.go(); if (standing) shake(40); } if (phase === 'show') sound.hop(); });
  useDo(view.done.length, () => { if (phase === 'pick' && view.done.length) sound.pop(); });
  useDo(landed && !flying ? phase + round : '', () => {
    if (!landed || flying) return;
    if (phase === 'done') { if (isHost || standing) confetti(['i/coin', 'i/star', 'i/crown']); else sound.win(); }
    else if (picked && !standing) { sound.sad(); shake(200); }
    else sound.win();
  });
  const start = (seconds) => { if (room.act('start', { seconds, round })) scrollTo(0, 0); };
  if (phase === 'setup') return isHost ? html`<${Setup} room=${room} onStart=${start} key=${round} />`
    : html`<${Waiting} of="i/coin" title="Heads or tails?">${room.host.name} is about to flip a coin. Whoever is wrong is out!<//>`;
  const over = (sure) => isHost && html`<${StartOver} sure=${sure} onClick=${() => room.act('new')} />`;

  if (phase === 'pick') return html`<p class="progress" aria-live="polite">${many(view.in.length, 'person is', 'people are')} still standing</p>
    <${Countdown} view=${view} key=${round} />
    ${standing ? html`<div class="field short">${SIDES.map(([name, of], i) => html`<section key=${i} class=${'side n' + i}><button type="button" class="sideBtn" aria-pressed=${view.mine === i}
        onClick=${() => { shake(20); sound.pop(); room.act('pick', { n: i, round }); }}><${Pic} of=${of} size="140" class="bob" /><span>${name}</span></button></section>`)}<b class="or" aria-hidden="true">or</b></div>
        <div class="verdict">${picked ? html`<h2>${SIDES[view.mine][0]} it is. Fingers crossed!</h2>` : html`<h2>Pick a side, or you're out!</h2>`}</div>`
      : html`<section class="panel center"><${Money} /><h2>Heads or tails?</h2><p>${played ? "You're out. Cheer for the others!" : isHost ? 'The players pick a side on their phones.' : "You're only watching this time."}</p>
        <p class="lead">${view.done.length} of ${view.in.length} have picked</p><div class="herd">${view.in.map((id) => html`<span key=${id} title=${room.who(id).name}><${Face} who=${room.who(id)} size="56" /></span>`)}</div></section>`}
    ${over('Stop this game?')}`;

  const on = [0, 1].map((i) => room.people.filter((p) => view.picks[p.id] === i));
  const saved = on[side].length === 0 && view.in.length > 0;
  const toss = view.flips > 0 && html`<section class="panel center toss"><${Money} side=${side} flying=${flying} key=${view.flips} />
    <h2 aria-live="polite">${flying ? 'Up it goes…' : `${SIDES[side][0]}!`}</h2>${!flying && phase === 'show' && html`<p class="lead">${saved ? 'Nobody was right, so all who picked a side stay!' : standing ? "You're still standing!" : picked ? "You're out. Cheer for the others!" : `${many(view.in.length, 'person is', 'people are')} still standing`}</p>`}</section>`;
  if (phase === 'done' && !flying) return html`<${Champions} room=${room} ids=${view.in}><p class="call">${standing ? 'You are the last one standing!' : 'is the last one standing!'}</p><p>${many(view.players.length, 'player')}, ${many(view.flips, 'flip')}</p><//>${toss}
    ${isHost && html`<div class="row middle"><${Button} kind="big" onClick=${() => start(view.seconds)}>Play again<//></div>`}${over()}`;
  return html`${toss}<div class=${'field short' + (flying ? '' : ' done')}>${SIDES.map(([name], i) => html`<section key=${i} class=${`side n${i}${!flying && side === i ? ' best' : ''}`}><h2>${name}</h2><b class="count">${on[i].length}</b>
      <div class="herd">${on[i].map((p) => html`<span key=${p.id} title=${p.name} class=${p.id === me ? 'me' : ''}><${Face} who=${p} size="56" /></span>`)}</div></section>`)}</div>
    ${isHost && html`<div class="row middle"><${Button} kind="big" busy=${flying} onClick=${() => room.act('next', { round })}>Next flip<//></div>`}${over('Stop this game?')}`;
}
