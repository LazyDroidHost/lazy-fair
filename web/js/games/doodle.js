import { html, useState, useDo, useClock, ranked, sound, many, shake, confetti, Pic, Face, Button, StartOver, Countdown, Playing, Podium, Scores, Waiting } from '../lib.js';
import { Blanks, Guess, Paper } from '../paper.js';

export function Doodle({ room }) {
  const { view, me, isHost } = room;
  const [time, setTime] = useState(view.seconds);
  const plays = view.pool.includes(me), drawing = view.artist === me, who = room.who(view.artist), show = view.phase === 'show';
  const found = view.found?.[me], ended = useClock(view.phase === 'draw' ? view.endsAt : 0) >= (view.endsAt || 0);
  useDo(found ? view.round : 0, () => { if (found) confetti(['i/crayon', 'i/star', 'i/artist-palette']); });
  useDo(view.done.length, () => { if (view.done.length && !found) sound.hop(); });
  useDo(view.phase + view.round, () => {
    if (view.phase === 'choose' && drawing) { sound.go(); shake([60, 60, 60]); }
    if (view.phase === 'draw') sound.go();
    if (show && !found) sound.win();
    if (view.phase === 'over') confetti(['i/trophy', 'i/star', 'i/framed-picture']);
  });
  const next = () => { if (room.act('next', { seconds: Number(time), round: view.round })) scrollTo(0, 0); };
  const scored = Object.keys(view.scores).length > 0;
  const over = (children) => html`<${StartOver} sure=${scored && 'Delete all points?'} onClick=${() => room.act('new')}>${children}<//>`;

  if (view.phase === 'over') return html`<${Podium} room=${room} people=${ranked(room)} /><${Scores} room=${room} scores=${view.scores} />
    ${isHost && over(html`<${Button} kind="small plain" onClick=${() => { sound.pop(); room.act('resume'); }}>Keep playing<//>`)}`;
  if (view.phase === 'setup') {
    const few = view.pool.length < 2;
    return isHost ? html`<section class="panel center"><${Pic} of="i/artist-palette" size="130" class="bob" /><h2>Who can draw a hedgehog?</h2><p>One player draws a word, and the others type what they see. Everybody gets a turn.</p>
      <label class="inline seconds">Seconds to draw<input type="number" inputmode="numeric" min="20" max="300" step="1" value=${time} onInput=${(e) => setTime(e.target.value)} /></label>
      <${Button} kind="big" busy=${few} onClick=${next}>Choose the first artist<//>${few && html`<p>This needs at least two players.</p>`}<${Playing} room=${room} /></section>
      <${Scores} room=${room} scores=${view.scores} />${scored && over()}` : html`<${Waiting} of="i/artist-palette" title="Sharpen your pencil">${room.host.name} is about to choose the first artist.<//>`;
  }
  if (view.phase === 'choose') return html`${drawing ? html`<section class="panel center"><${Pic} of="i/crayon" size="96" class="bob" /><h2>You draw! Choose a word</h2>
      <div class="words">${view.words.map((word, i) => html`<${Button} key=${word} kind="big" onClick=${() => room.act('choose', { n: i, round: view.round })}>${word}<//>`)}</div><p class="small">No letters, please. The others have ${many(view.seconds, 'second')}.</p></section>`
      : html`<div class="speaker"><${Face} who=${who} size="130" class="bob" data-hop=${view.artist} /><h2 aria-live="polite">${who.name} is choosing a word…</h2></div>`}
    ${isHost && html`<div class="row middle"><${Button} kind="small plain" onClick=${next}>Somebody else, please<//></div>${over()}`}`;

  return html`<div class="doodle"><div class="canvasside">
      <p class="progress">${drawing ? 'You draw' : `${who.name} draws`}</p>
      <h2 class="wordline" aria-live="polite">${view.word || html`<${Blanks} letters=${view.letters} />`}</h2>
      ${!show && html`<${Countdown} view=${view} key=${view.round} />`}
      <${Paper} room=${room} game="doodle" drawing=${drawing && !show && !ended} key=${view.round} /></div>
    <div class="guesses">
      ${!show && !drawing && plays && (found ? html`<p class="lead center plop">You've got it! +${found}</p>` : html`<${Guess} room=${room} />`)}
      ${view.done.length > 0 && html`<ul class="scores finders">${view.done.map((id) => html`<li key=${id} class=${id === me ? 'me' : ''}><${Face} who=${room.who(id)} size="36" />${room.who(id).name}<b>+${view.found[id]}</b></li>`)}</ul>`}
      ${show && !view.done.length && html`<p class="lead center">Nobody got it. Modern art is hard!</p>`}
      ${view.tries.length > 0 && html`<ol class="bubbles" aria-live="polite">${view.tries.slice(-8).reverse().map((t, i) => html`<li key=${view.tries.length - i}><${Face} who=${room.who(t.id)} size="40" title=${room.who(t.id).name} /><span><small>${room.who(t.id).name}</small>${t.text}</span></li>`)}</ol>`}
    </div></div>
    ${isHost && html`<div class="row middle">${show ? html`<${Button} kind="big" onClick=${next}>Next artist<//>` : html`<${Button} kind="small plain" onClick=${() => room.act('reveal', { round: view.round })}>Show the word now<//>`}</div>`}
    ${show && html`<${Scores} room=${room} scores=${view.scores} />`}
    ${isHost && over(show && scored && html`<${Button} kind="small" onClick=${() => room.act('finish')}>Finish<//>`)}`;
}
