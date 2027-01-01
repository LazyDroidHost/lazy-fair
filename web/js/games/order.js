import { html, useEffect, useShow, useDo, sound, nth, many, confetti, Pic, Face, Button, StartOver, Waiting } from '../lib.js';

export function Order({ room }) {
  const { view, me, isHost } = room;
  const ids = view.ids || [];
  const mine = ids.indexOf(me);
  const gap = Math.min(350, 5000 / Math.max(ids.length, 1)); // One after the other, but never longer than five seconds.
  const walking = useShow(view.round, ids.length * gap + 300);
  useEffect(() => {
    if (!walking) return;
    const steps = ids.map((_, i) => setTimeout(sound.hop, i * gap));
    return () => steps.forEach(clearTimeout);
  }, [walking]);
  useDo(walking ? 0 : view.round, () => { if (!walking && ids.length) { if (mine === 0 || isHost) confetti(['i/duck', 'i/goat', 'i/star']); } });
  return html`
    ${isHost && html`<section class="panel center"><p>${view.pool.length < 2 ? 'A line needs at least two people.' : `${many(view.pool.length, 'person', 'people')} will line up.`}</p>
      <${Button} kind="big" busy=${view.pool.length < 2 || walking} onClick=${() => { sound.go(); room.act('shuffle', { round: view.round }); }}>${ids.length ? 'Shuffle again' : 'Line up!'}<//>
      <p class="small">Tap people on the hill to leave them out, or yourself to join in.</p></section>`}
    ${!isHost && !ids.length && html`<${Waiting} of="i/duck" title="Get your ducks in a row">${room.host.name} is about to shuffle everybody into a line.<//>`}
    ${ids.length > 0 && html`<p class="lead center" aria-live="polite">${walking ? 'Here they come…' : mine === 0 ? "You go first!" : mine > 0 ? html`You're <b>${nth(mine + 1)}</b>, right after ${room.who(ids[mine - 1]).name}.` : isHost ? html`<b>${room.who(ids[0]).name}</b> goes first!` : "You're not in the line this time."}</p>`}
    <ol class="queue" key=${view.round}>${ids.map((id, i) => html`<li key=${id} class=${(walking ? 'walking' : '') + (id === me ? ' me' : '') + (i === 0 ? ' first' : '')} style=${{ animationDelay: i * gap + 'ms' }}>
      <b class="flag">${i + 1}</b><${Face} who=${room.who(id)} size=${i === 0 ? 84 : 60} /><span>${room.who(id).name}</span></li>`)}</ol>
    ${isHost && ids.length > 0 && !walking && html`<${StartOver} onClick=${() => room.act('clear')} />`}`;
}
