import { html, useState, useDo, sound, many, pick, confetti, medal, Pic, Face, Button, StartOver, Champions, Countdown, Limit, Playing, Waiting } from '../lib.js';

// Only what people can laugh about themselves.
const IDEAS = `get lost in a supermarket; become famous by accident; survive on a desert island; laugh at the worst moment; adopt ten cats; win a cooking show; forget their own birthday; talk to plants; fall asleep at a party; write a bestseller;
  eat dessert first; become a pirate; know the answer to everything; sing in the shower; dance on a table; befriend a ghost; win the lottery and lose the ticket; be late to their own wedding; move to another country; build a robot;
  cry at a cartoon; bring snacks for everybody; fly to Mars; start a band; win an argument with a parrot; read the manual; lose their phone while holding it; have a secret talent; wave at somebody they don't know; run a marathon for the free food;
  plan a holiday two years ahead; become a superhero; invent a new dance; still be awake at sunrise; send a text to the wrong person; make friends in an elevator; survive a zombie movie; name their car; host the best party; live in a castle`.split(';').map((s) => s.trim());

function Setup({ room }) {
  const [text, setText] = useState(() => pick(IDEAS));
  const [seconds, setSeconds] = useState(room.view.seconds);
  const few = room.view.pool.length < 2;
  return html`<form class="panel center" onSubmit=${(e) => { e.preventDefault(); if (room.act('start', { text, seconds, round: room.view.round })) sound.go(); }}>
    <${Pic} of="i/zany-face" size="110" class="bob" />
    <label class="full">Who's most likely to…<textarea rows="2" required maxlength="160" value=${text} onInput=${(e) => setText(e.target.value)}></textarea></label>
    <${Button} kind="small plain" onClick=${() => { sound.hop(); setText(pick(IDEAS.filter((i) => i !== text))); }}><${Pic} of="i/game-die" size="26" />Another idea<//>
    <${Limit} value=${seconds} usual=${30} onChange=${setSeconds}>Seconds to vote<//>
    <button class="btn big" disabled=${few}>Ask everybody</button>
    ${few && html`<p>There have to be at least two people to choose from.</p>`}
    <${Playing} room=${room} />
  </form>`;
}

export function Likely({ room }) {
  const { view, me, isHost } = room;
  const done = view.phase === 'done';
  const rows = Object.entries(view.counts || {}).sort((a, b) => b[1] - a[1]);
  const best = rows.filter(([, n]) => n === rows[0][1]).map(([id]) => id);
  useDo(view.phase, () => {
    if (view.phase === 'open') sound.go();
    if (done) { if (!best.length) sound.sad(); else if (isHost || best.includes(me)) confetti(['i/crown', 'i/star', 'i/zany-face']); else sound.win(); }
  });
  useDo(view.done?.length, () => { if (isHost && view.phase === 'open') sound.pop(); });
  if (view.phase === 'setup') return isHost ? html`<${Setup} room=${room} key=${view.round} />` : html`<${Waiting} of="i/zany-face" title="Who is it going to be?">${room.host.name} is choosing a question. Be nice!<//>`;
  const title = html`<h2 class="question">Who's most likely to ${view.question.replace(/[?\s]+$/, '')}?</h2>`;
  if (done) return html`${title}${best.length ? html`<${Champions} room=${room} ids=${best}><h2 class="big" aria-live="polite">${best.length === 1 && best[0] === me ? "It's you!" : best.length > 6 ? `${best.length} people, side by side!` : best.map((id) => room.who(id).name).join(' & ') + '!'}</h2><//>` : html`<${Waiting} of="i/flying-saucer" title="Nobody has a vote" />`}
    ${rows.length > 1 && html`<section class="panel"><ol class="ranking">${rows.map(([id, n]) => { const place = rows.findIndex((r) => r[1] === n); return html`<li key=${id} class=${id === me ? 'me' : ''}>${medal(place)}<${Face} who=${room.who(id)} size="48" /><b class="name">${room.who(id).name}</b><span class="time"><b class="value">${many(n, 'vote')}</b></span></li>`; })}</ol></section>`}
    ${isHost && html`<div class="row middle"><${Button} kind="big" onClick=${() => room.act('new')}>Next question<//></div>`}`;
  return html`${title}${view.endsAt > 0 && html`<${Countdown} view=${view} key=${view.round} />`}<section class="panel"><div class="pickers">${view.pool.map((id) => html`<button type="button" key=${id} class="picker" aria-pressed=${view.mine === id} onClick=${() => { sound.pop(); room.act('vote', { id, round: view.round }); }}><${Face} who=${room.who(id)} size="72" />${room.who(id).name}</button>`)}</div></section>
    <div class="verdict" aria-live="polite"><h2>${view.mine && !isHost ? 'Your secret is safe.' : `${many(view.done.length, 'vote')} so far`}</h2>${!isHost && html`<p>Nobody sees who voted for whom.</p>`}</div>
    ${isHost && html`<div class="row middle"><${Button} kind="big" busy=${!view.done.length} onClick=${() => room.act('reveal', { round: view.round })}>And it is…<//></div>
      <${StartOver} sure=${view.done.length > 0 && 'Delete all votes, and choose another question?'} onClick=${() => room.act('new')} />`}`;
}
