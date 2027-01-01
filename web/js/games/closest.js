import { html, useState, useDo, sound, many, seconds, confetti, Pic, Face, Button, Stepper, StartOver, Waiting, medal } from '../lib.js';

function Setup({ room }) {
  const [question, setQuestion] = useState('');
  const [value, setValue] = useState('');
  const [decimals, setDecimals] = useState(room.view.decimals);
  const [hidden, hide] = useState(true);
  return html`<form class="panel" onSubmit=${(e) => { e.preventDefault(); if (room.act('start', { text: question, value, n: decimals, round: room.view.round })) sound.go(); }}>
    <label>The question, if you want one<input value=${question} maxlength="200" placeholder="How many candies are in the jar?" onInput=${(e) => setQuestion(e.target.value)} autocomplete="off" /></label>
    <label for="secret">Your secret number</label>
    <div class="secret"><input id="secret" class=${hidden ? 'masked' : ''} value=${value} required inputmode="decimal" autocomplete="off" maxlength="30" onInput=${(e) => setValue(e.target.value)} />
      <button type="button" class="chip" aria-pressed=${!hidden} aria-label=${hidden ? 'Show the number' : 'Hide the number'} onClick=${() => hide(!hidden)}><${Pic} of=${hidden ? 'i/eyes' : 'i/shushing-face'} size="30" /></button></div>
    <p class="small">It's hidden while you type, in case everybody can see your screen.</p>
    <div class="row"><span>Digits after the point</span><${Stepper} label="Digits after the point" least=${0} most=${6} value=${decimals} onChange=${setDecimals} /></div>
    <button class="btn big">Start guessing</button>
  </form>`;
}

function Guessing({ room }) {
  const { view } = room;
  const [value, setValue] = useState('');
  const [editing, edit] = useState(false);
  useDo(view.round + ' ' + view.mine, () => { edit(false); setValue(''); });
  const keys = view.decimals ? 'decimal' : 'numeric';
  if (view.mine !== undefined && !editing) return html`<div class="panel center"><p>Your guess</p><p class="huge plop" key=${view.mine}>${view.mine}</p>
    <${Button} kind="small plain" onClick=${() => edit(true)}>Change it<//><p class="small">A new guess also gets a new time. If two are equally close, the faster one wins.</p></div>`;
  return html`<form class="panel center" onSubmit=${(e) => { e.preventDefault(); if (room.act('guess', { value, round: view.round })) { sound.pop(); edit(false); } }}>
    <label>Your guess<input class="huge" value=${value} required inputmode=${keys} autocomplete="off" maxlength="30" autofocus onInput=${(e) => setValue(e.target.value)} /></label>
    <p class="small">${view.decimals ? `Up to ${many(view.decimals, 'digit')} after the point.` : 'Whole numbers only.'}</p>
    <button class="btn big">That's my guess</button></form>`;
}

export function Closest({ room }) {
  const { view, me, isHost } = room;
  const guests = room.people.filter((p) => !p.host).length;
  const ranking = view.ranking || [];
  useDo(view.phase, () => {
    if (view.phase === 'done') { if (isHost || ranking[0].id === me) confetti(['i/bullseye', 'i/star']); else sound.win(); }
  });
  useDo(view.guessed.length, () => { if (isHost && view.phase === 'open') sound.pop(); });
  if (view.phase === 'setup') return isHost ? html`<${Setup} room=${room} key=${view.round} />` : html`<${Waiting} of="i/shushing-face" title="A secret number is coming">${room.host.name} is thinking of one right now.<//>`;
  const title = view.question && html`<h2 class="question">${view.question}</h2>`;
  if (view.phase === 'open') return html`${title}${isHost ? html`<section class="panel center"><${Pic} of="i/jar" size="140" class="bob" />
      <h2 aria-live="polite">${view.guessed.length} of ${many(guests, 'guest')} ${view.guessed.length === 1 ? 'has' : 'have'} guessed</h2>
      <${Button} kind="big" busy=${!view.guessed.length} onClick=${() => room.act('reveal', { round: view.round })}>Show the number<//></section>
      <${StartOver} sure=${view.guessed.length > 0 && 'Delete all guesses, and choose another number?'} onClick=${() => room.act('new')} />` : html`<${Guessing} room=${room} />`}`;
  const mine = ranking.findIndex((g) => g.id === me);
  return html`${title}<section class="panel center target"><p>The secret number was</p><p class="huge plop">${view.target}</p>
      ${ranking[0] && html`<h2 aria-live="polite">${ranking[0].id === me ? 'You were closest!' : `${room.who(ranking[0].id).name} ${ranking[0].off === '0' ? 'got it exactly!' : 'was closest!'}`}</h2>`}</section>
    <section class="panel"><ol class="ranking">${ranking.map((g, i) => html`<li key=${g.id} class=${(i === 0 ? 'right' : '') + (i === mine ? ' me' : '')}>${medal(i)}<${Face} who=${room.who(g.id)} size="48" /><b class="name">${room.who(g.id).name}</b>
      <span class="time"><b class="value">${g.value}</b><small>${g.off === '0' ? 'exactly right' : 'off by ' + g.off}</small><small>${ranking.some((o, j) => j !== i && o.off === g.off) ? 'after ' + seconds(g.ms) : ''}</small></span></li>`)}</ol></section>
    ${isHost && html`<${StartOver} kind="big" onClick=${() => room.act('new')} />`}`;
}
