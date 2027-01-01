import { html, useState, useDo, useClock, sound, many, nth, shake, confetti, medal, Pic, Face, Button, Choice, Stepper, Switch, StartOver, Playing, Waiting } from '../lib.js';

const LETTERS = 'BINGO';
const column = (n) => Math.floor((n - 1) / 15);
const Ball = ({ n, small }) => html`<span class=${`ball b${column(n)}${small ? ' tiny' : ''}`}><small>${LETTERS[column(n)]}</small>${n}</span>`;

// Pace lets the numbers come by themselves. Without that, onChange gets 0.
const Pace = ({ auto, seconds, onChange }) => html`<div class="limit"><${Switch} on=${auto} onChange=${(on) => onChange(on ? seconds : 0)}>The numbers come by themselves<//>
  ${auto && html`<div class="row middle"><span>Seconds between two</span><${Stepper} label="Seconds between two numbers" value=${seconds} least=${2} most=${30} onChange=${onChange} /></div>`}</div>`;

function Soon({ view }) {
  const now = useClock(view.endsAt);
  return html`<div class="timer soon" aria-hidden="true"><div style=${{ transform: `scaleX(${Math.min(1, Math.max(0, (view.endsAt - now) / (view.endsAt - view.openAt)))})` }}></div></div>`;
}

function Setup({ room }) {
  const { view } = room;
  const [full, setFull] = useState(view.full);
  const [pace, setPace] = useState(view.auto ? view.seconds : 0);
  const none = !view.pool.length;
  return html`<section class="panel center"><${Pic} of="i/pool-8-ball" size="120" class="bob" /><h2>What makes a bingo?</h2>
    <${Choice} label="What makes a bingo" value=${full} onChange=${setFull} options=${[[false, 'One line'], [true, 'The full card']]} />
    <p class="small">${full ? 'All 24 numbers. This takes a while.' : 'Five in a row: across, down or diagonal.'}</p>
    <${Pace} auto=${pace > 0} seconds=${pace || view.seconds} onChange=${setPace} />
    <${Button} kind="big" busy=${none} onClick=${() => { if (room.act('start', { on: full, seconds: pace, round: view.round })) sound.go(); }}>Hand out the cards<//>
    ${none && html`<p>Somebody has to play.</p>`}<${Playing} room=${room} /></section>`;
}

function Card({ room }) {
  const { view } = room;
  return html`<div class="bingocard"><div class="heads" aria-hidden="true">${[...LETTERS].map((l, i) => html`<b key=${l} class=${'b' + i}>${l}</b>`)}</div>
    <div class="cells">${view.card.map((n, i) => {
      const on = view.marks >> i & 1;
      return n ? html`<button type="button" key=${i} aria-pressed=${!!on} aria-label=${`${LETTERS[i % 5]} ${n}`} onClick=${() => { if (!on) { sound.pop(); shake(15); room.act('cross', { n, round: view.round }); } }}>${n}${on ? html`<span class="stamp plop" aria-hidden="true"></span>` : ''}</button>`
        : html`<span key=${i} class="freebie"><${Pic} of="i/star" size="40" /></span>`;
    })}</div></div>`;
}

export function Bingo({ room }) {
  const { view, me, isHost } = room;
  const called = view.called || [], last = called[called.length - 1];
  const winners = view.winners || [], newest = winners[winners.length - 1];
  const won = winners.some((w) => w.id === me);
  useDo(called.length, () => { if (called.length) sound.knock(); });
  useDo(winners.length, () => { if (winners.length) { if (newest.id === me || isHost) confetti(['i/confetti-ball', 'i/star', 'i/pool-8-ball']); else sound.win(); } });
  if (view.phase === 'setup') return isHost ? html`<${Setup} room=${room} />` : html`<${Waiting} of="i/pool-8-ball" title="Your card is being printed">${room.host.name} hands them out in a moment.<//>`;
  const end = called.length === 75, runs = view.endsAt > 0;
  const next = () => view.auto && !end ? room.act('pause', { on: runs, round: view.round }) : room.act('call', { n: called.length, round: view.round });
  return html`<div class=${'bingo' + (view.card ? ' withcard' : '')}>
    <section class=${'panel caller' + (last ? '' : ' first')}><div class="newest" aria-live="polite">${last ? html`<span class="plop bigball" key=${last}><${Ball} n=${last} /></span>` : html`<h2>Ready for the first number?</h2>`}</div>
      ${called.length > 1 && html`<div class="lately" aria-label="The numbers before">${called.slice(-6, -1).reverse().map((n) => html`<${Ball} key=${n} n=${n} small=${true} />`)}</div>`}
      ${isHost && html`<${Button} kind="big" busy=${end} onClick=${next}>${end ? 'That was all of them' : view.auto ? runs ? 'Pause' : 'Go on' : called.length ? 'Next number' : 'Draw a number'}<//>`}
      <p class="small">${many(called.length, 'number')} so far.${view.soon ? ` ${many(view.soon, 'player needs', 'players need')} only one more!` : ''}${view.auto && !runs && !end ? ' Paused.' : ''}</p>${runs && html`<${Soon} view=${view} key=${called.length} />`}</section>
    ${view.card && html`<section class="mycard"><${Card} room=${room} />
      ${won ? html`<p class="lead center">Bingo! You came ${nth(1 + winners.filter((w) => w.after < winners.find((x) => x.id === me).after).length)}.</p>` : html`<div class="row middle"><${Button} kind=${'big' + (view.missing ? '' : ' ready-now')} busy=${view.missing > 0} onClick=${() => { shake([60, 40, 60]); room.act('bingo', { round: view.round }); }}>${view.missing ? `${view.missing} to go` : 'Bingo!'}<//></div>`}</section>`}
    ${isHost && !end && html`<section class="panel center pace"><${Pace} auto=${view.auto} seconds=${view.seconds} onChange=${(seconds) => room.act('auto', { seconds, round: view.round })} /></section>`}
    </div>
    ${winners.length > 0 && html`<section class="panel"><h2 aria-live="polite">${newest.id === me ? 'You have' : room.who(newest.id).name + ' has'} a bingo!</h2><ol class="ranking">${winners.map((w) => html`<li key=${w.id} class=${w.id === me ? 'me' : ''}>${medal(winners.filter((o) => o.after < w.after).length)}<${Face} who=${room.who(w.id)} size="48" /><b class="name">${room.who(w.id).name}</b><span class="time"><b class="value">${w.after}</b><small>${w.after === 1 ? 'number' : 'numbers'}</small></span></li>`)}</ol></section>`}
    ${called.length > 0 && html`<details class="panel" open=${isHost}><summary>All numbers so far</summary><div class="board">${[...Array(75).keys()].map((i) => html`<span key=${i} class=${called.includes(i + 1) ? 'b' + column(i + 1) : ''}>${i + 1}</span>`)}</div></details>`}
    ${isHost && html`<${StartOver} sure=${called.length > 0 && 'Take back all cards?'} onClick=${() => room.act('new')} />`}`;
}
