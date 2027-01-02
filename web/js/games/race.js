import { html, useState, useDo, useClock, sound, many, shake, confetti, Pic, Face, Button, Countdown, Playing, Waiting } from '../lib.js';
import { Blanks, Guess, Paper } from '../paper.js';
import { Ending, GameScores, Ready, TeamPic, TeamScores, TeamWin, cheer, mine, wake, wonWith } from '../teams.js';

const Tries = ({ room, tries, most }) => tries.length > 0 && html`<ol class="bubbles" aria-live="polite">${tries.slice(-most).reverse().map((t, i) => html`<li key=${tries.length - i}><${Face} who=${room.who(t.id)} size="40" title=${room.who(t.id).name} /><span><small>${room.who(t.id).name}</small>${t.text}</span></li>`)}</ol>`;

export function Race({ room }) {
  const { view, me, isHost } = room;
  const { phase, round, team } = view, show = phase === 'show', artist = phase === 'draw' && view.artists[team] === me;
  const [time, setTime] = useState(view.seconds);
  const now = useClock(phase === 'draw' ? view.endsAt : 0), count = phase === 'draw' ? Math.max(0, Math.ceil((view.openAt - now) / 1000)) : 0, open = phase === 'draw' && !count;
  useDo(count, () => { if (count && count < 4) sound.knock(); else if (open) { sound.go(); if (team) shake([40, 40, 40]); } });
  useDo(phase + round, () => {
    if (phase === 'draw' && artist) wake();
    if (show) { if (view.winner && mine(room, view.winner)) confetti(['i/pencil', 'i/star', 't/' + room.team(view.winner).picture]); else if (view.winner && isHost) sound.win(); else sound.sad(); }
    if (phase === 'over') cheer(room, view.won);
  });
  const next = () => { if (room.act('next', { seconds: Number(time), round })) scrollTo(0, 0); };
  if (phase === 'setup') return isHost ? html`<section class="panel center"><${Pic} of="i/paintbrush" size="120" class="bob" /><h2>Who draws the fastest hedgehog?</h2>
      <p>One player of each team draws, and all of them draw the same word. The first team that types it gets the point. So whisper, or the others hear it!</p>
      <label class="inline seconds">Seconds to draw<input type="number" inputmode="numeric" min="20" max="300" step="1" value=${time} onInput=${(e) => setTime(e.target.value)} /></label>
      <${Ready} room=${room} onClick=${next}>Start the race<//><${Playing} room=${room} /></section>`
    : html`<${Waiting} of="i/paintbrush" title="Sharpen your pencil">${room.host.name} is about to start the race.<//>`;
  const sure = 'Delete the points of this game?';
  if (phase === 'over') return html`<${TeamWin} room=${room} won=${view.won}>${many(wonWith(view), 'point')} with ${many(view.words, 'word')}. <//><${GameScores} room=${room} title="This race" /><${TeamScores} room=${room} /><${Ending} room=${room} sure=${sure} resume />`;

  const racing = view.teams.filter((name) => view.artists[name]);
  if (show) return html`<section class="panel center" aria-live="polite"><p class="small">The word was</p><p class="huge word plop">${view.word}</p>
      <h2>${view.winner ? `${room.who(view.finder).name} found it for the ${view.winner}!` : 'Nobody got it. Modern art is hard!'}</h2></section>
    ${isHost && html`<div class="row middle"><${Button} kind="big" onClick=${next}>Next word<//></div>`}
    <div class="gallery">${view.shown.map((name) => html`<section key=${name} class=${name === view.winner ? 'best' : ''}><h2><${TeamPic} room=${room} name=${name} />${name}</h2><${Paper} room=${room} game="race" of=${name} key=${round + name} />
      <p><${Face} who=${room.who(view.artists[name])} size="36" /><span>by ${room.who(view.artists[name]).name}</span></p><${Tries} room=${room} tries=${view.tries.filter((t) => t.team === name)} most=${4} /></section>`)}</div>
    ${view.shown.length > 0 && racing.length > view.shown.length && html`<p class="small center">${many(racing.length - view.shown.length, 'more drawing')} didn't fit on this page.</p>`}
    <${GameScores} room=${room} title="Points so far" /><${Ending} room=${room} sure=${sure} finish />`;

  const host = isHost && html`<div class="row middle"><${Button} kind="small plain" onClick=${() => room.act('reveal', { round })}>Show the word now<//></div>`;
  const word = html`<h2 class="wordline" aria-live="polite">${view.word || html`<${Blanks} letters=${view.letters} />`}</h2>`;
  if (!team) return html`${open && html`<${Countdown} view=${view} key=${round} />`}<section class="panel center"><h2>${open ? 'They all draw the same word!' : 'Get ready…'}</h2>${open ? word : html`<div class="three" key=${count}>${count}</div>`}
      <ul class="racers">${racing.map((name) => html`<li key=${name}><${Face} who=${room.who(view.artists[name])} size="84" class="bob" data-hop=${view.artists[name]} /><span>${room.who(view.artists[name]).name}</span><small>${name}</small></li>`)}</ul>
      <p>${isHost ? 'You see all drawings when the race is over.' : 'You can play with the next word.'}</p></section>${host}`;
  return html`<div class="doodle"><div class="canvasside">
      <p class="progress">${artist ? 'You draw' : `${room.who(view.artists[team]).name} draws`} for the ${team}</p>${(open || artist) && word}
      ${open ? html`<${Countdown} view=${view} key=${round} />` : html`<div class="three" key=${count}>${count}</div>`}
      ${(open || artist) && html`<${Paper} room=${room} game="race" of=${team} drawing=${artist && open && now < view.endsAt} key=${round} />`}</div>
    <div class="guesses">${!artist && open && html`<${Guess} room=${room} />`}${artist && html`<p class="lead center">${open ? 'No letters, please!' : 'You start in a moment. Think!'}</p>`}<${Tries} room=${room} tries=${view.tries} most=${8} /></div></div>${host}`;
}
