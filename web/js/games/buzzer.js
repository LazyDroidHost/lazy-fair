import { html, useState, useEffect, useDo, useClock, sound, shake, nth, seconds, confetti, Pic, Face, Button, Stepper, StartOver, Podium, medal } from '../lib.js';

const EARLY = 500; // The server has the same number.

function Ranking({ room, buzzes, judge }) {
  const first = buzzes[0]?.ms;
  return html`<ol class="ranking">${buzzes.map((b, i) => html`<li key=${b.id} class=${(b.mark === 1 ? 'right' : b.mark === -1 ? 'wrongly' : '') + (b.id === room.me ? ' me' : '')}>
    ${medal(i)}<${Face} who=${room.who(b.id)} size="48" /><b class="name">${room.who(b.id).name}</b>
    <span class="time">${seconds(b.ms)}${i > 0 && html`<small>+${seconds(b.ms - first)}</small>`}</span>
    ${judge ? html`<span class="judge"><button type="button" aria-label=${`${room.who(b.id).name} is right`} aria-pressed=${b.mark === 1} onClick=${() => { sound.go(); room.act('mark', { id: b.id, n: b.mark === 1 ? 0 : 1, round: room.view.round }); }}><${Pic} of="i/check-mark-button" size="34" /></button>
      <button type="button" aria-label=${`${room.who(b.id).name} is wrong`} aria-pressed=${b.mark === -1} onClick=${() => { sound.sad(); room.act('mark', { id: b.id, n: b.mark === -1 ? 0 : -1, round: room.view.round }); }}><${Pic} of="i/cross-mark" size="34" /></button></span>`
      : b.mark !== 0 && html`<${Pic} of=${b.mark === 1 ? 'i/check-mark-button' : 'i/cross-mark'} size="30" />`}
  </li>`)}</ol>`;
}

export function Buzzer({ room }) {
  const { view, me, isHost } = room;
  const buzzes = view.buzzes || [];
  const mine = buzzes.findIndex((b) => b.id === me);
  const [pressed, setPressed] = useState(-1); // The round that I have pressed in. It shows at once, before the server knows.
  const [hasty, setHasty] = useState(-1); // The round in which I have tapped during the countdown.
  const early = view.early || hasty === view.round;
  const now = useClock(view.phase === 'open' ? view.openAt + (early ? EARLY : 0) : 0, 50);
  const count = view.phase === 'open' ? Math.max(0, Math.ceil((view.openAt - now) / 1000)) : 0; // Seconds until the buzzers open.
  const open = view.phase === 'open' && !count;
  const blocked = early && open && now < view.openAt + EARLY;
  useDo(count, () => { if (count) sound.knock(); });
  useDo(open ? view.round : 0, () => { if (open) { sound.go(); shake([40, 40, 40]); } });
  useDo(buzzes.length, () => { if (isHost && buzzes.length) sound.buzz(); });
  useDo(buzzes[mine]?.mark, () => { if (buzzes[mine]?.mark === 1) confetti(); else if (buzzes[mine]?.mark === -1) sound.sad(); });

  const buzz = (event) => {
    event?.preventDefault();
    if (count && !early && room.act('early', { round: view.round })) { setHasty(view.round); sound.sad(); shake(200); }
    if (!open || blocked || mine >= 0 || pressed === view.round) return;
    if (room.act('buzz', { round: view.round })) { setPressed(view.round); sound.buzz(); shake(120); }
  };
  useEffect(() => {
    if (isHost) return;
    const key = (e) => { if ((e.key === ' ' || e.key === 'Enter') && !e.repeat && !document.querySelector('dialog[open]')) buzz(e); };
    addEventListener('keydown', key);
    return () => removeEventListener('keydown', key);
  });

  useDo(view.phase, () => { if (view.phase === 'over') confetti(['i/trophy', 'i/star', 'i/1st-place-medal']); });

  const scores = Object.entries(view.scores).filter(([, n]) => n).sort((a, b) => b[1] - a[1]);
  const board = scores.length > 0 && html`<section class="panel"><h2>Points</h2><ul class="scores">${scores.map(([id, n]) => html`<li key=${id} class=${id === me ? 'me' : ''}><${Face} who=${room.who(id)} size="40" />${room.who(id).name}<b>${n}</b></li>`)}</ul></section>`;

  if (view.phase === 'over') return html`<${Podium} room=${room} people=${room.people.filter((p) => !p.host).map((p) => ({ id: p.id, score: view.scores[p.id] || 0 })).sort((a, b) => b.score - a.score)} />
    ${scores.length > 3 && board}
    ${isHost && html`<${StartOver} kind="big" sure="Delete all rounds and points?" onClick=${() => room.act('clear')}><${Button} kind="small plain" onClick=${() => { sound.pop(); room.act('resume'); }}>Keep playing<//><//>`}`;

  if (!isHost) {
    const down = mine >= 0 || pressed === view.round;
    return html`<div class="buzzing">
      <button type="button" class=${`buzzer ${open && !down && !blocked ? 'live' : ''} ${down ? 'down' : ''} ${count ? 'counting' : ''}`} disabled=${(!open || blocked) && !down && !count} onPointerDown=${buzz} onContextMenu=${(e) => e.preventDefault()}><span key=${count}>${count ? count : blocked ? 'Oops!' : down ? 'Buzzed!' : open ? 'Buzz!' : view.phase === 'closed' ? 'Closed' : 'Wait…'}</span></button>
      <h2 aria-live="polite">${mine >= 0 ? html`You're ${nth(mine + 1)}, after ${seconds(buzzes[mine].ms)}` : early && (count || blocked) ? 'Too early! Yours opens half a second later.' : count ? 'Get ready…' : open ? 'Hit it when you know it!' : view.phase === 'closed' ? 'Too late for this round.' : 'Keep your thumb warm.'}</h2>
    </div>
    ${buzzes.length > 0 && html`<section class="panel"><h2>Round ${view.number}</h2><${Ranking} room=${room} buzzes=${buzzes} /></section>`}${board}`;
  }
  return html`<section class="panel center">
      ${count ? html`<div class="three" key=${count}>${count}</div>` : html`<div class="lamp"><${Pic} of="i/police-car-light" size="130" class=${open ? 'flashing' : 'dim'} /></div>`}
      <h2>${count ? `Round ${view.number}: get ready…` : open ? `Round ${view.number}: the buzzers are open!` : view.number ? `Round ${view.number} is closed` : 'Ready for the first question?'}</h2>
      <div class="row middle">${view.phase === 'open' ? html`<${Button} kind="big" onClick=${() => room.act('close')}>Close the buzzers<//>`
        : html`<${Button} kind="big" onClick=${() => { sound.go(); room.act('open', { round: view.round }); }}>${view.number ? 'Next round' : 'Open the buzzers'}<//>`}</div>
      <div class="row middle"><span>A right answer is worth</span><${Stepper} label="Points for a right answer" value=${view.points} most=${10000} onChange=${(n) => room.act('points', { n })} /></div>
      <div class="row middle"><span>Seconds to count down</span><${Stepper} label="Seconds to count down" value=${view.wait} most=${5} onChange=${(n) => room.act('wait', { n })} /></div>
    </section>
    ${(open || buzzes.length > 0) && html`<section class="panel"><h2>Who buzzed</h2>${buzzes.length ? html`<${Ranking} room=${room} buzzes=${buzzes} judge=${true} />` : html`<p>Nobody yet. It's so quiet…</p>`}</section>`}
    ${board}
    ${view.past?.length > 0 && html`<details class="panel"><summary>Earlier rounds</summary>${view.past.map((r) => html`<h3 key=${r.round}>Round ${r.round}</h3><${Ranking} room=${room} buzzes=${r.buzzes} />`)}</details>`}
    ${view.number > 0 && html`<${StartOver} sure=${(view.past?.length > 0 || buzzes.length > 0 || scores.length > 0) && 'Delete all rounds and points?'} onClick=${() => room.act('clear')}>${view.phase === 'closed' && scores.length > 0 && html`<${Button} kind="small" onClick=${() => room.act('finish')}>Finish<//>`}<//>`}`;
}
