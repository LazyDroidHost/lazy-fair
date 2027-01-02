import { html, useState, useEffect, useRef, useDo, useClock, quick, sound, many, shake, confetti, Pic, Face, Button, Choice, StartOver, Champions, Countdown, Playing, Waiting } from '../lib.js';
import { Rivals, TeamScores } from '../teams.js';

const OWN = [['Strawberries', 'i/strawberry'], ['Blueberries', 'i/blueberries']];

// sides are the names and pictures of the two that pull: teams of the room, or the two that this booth has drawn.
const sides = (room) => room.view.names?.[0] ? room.view.names.map((name) => [name, 't/' + room.team(name).picture]) : OWN;

function Rope({ room, rope }) {
  const { teams } = room.view, [[left], [right]] = sides(room);
  const side = (i) => html`<div class=${'pullers n' + i}>${teams[i].slice(0, 6).map((id) => html`<${Face} key=${id} who=${room.who(id)} size="64" title=${room.who(id).name} />`)}${teams[i].length > 6 && html`<b>+${teams[i].length - 6}</b>`}</div>`;
  return html`<div class="ropefield" role="img" aria-label=${rope < 0 ? `The ${left} are ahead` : rope > 0 ? `The ${right} are ahead` : 'Nobody is ahead'}>
    <div class="middleline"></div><div class="rope" style=${{ transform: `translateX(${rope * 26}%)` }}>${side(0)}<span class="strand"></span><${Pic} of="i/knot" size="56" class="knotted" /><span class="strand"></span>${side(1)}</div></div>`;
}

function Teams({ room }) {
  const { view, me } = room, all = sides(room), wins = all === OWN ? view.wins : all.map(([name]) => room.team(name).points);
  return html`<div class="teams">${all.map(([name, pic], i) => html`<section key=${i} class=${`panel center team n${i}${view.phase === 'done' && view.winner === i ? ' best' : ''}`}><${Pic} of=${pic} size="72" /><h2>${name}</h2>${(wins[0] > 0 || wins[1] > 0) && html`<b class="huge">${wins[i]}</b>`}
    <ul class="scores">${view.teams[i].map((id) => html`<li key=${id} class=${id === me ? 'me' : ''}><${Face} who=${room.who(id)} size="36" />${room.who(id).name}</li>`)}</ul></section>`)}</div>`;
}

// Pull sends the taps in small bundles.
function Pull({ room, open, count, over }) {
  const { view } = room;
  const taps = useRef(0);
  const [down, press] = useState(0);
  const tap = (event) => { event?.preventDefault(); if (!open) return; taps.current++; press((n) => n + 1); shake(12); };
  useEffect(() => {
    if (!open) return;
    const send = () => { if (taps.current) { room.act('pull', { n: taps.current, round: view.round }); taps.current = 0; } };
    const timer = setInterval(send, 200);
    const key = (e) => { if ((e.key === ' ' || e.key === 'Enter') && !e.repeat && !document.querySelector('dialog[open]')) tap(e); };
    addEventListener('keydown', key);
    return () => { clearInterval(timer); removeEventListener('keydown', key); send(); };
  }, [open, view.round]);
  return html`<div class="buzzing"><button type="button" class=${`buzzer ${open ? 'pull' : ''} ${count ? 'counting' : ''}`} disabled=${!open} onPointerDown=${tap} onContextMenu=${(e) => e.preventDefault()}>
    <span key=${count || 'pull'} style=${open ? { scale: down % 2 ? '1.12' : '1' } : undefined}>${count || (over ? 'Phew!' : 'Pull!')}</span></button></div>`;
}

export function Tug({ room }) {
  const { view, me, isHost } = room;
  const [time, setTime] = useState(view.seconds);
  const [rope, setRope] = useState(0);
  const both = sides(room), own = both === OWN;
  const pulling = view.phase === 'pull', done = view.phase === 'done';
  const now = useClock(pulling ? view.endsAt : 0);
  const count = pulling ? Math.max(0, Math.ceil((view.openAt - now) / 1000)) : 0, open = pulling && !count && now < view.endsAt;
  const side = view.teams[0].includes(me) ? 0 : view.teams[1].includes(me) ? 1 : -1;
  useEffect(() => pulling ? quick.listen('tug', (news) => { if (news.round === view.round) setRope(news.rope); }) : undefined, [pulling, view.round]);
  useDo(count, () => { if (count) sound.knock(); else if (pulling) { sound.go(); if (side >= 0) shake([40, 40, 40]); } });
  useDo(view.phase + view.round, () => { if (!done) return; if (view.winner < 0) sound.sad(); else if (isHost || view.winner === side) confetti(['i/trophy', both[view.winner][1], 'i/flexed-biceps']); else sound.sad(); });
  const uneven = !view.teams[0].length || !view.teams[1].length;
  const start = () => { setRope(0); room.act('start', { seconds: Number(time), round: view.round }); };
  const settings = html`<div class="row middle"><label class="inline seconds">Seconds to pull<input type="number" inputmode="numeric" min="5" max="60" step="1" value=${time} onInput=${(e) => setTime(e.target.value)} /></label>
    ${own && html`<${Button} kind="small plain" onClick=${() => { sound.hop(); room.act('mix'); }}><${Pic} of="i/game-die" size="26" />Mix the teams<//>`}</div>`;
  const choose = room.teams.length > 1 && html`<${Choice} label="Who pulls" value=${view.own} onChange=${(on) => room.act('own', { on })} options=${[[false, 'Two of your teams'], [true, 'Everybody, in two new teams']]} />
    ${!own && html`<${Rivals} room=${room} names=${view.names} />`}`;
  if (view.phase === 'setup') return html`${!isHost && html`<p class="lead center">${side < 0 ? "You're only watching this time." : html`You pull for the <b>${both[side][0]}</b>. Warm up your thumbs!`}</p>`}<${Teams} room=${room} />
    ${isHost && html`<section class="panel center"><p>Everybody taps as fast as they can. The average of a team counts, so the teams don't have to be equal.${!own && ' The winners get a point for the team scores.'}</p>${choose}${settings}
      <${Button} kind="big" busy=${uneven} onClick=${start}>Grab the rope!<//>${uneven && html`<p>Both teams need at least one player.</p>`}<${Playing} room=${room} /></section>`}`;
  const best = done ? Object.entries(view.pulls || {}).sort((a, b) => b[1] - a[1])[0] : null;
  const winners = done && view.winner >= 0 ? [...view.teams[view.winner]].sort((a, b) => (view.pulls?.[b] || 0) - (view.pulls?.[a] || 0)) : [];
  const verdict = done && html`<h2 class="big">${view.winner < 0 ? 'Nobody moved an inch!' : `The ${both[view.winner][0]} win!`}</h2>${best && html`<p class="lead">The strongest thumb: ${best[0] === me ? 'yours' : room.who(best[0]).name}, with ${many(best[1], 'tap')}</p>`}`;
  return html`${pulling && !count && html`<${Countdown} view=${view} key=${view.round} />`}
    <${Rope} room=${room} rope=${done ? view.rope : rope} />
    ${done && (winners.length ? html`<${Champions} room=${room} ids=${winners}>${verdict}<//>` : html`<div class="verdict" aria-live="polite">${verdict}</div>`)}
    ${pulling && (side >= 0 ? html`<${Pull} room=${room} open=${open} count=${count} over=${now >= view.endsAt} />` : html`<div class="verdict">${count ? html`<div class="three" key=${count}>${count}</div>` : html`<h2>Pull! Pull! Pull!</h2>`}</div>`)}
    ${done && isHost && html`<div class="row middle"><${Button} kind="big" busy=${uneven} onClick=${start}>Again!<//></div>${settings}${!own && room.teams.length > 2 && html`<section class="panel center"><h2>Who is next?</h2>${choose}</section>`}`}
    ${done && html`<${Teams} room=${room} />${!own && html`<${TeamScores} room=${room} />`}`}
    ${isHost && html`<${StartOver} sure=${own && view.wins[0] + view.wins[1] > 0 && 'Delete all wins?'} onClick=${() => room.act('new')} />`}`;
}
