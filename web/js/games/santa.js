import { html, useState, useMemo, useDo, sound, many, confetti, calm, Pic, Face, Button, StartOver, Dialog, Waiting } from '../lib.js';

// LinkCheck shows where a link goes before anybody goes there.
function LinkCheck({ link, from, onClose, say }) {
  const url = new URL(link);
  const at = link.indexOf(url.host);
  return html`<${Dialog} title="This link leaves LazyFair" onClose=${onClose}>
    <div class="leaving"><${Pic} of="i/warning" size="64" /><p><b>${from}</b> added this link, and nobody has checked it. Read the address, and only open it if you trust it.</p></div>
    <p class="address">${at < 0 ? link : html`${link.slice(0, at)}<b>${url.host}</b>${link.slice(at + url.host.length)}`}</p>
    ${url.protocol === 'http:' && html`<p class="wrong">This website isn't encrypted. Don't type a password or a card number there.</p>`}
    ${/(^|\.)xn--/.test(url.hostname) && html`<p class="wrong">This name has special letters in it. Some websites use them to look like another one.</p>`}
    <p class="small">Never log in or pay just because a link says so.</p>
    <div class="row"><${Button} onClick=${onClose} autofocus>Stay here<//>
      <a class="btn plain" href=${link} target="_blank" rel="noopener noreferrer nofollow" onClick=${onClose}>Open the link</a></div>
  <//>`;
}

function WishList({ room }) {
  const { view } = room;
  const saved = (view.wishes || []).map((w) => ({ ...w }));
  const key = JSON.stringify(saved);
  const [rows, setRows] = useState(saved.length ? saved : [{ text: '', link: '' }]);
  const [changed, setChanged] = useState(false);
  // What another page of mine has saved also shows here, unless I'm typing.
  useDo(key, () => { if (!changed) setRows(saved.length ? saved : [{ text: '', link: '' }]); });
  const edit = (i, more) => { setChanged(true); setRows(rows.map((r, j) => j === i ? { ...r, ...more } : r)); };
  return html`<form class="panel wishes" onSubmit=${(e) => { e.preventDefault(); if (room.act('wishes', { wishes: rows })) { setChanged(false); sound.go(); } }}>
    <h2><${Pic} of="i/scroll" size="44" />Your wishes</h2>
    <p>Only your Santa gets to see them. You can change them any time.</p>
    <ol>${rows.map((row, i) => html`<li key=${i}><input value=${row.text} maxlength="200" aria-label=${`Wish ${i + 1}`} placeholder=${['Socks with tacos on them', 'A tiny cactus', 'Something that makes me laugh'][i % 3]} onInput=${(e) => edit(i, { text: e.target.value })} />
      <input value=${row.link} maxlength="2000" type="text" inputmode="url" autocapitalize="none" spellcheck=${false} aria-label=${`Link for wish ${i + 1}`} placeholder="Link, if you have one" onInput=${(e) => edit(i, { link: e.target.value })} />
      <button type="button" class="close" aria-label=${`Delete wish ${i + 1}`} onClick=${() => { setChanged(true); setRows(rows.length > 1 ? rows.filter((_, j) => j !== i) : [{ text: '', link: '' }]); }}>×</button></li>`)}</ol>
    <div class="row">${rows.length < 10 ? html`<${Button} kind="small plain" onClick=${() => { sound.pop(); setRows([...rows, { text: '', link: '' }]); }}>+ Another wish<//>` : html`<span class="small">That's all ten.</span>`}
      <span class="gap"></span><button class="btn" disabled=${!changed}>${changed || !saved.length ? 'Save my wishes' : 'Saved'}</button></div>
  </form>`;
}

function MyPerson({ room }) {
  const { mine } = room.view;
  const [open, setOpen] = useState(false);
  const [link, setLink] = useState('');
  const who = room.who(mine.id);
  const wishes = mine.wishes || [];
  if (!open) return html`<section class="panel center giftbox"><button type="button" class="gift" onClick=${() => { setOpen(true); confetti(['i/candy', 'i/ribbon', 'i/snowflake']); }}><${Pic} of="i/wrapped-gift" size="170" class="bob" /><span class="btn big">See who you got</span></button>
    ${mine.new && html`<p><b>You have somebody else now.</b> The person from before has left the room.</p>`}<p class="small">Is anybody looking over your shoulder?</p></section>`;
  return html`<section class="panel center"><p>You are the secret Santa of</p><${Face} who=${who} size="140" class="plop" /><h2 class="big">${who.name}</h2>
    ${wishes.length ? html`<ul class="theirs">${wishes.map((w, i) => html`<li key=${i}><${Pic} of=${['i/teddy-bear', 'i/socks', 'i/candy', 'i/kite', 'i/ribbon'][i % 5]} size="36" /><span>${w.text || 'This one:'}</span>
      ${w.link && html`<button type="button" class="chip" onClick=${() => setLink(w.link)}><${Pic} of="i/link" size="22" />Link</button>`}</li>`)}</ul>` : html`<p>${who.name} hasn't wished for anything yet. Look here again later, or surprise them!</p>`}
    <${Button} kind="small plain" onClick=${() => setOpen(false)}>Wrap it up again<//>
    ${link && html`<${LinkCheck} link=${link} from=${who.name} onClose=${() => setLink('')} />`}</section>`;
}

export function Santa({ room }) {
  const { view, me, isHost } = room;
  const [note, setNote] = useState(view.note);
  useDo(view.note, () => setNote(view.note));
  const flakes = useMemo(() => calm() ? [] : [...Array(14).keys()].map(() => ({ left: Math.random() * 100 + 'vw', animationDuration: 9 + Math.random() * 10 + 's', animationDelay: -Math.random() * 19 + 's', width: 14 + Math.random() * 22 + 'px' })), []);
  const list = view.people.filter((p) => p.in);
  const ready = list.filter((p) => p.wishes > 0).length;
  const inIt = view.people.some((p) => p.id === me && p.in);
  useDo(view.draw, () => { if (view.drawn) sound.win(); });
  return html`<div class="snow" aria-hidden="true">${flakes.map((style) => html`<img src="/img/i/snowflake.webp" alt="" style=${style} />`)}</div>
    ${view.note && !isHost && html`<p class="panel note"><${Pic} of="i/megaphone" size="44" /><span>${view.note}</span></p>`}
    ${isHost && html`<section class="panel center">
      <form class="noteform" onSubmit=${(e) => { e.preventDefault(); room.act('note', { text: note }); sound.pop(); }}><label>A note for everybody, such as the budget and the date
        <input value=${note} maxlength="300" placeholder="Up to 20 euros. We meet on December 20th!" onInput=${(e) => setNote(e.target.value)} /></label><button class="btn small" disabled=${note === view.note}>${note === view.note && note ? 'Saved' : 'Save'}</button></form>
      <h2 aria-live="polite">${view.drawn ? 'The names are drawn!' : `${many(list.length, 'person', 'people')}, ${many(ready, 'wish list')}`}</h2>
      ${view.drawn ? html`<p>Everybody can now see who they got. Not even you know who got whom.</p>
        ${view.people.some((p) => !p.in) && html`<p><b>${view.people.filter((p) => !p.in).map((p) => room.who(p.id).name).join(', ')}</b> came too late. To let them in, you have to draw again.</p>`}
        <${Button} kind="small plain" onClick=${() => { if (confirm('Draw again? Everybody gets a new person, and may have bought something already.')) room.act('draw', { round: view.draw }); }}>Draw again<//>`
        : html`<${Button} kind="big" busy=${list.length < 3} onClick=${() => { if (ready === list.length || confirm(`${many(list.length - ready, 'person has', 'people have')} no wishes yet. Draw anyway? They can still add some later.`)) { sound.go(); room.act('draw', { round: view.draw }); } }}><${Pic} of="i/santa-claus" size="44" />Draw the names<//>
        <p class="small">${list.length < 3 ? 'You need at least three people. ' : ''}${room.hostPlays ? '' : 'Want to take part yourself? '}</p>
        ${!room.hostPlays && html`<${Button} kind="small plain" onClick=${() => room.act('hostPlays', { on: true })}>Count me in<//>`}`}
    </section>`}
    ${view.mine && html`<${MyPerson} room=${room} key=${view.draw + view.mine.id} />`}
    ${!isHost && view.drawn && !view.mine && html`<${Waiting} of="i/sleeping-face" title="You slept through the draw">Ask ${room.host.name} to draw again if you want to take part.<//>`}
    ${(inIt || view.mine) && html`<${WishList} room=${room} />`}
    ${(inIt || view.mine) && html`<p class="small center onhill">Coming back in a few days? This browser remembers you. For another one, copy your private link from the ••• menu.</p>`}
    ${isHost && view.drawn && html`<${StartOver} sure="Take the draw back? Nobody has a person anymore, and some may have bought something already. Wishes and the note stay." onClick=${() => room.act('undo')} />`}`;
}
