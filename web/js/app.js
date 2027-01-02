import { html, render, useState, useEffect, useLayoutEffect, useRef, useMemo, AVATARS, pick, calm, many, store, api, sound, Pic, Face, Button, Dialog, Switch, copy, quick, FerrisWheel } from './lib.js';
import { Line } from './net.js';
import { TeamScores } from './teams.js';
import { Guide } from './guides.js';
import { Rps } from './games/rps.js';
import { Buzzer } from './games/buzzer.js';
import { Wheel } from './games/wheel.js';
import { Groups } from './games/groups.js';
import { Order } from './games/order.js';
import { Closest } from './games/closest.js';
import { Quiz } from './games/quiz.js';
import { Santa } from './games/santa.js';
import { Doodle } from './games/doodle.js';
import { Lies } from './games/lies.js';
import { Odd } from './games/odd.js';
import { Likely } from './games/likely.js';
import { Sides } from './games/sides.js';
import { Poll } from './games/poll.js';
import { Bingo } from './games/bingo.js';
import { Tug } from './games/tug.js';
import { Hints } from './games/hints.js';
import { Coin } from './games/coin.js';
import { Three } from './games/three.js';
import { Top } from './games/top.js';
import { Dontsay } from './games/dontsay.js';
import { Spies } from './games/spies.js';
import { Race } from './games/race.js';

// In those with "draws", only who takes part is in the game. The others are for everybody.
const GAMES = {
  buzzer: { kind: 'solo', name: 'First to Buzz', about: 'Who was fastest? Down to the millisecond.', pics: ['i/police-car-light', 'i/bell', 'i/stopwatch'], play: Buzzer },
  quiz: { kind: 'solo', name: 'Quiz Show', about: 'Your questions. Fast right answers score more.', tag: 'Also for teams', pics: ['i/brain', 'i/red-question-mark', 'i/trophy'], play: Quiz },
  doodle: { kind: 'solo', name: 'Doodle Guess', about: 'One draws, everybody else guesses.', pics: ['i/crayon', 'i/artist-palette', 'i/framed-picture'], play: Doodle, draws: true },
  lies: { kind: 'solo', name: 'Two Truths and a Lie', about: 'How well do you know each other?', pics: ['i/smiling-face-with-halo', 'i/lying-face', 'i/face-with-monocle'], play: Lies, draws: true },
  odd: { kind: 'solo', name: 'Odd One Out', about: 'All know the secret word. Except one.', pics: ['i/magnifying-glass-tilted-left', 'i/ewe', 'i/disguised-face'], play: Odd, draws: true },
  hints: { kind: 'together', name: 'One Hint Each', about: 'One secret word. Everybody wins together.', pics: ['i/speech-balloon', 'i/light-bulb', 'i/handshake'], play: Hints, draws: true },
  three: { kind: 'teams', name: 'Three Rounds', about: 'Explain it, say one word, act it out.', pics: ['i/speech-balloon', 'i/megaphone', 'i/zany-face'], play: Three, draws: true },
  top: { kind: 'teams', name: 'Top Answers', about: 'Six hidden answers. Who finds the best?', pics: ['i/1st-place-medal', 'i/clipboard', 'i/thinking-face'], play: Top, draws: true },
  dontsay: { kind: 'teams', name: "Don't Say It", about: 'Explain it without the five forbidden words.', pics: ['i/speech-balloon', 'i/shushing-face', 'i/bellhop-bell'], play: Dontsay, draws: true },
  spies: { kind: 'teams', name: 'Word Spies', about: 'Two teams, 24 words, and clues from your chief.', pics: ['i/eyes', 'i/ninja', 'i/collision'], play: Spies, draws: true },
  race: { kind: 'teams', name: 'Doodle Race', about: 'All teams draw the same word. Who finds it first?', pics: ['i/pencil', 'i/rocket', 'i/paintbrush'], play: Race, draws: true },
  likely: { kind: 'together', name: "Who's Most Likely To…?", about: 'One question, and everybody votes for somebody.', pics: ['i/eyes', 'i/zany-face', 'i/speech-balloon'], play: Likely, draws: true },
  sides: { kind: 'together', name: 'This or That', about: 'Pizza or tacos? Run to your side!', pics: ['t/pizza', 'i/balance-scale', 't/taco'], play: Sides },
  poll: { kind: 'together', name: 'Quick Poll', about: 'Ask the room. Two choices or twenty.', pics: ['i/raising-hands', 'i/bar-chart', 'i/ballot-box-with-ballot'], play: Poll },
  bingo: { kind: 'solo', name: 'Bingo', about: 'A card for everybody, and 75 numbers.', pics: ['i/input-numbers', 'i/pool-8-ball', 'i/confetti-ball'], play: Bingo, draws: true },
  tug: { kind: 'teams', name: 'Tug of War', about: 'Two teams tap as fast as they can.', pics: ['i/flexed-biceps', 'i/knot', 'i/goat'], play: Tug, draws: true },
  closest: { kind: 'solo', name: 'Closest Guess', about: 'One secret number. Who gets nearest?', pics: ['i/jar', 'i/bullseye', 'i/thinking-face'], play: Closest },
  rps: { kind: 'solo', name: 'Rock Paper Scissors', about: 'Two fight. Everybody else cheers.', pics: ['i/rock', 'i/page-facing-up', 'i/scissors'], play: Rps },
  coin: { kind: 'solo', name: 'Heads or Tails', about: 'Wrong side? Out! The last one standing wins.', pics: ['a/lion', 'i/coin', 'a/peacock'], play: Coin, draws: true },
  wheel: { kind: 'chance', name: 'Spin the Wheel', about: 'Somebody has to win. Or to go first.', pics: ['i/slot-machine', 'i/ticket', 'i/crown'], play: Wheel, draws: true },
  groups: { kind: 'chance', name: 'Group Mixer', about: 'Teams for all team games. Silly names included.', pics: ['t/taco', 't/pineapple', 't/doughnut'], play: Groups, draws: true },
  order: { kind: 'chance', name: 'Who Goes When', about: 'Shuffles everybody into a line.', pics: ['i/duck', 'i/shuffle-tracks-button', 'i/goat'], play: Order, draws: true },
  santa: { kind: 'chance', name: 'Instant Santa', about: 'Secret Santa in a minute. Wish lists included.', pics: ['i/santa-claus', 'i/wrapped-gift', 'i/christmas-tree'], play: Santa, draws: true },
};

// The booths stand in these rows. Each has those with its kind, in the order from above.
const ROWS = {
  solo: ['Everybody for themselves', 'May the best one win!'],
  teams: ['Team against team', 'Mix your teams once, and keep the score all evening.'],
  together: ['All together', 'No losers here.'],
  chance: ['Leave it to chance', 'Who goes first, and who does the dishes?'],
};

// The address of a guide has the name of its game: /guide/word-spies.
const slug = (id) => GAMES[id].name.toLowerCase().replace(/['’]/g, '').replace(/[^a-z]+/g, '-').replace(/^-|-$/g, '');

// ---- Who I am in which room.
const rooms = {
  all: () => store.get('rooms', {}),
  token: (code) => rooms.all()[code]?.token,
  keep(code, more) { store.set('rooms', { ...rooms.all(), [code]: { ...rooms.all()[code], at: Date.now(), ...more } }); },
  forget(code) { const all = rooms.all(); delete all[code]; store.set('rooms', all); },
};

// The address is that of a room, and then this is its code. Or it's "guide", "guide/word-spies", or empty.
function useAddress() {
  const read = () => {
    const guide = /^\/(guide(?:\/[a-z-]+)?)\/?$/.exec(location.pathname)?.[1];
    if (guide) return guide;
    const code = /^\/r\/([A-Za-z]{5})\/?$/.exec(location.pathname)?.[1].toUpperCase() || '';
    const token = /^#me=([0-9a-f]{40})$/.exec(location.hash)?.[1];
    if (code && token) { // From a private link. It shouldn't stay in the address, or it gets shared by accident.
      // Somebody could send me their own link, and then my place, such as that of the host, would be gone.
      const mine = rooms.token(code);
      if (!mine || mine === token || confirm('This private link is for another person in this room. If you go on, this browser forgets who you are there. Go on?')) rooms.keep(code, { token });
      history.replaceState(null, '', location.pathname);
    }
    return code;
  };
  const [code, setCode] = useState(read);
  useEffect(() => {
    const changed = () => setCode(read());
    addEventListener('popstate', changed);
    addEventListener('hashchange', changed);
    return () => { removeEventListener('popstate', changed); removeEventListener('hashchange', changed); };
  }, []);
  return [code, (next) => { history.pushState(null, '', !next ? '/' : next.startsWith('guide') ? '/' + next : '/r/' + next); setCode(next); scrollTo(0, 0); }];
}

// ---- Before a room.
// A is a link to another page of ours. It doesn't load everything again.
const A = ({ to, go, children, ...more }) => html`<a href=${'/' + to} onClick=${(e) => { if (e.ctrlKey || e.metaKey || e.shiftKey) return; e.preventDefault(); go(to); }} ...${more}>${children}</a>`;

// Booth opens its game, or without a room, its guide.
function Booth({ id, onOpen, go }) {
  const game = GAMES[id];
  const inside = html`<span class="awning" aria-hidden="true"></span>
    <span class="wares" aria-hidden="true">${game.pics.map((pic) => html`<${Pic} of=${pic} size="76" loading="lazy" />`)}</span>
    <b>${game.name}</b><span class="about">${game.about}</span>${game.tag && html`<span class="tag">${game.tag}</span>`}`;
  return onOpen ? html`<button type="button" class="booth" data-game=${id} onClick=${onOpen}>${inside}</button>` : html`<${A} to=${'guide/' + slug(id)} go=${go} class="booth" data-game=${id}>${inside}<//>`;
}

// Booths are all of them. With a room, its host can open them.
function Booths({ room, go }) {
  const open = room && ((game) => { sound.go(); room.act('goto', { game }); scrollTo(0, 0); });
  return Object.entries(ROWS).map(([kind, [title, line]]) => html`<section key=${kind} class="boothrow" aria-label=${title}><div class="rowsign"><div><h2>${title}</h2><p>${line}</p></div>
      ${open && kind === 'teams' && html`<${Button} kind="small" onClick=${() => open('groups')}>${room.teams.length > 1 ? 'See your teams' : 'Mix the teams'}<//>`}</div>
    <div class="booths">${Object.keys(GAMES).filter((id) => GAMES[id].kind === kind).map((id) => html`<${Booth} key=${id} id=${id} onOpen=${open && (() => open(id))} go=${go} />`)}</div></section>`);
}

// GuideList has the names of all games, for the pages and the window with the guides.
const GuideList = ({ item }) => html`<div class="guidelist">${Object.entries(ROWS).map(([kind, [title]]) => html`<section key=${kind}><h3>${title}</h3>
  <ul>${Object.keys(GAMES).filter((id) => GAMES[id].kind === kind).map((id) => html`<li key=${id}>${item(id, html`<${Pic} of=${GAMES[id].pics[1]} size="36" /><span>${GAMES[id].name}</span>`)}</li>`)}</ul></section>`)}</div>`;

// GuidePage is for before a party, and for sending to friends.
function GuidePage({ of, go }) {
  const id = Object.keys(GAMES).find((one) => of === 'guide/' + slug(one));
  useLayoutEffect(() => {
    document.documentElement.dataset.game = id || '';
    document.title = id ? `How to play ${GAMES[id].name} · LazyFair` : 'How to play · LazyFair';
    return () => { document.documentElement.dataset.game = ''; document.title = 'LazyFair'; };
  }, [id]);
  return html`<header class="bar"><${A} to="" go=${go} class="logo small" aria-label="LazyFair, to the entrance">Lazy<span>Fair</span><//><span class="gap"></span>${id && html`<${A} to="guide" go=${go} class="chip">All guides<//>`}</header>
    <main class="guidepage"><h1 class="sign"><span>${id ? GAMES[id].name : 'How to play'}</span></h1>
      ${id ? html`<section class="panel"><${Guide} id=${id} /></section>` : html`<p class="lead center">Each game in a few words. In a room, you find them behind the question mark, too.</p>
        <section class="panel"><${GuideList} item=${(one, inside) => html`<${A} to=${'guide/' + slug(one)} go=${go} class="guidelink">${inside}<//>`} /></section>`}
      <div class="row middle"><${A} to="" go=${go} class="btn big"><${Pic} of="i/circus-tent" size="36" />To the entrance<//></div></main><${Hill} />`;
}

// Guides is the same as a window in a room, so nobody has to leave the game.
function Guides({ game, onClose }) {
  const [id, show] = useState(game);
  return html`<${Dialog} key=${id} title=${id ? `How to play ${GAMES[id].name}` : 'How to play'} onClose=${onClose}>
    ${id ? html`<${Guide} id=${id} /><${Button} kind="small plain" onClick=${() => { sound.pop(); show(''); }}>All guides<//>`
      : html`<${GuideList} item=${(one, inside) => html`<button type="button" class="guidelink" onClick=${() => { sound.pop(); show(one); }}>${inside}</button>`} />`}<//>`;
}

function Arrival({ title, children, action, needs = {}, taken = [], onGo, onBack }) {
  const free = useMemo(() => { const rest = AVATARS.filter((a) => !taken.includes(a)); return rest.length > 1 ? rest : AVATARS; }, []);
  const before = useMemo(() => store.get('me', {}), []);
  const [name, setName] = useState(before.name || '');
  const [avatar, setAvatar] = useState(free.includes(before.avatar) ? before.avatar : pick(free));
  const [password, setPassword] = useState('');
  const [hostPassword, setHostPassword] = useState('');
  const [choosing, choose] = useState(false);
  const [busy, setBusy] = useState(false);
  const [wrong, setWrong] = useState('');
  const go = async (event) => {
    event.preventDefault();
    setBusy(true);
    setWrong('');
    store.set('me', { name, avatar });
    try { await onGo({ name, avatar, password, hostPassword }); } catch (e) { setWrong(e.message); setBusy(false); }
  };
  return html`<form class="panel arrival" onSubmit=${go}>
    <h1>${title}</h1>${children}
    <div class="mirror">
      <button type="button" class="faceBtn" aria-label="Choose another animal" onClick=${() => choose(!choosing)}><${Pic} of=${'a/' + avatar} size="132" key=${avatar} class="plop" /></button>
      <${Button} kind="small plain" onClick=${() => { sound.hop(); setAvatar(pick(free.filter((a) => a !== avatar))); }}><${Pic} of="i/game-die" size="26" />Surprise me<//>
    </div>
    ${choosing && html`<div class="faces" role="group" aria-label="Animals">${AVATARS.map((a) => html`<button type="button" aria-label=${a.replaceAll('-', ' ')} aria-pressed=${a === avatar}
      onClick=${() => { sound.pop(); setAvatar(a); choose(false); }}><${Pic} of=${'a/' + a} size="52" loading="lazy" /></button>`)}</div>`}
    <label>Your name<input value=${name} onInput=${(e) => setName(e.target.value)} maxlength="20" required autocomplete="nickname" autofocus=${!name} /></label>
    ${needs.password && html`<label>${needs.password}<input type=${needs.newPassword ? 'text' : 'password'} value=${password} onInput=${(e) => setPassword(e.target.value)} required=${!needs.newPassword}
      maxlength="60" autocomplete="off" autocapitalize="none" spellcheck=${false} /></label>`}
    ${needs.hostPassword && html`<label>Password for hosts<input type="password" value=${hostPassword} onInput=${(e) => setHostPassword(e.target.value)} required autocomplete="current-password" /></label>`}
    ${wrong && html`<p class="wrong" role="alert">${wrong}</p>`}
    <div class="row"><button class="btn big" disabled=${busy}>${action}</button>${onBack && html`<${Button} kind="plain" onClick=${onBack}>Back<//>`}</div>
  </form>`;
}

function Home({ go }) {
  const [opening, setOpening] = useState(false);
  const [about, setAbout] = useState({});
  const [code, setCode] = useState('');
  const [, again] = useState(0);
  const riders = useMemo(() => [...AVATARS].sort(() => Math.random() - 0.5).slice(0, 10).map((avatar) => ({ avatar })), []);
  useEffect(() => { api('/api/about').then(setAbout).catch(() => {}); }, []);
  const mine = Object.entries(rooms.all()).sort((a, b) => b[1].at - a[1].at).slice(0, 6);
  if (opening) return html`<main class="narrow"><${Arrival} title="Open a room" action="Open it" needs=${{ password: 'Room password, if you want one', newPassword: true, hostPassword: about.hostPassword }}
    onBack=${() => setOpening(false)} onGo=${async (me) => {
      const { code, token } = await api('/api/rooms', me);
      rooms.keep(code, { token, name: me.name, host: true });
      go(code);
    }} /></main>`;
  return html`<main class="home">
    <section class="hero">
      <div class="welcome">
        <h1 class="logo">Lazy<span>Fair</span></h1>
        <p class="lead">A little funfair for your party, your pub quiz or your next meeting. Open a room, share the code, and let chance do the rest.</p>
        <div class="doors">
          <${Button} kind="big" onClick=${() => { sound.pop(); setOpening(true); }}><${Pic} of="i/circus-tent" size="44" />Open a room<//>
          <form class="code" onSubmit=${(e) => { e.preventDefault(); if (code.length === 5) go(code); }}>
            <label for="code">Got a code?</label>
            <div><input id="code" value=${code} onInput=${(e) => { const next = e.target.value.toUpperCase().replace(/[^A-Z]/g, '').slice(0, 5); setCode(next); e.target.value = next; }}
              placeholder="·····" size="6" autocomplete="off" autocapitalize="characters" spellcheck=${false} />
            <button class="btn" disabled=${code.length !== 5}>Join</button></div>
          </form>
        </div>
      </div>
      <${FerrisWheel} riders=${riders} />
    </section>
    ${mine.length > 0 && html`<section class="panel myrooms"><h2>Your rooms</h2><ul>${mine.map(([c, r]) => html`<li key=${c}>
      <button type="button" class="ticketlet" onClick=${() => go(c)}><b>${c}</b><span>${r.host ? 'You are the host' : 'as ' + (r.name || 'a guest')}</span></button>
      <button type="button" class="close" aria-label=${`Take ${c} off this list`} onClick=${() => { if (confirm(`Take ${c} off this list? Without your private link, you can't get back to your place in it.`)) { rooms.forget(c); again((n) => n + 1); } }}>×</button></li>`)}</ul></section>`}
    <p class="lead center">Tap a booth to see how it's played.</p>
    <${Booths} go=${go} />
    <${Hill}><p class="small">Pictures: <a href="https://github.com/microsoft/fluentui-emoji" rel="noreferrer">Fluent Emoji</a> by Microsoft. <a href="/credits.txt">All credits</a></p><//>
  </main>`;
}

function Join({ code, go, onIn }) {
  const [room, setRoom] = useState(null);
  const [wrong, setWrong] = useState('');
  useEffect(() => { setRoom(null); setWrong(''); api('/api/rooms/' + code).then(setRoom).catch((e) => setWrong(e.message)); }, [code]);
  if (wrong) return html`<${Notice} of="i/loudly-crying-face" title="Nobody here" go=${go}>${wrong}<//>`;
  if (!room) return html`<main class="narrow"></main>`;
  return html`<main class="narrow"><${Arrival} title="Come on in!" action="Let me in" taken=${room.taken} needs=${{ password: room.password && 'Room password' }} onBack=${() => go('')} onGo=${async (me) => {
    const { token } = await api(`/api/rooms/${code}/join`, me);
    rooms.keep(code, { token, name: me.name });
    onIn(token);
  }}><p class="hostline"><${Face} who=${room} size="40" />${room.host}'s room <b class="codelet">${code}</b></p><//></main>`;
}

const Notice = ({ of, title, go, children }) => html`<main class="narrow"><div class="panel notice"><${Pic} of=${of} size="140" class="bob" /><h1>${title}</h1><p>${children}</p>
  <${Button} onClick=${() => go('')}>To the entrance<//></div></main>`;

const Hill = ({ children }) => html`<footer class="hill"><svg viewBox="0 0 1200 120" preserveAspectRatio="none" aria-hidden="true">
  <path class="far" d="M0 70Q200 0 480 60T1200 30V120H0z" /><path class="near" d="M0 100Q300 20 640 80T1200 70V121H0z" /></svg><div class="grass">${children}</div></footer>`;

// ---- In a room.
const Link = ({ code }) => `${location.host}/r/${code}`.split(/(?=\/r\/)/).map((part) => html`<wbr />${part}`);

// Code is the room code, always in one line: --em is how wide its letters are, so that the font can be as big as its place allows.
const Code = ({ code }) => html`<b class="code" style=${{ '--em': [...code].reduce((em, l) => em + (l === 'W' ? 1.02 : l === 'M' ? 0.88 : 0.75), 0.4).toFixed(2) }}>${code}</b>`;

// Poster is the invitation for a big screen: the QR code is as big as the page allows.
function Poster({ room, onClose }) {
  const ref = useRef();
  const guests = room.people.filter((p) => !p.host).length;
  useEffect(() => { const box = ref.current; box.showModal(); return () => box.close(); }, []);
  return html`<dialog ref=${ref} class="poster" aria-label="Invitation for a big screen" onCancel=${(e) => { e.preventDefault(); onClose(); }}><div class="sheet">
    <button type="button" class="close" aria-label="Close" onClick=${onClose}>×</button>
    <img class="qr" src=${`/api/rooms/${room.code}/qr.svg`} alt=${`QR code of ${location.origin}/r/${room.code}`} />
    <div class="words-big"><h2>Scan me and play!</h2><p>Or open <b class="link"><${Link} code=${room.code} /></b></p><${Code} code=${room.code} />
      ${room.password && html`<p class="lock"><${Pic} of="i/locked" size="40" />Ask the host for the password</p>`}
      <p class="here" aria-live="polite">${guests ? `${many(guests, 'guest')} ${guests === 1 ? 'is' : 'are'} here` : 'Who comes first?'}</p></div>
  </div></dialog>`;
}

function Invite({ code, password, say, onBig }) {
  const link = `${location.origin}/r/${code}`;
  return html`<div class="ticket">
    <img class="qr" src=${`/api/rooms/${code}/qr.svg`} alt=${`QR code of ${link}`} width="220" height="220" />
    <div class="stub"><span class="stubtop">Room code${onBig && html`<button type="button" class="chip" aria-label="Maximize for a big screen" title="Maximize for a big screen" onClick=${() => { sound.pop(); onBig(); }}><svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true"><path d="M14 3h7v7M21 3l-8 8M10 21H3v-7M3 21l8-8" /></svg></button>`}</span><${Code} code=${code} /><span class="link"><${Link} code=${code} /></span>
      ${password && html`<span class="lock"><${Pic} of="i/locked" size="22" />Guests need the password</span>`}
      <div class="row"><${Button} kind="small" onClick=${() => copy(link, say)}>Copy link<//>
      ${navigator.share && html`<${Button} kind="small plain" onClick=${() => navigator.share({ title: 'LazyFair', text: `Come and play! Room ${code}`, url: link }).catch(() => {})}>Share<//>`}</div></div>
  </div>`;
}

function Person({ room, who, onClose }) {
  const self = who.id === room.me;
  const [sure, setSure] = useState(false);
  return html`<${Dialog} title=${who.name} onClose=${onClose}>
    <${Face} who=${who} size="120" class="bob center" />
    ${self ? html`<${Switch} on=${room.hostPlays} onChange=${(on) => room.act('hostPlays', { on })}>I'm playing too, and I'm in all draws<//>`
      : html`<${Switch} on=${!who.out} onChange=${(on) => room.act('out', { id: who.id, on: !on })}>Takes part in games and draws<//>
      ${sure ? html`<p>${who.name} loses their place, points and wishes.</p><div class="row"><${Button} kind="danger" onClick=${() => { room.act('kick', { id: who.id }); onClose(); }}>Yes, remove ${who.name}<//><${Button} kind="plain" onClick=${() => setSure(false)}>No<//></div>`
        : html`<${Button} kind="small plain" onClick=${() => setSure(true)}>Remove from the room<//>`}`}
  <//>`;
}

function Crowd({ room, onPerson }) {
  const marks = new Set(room.game === 'closest' && room.view.phase === 'open' ? room.view.guessed : room.game === 'santa' && !room.view.drawn ? room.view.people.filter((p) => p.wishes).map((p) => p.id) : room.view?.done || []);
  const inDraw = GAMES[room.game]?.draws;
  return html`<div class=${'crowd' + (room.people.length > 24 ? ' dense' : '')}>${room.people.map((p) => {
    const out = inDraw && (p.out || p.host && !room.hostPlays);
    const inside = html`<${Face} who=${p} size="64" data-hop=${p.id} /><span>${p.name}</span>
      ${p.host && html`<${Pic} of="i/top-hat" size="30" class="hat" />`}${marks.has(p.id) && html`<${Pic} of="i/check-mark-button" size="24" class="mark" />`}`;
    const kind = `someone${p.on ? '' : ' away'}${out ? ' out' : ''}${p.id === room.me ? ' me' : ''}`;
    const say = `${p.name}${p.host ? ', host' : ''}${p.on ? '' : ', away'}${out ? ', not in the draw' : ''}`;
    if (room.isHost) return html`<button type="button" key=${p.id} class=${kind} aria-label=${say} onClick=${() => onPerson(p.id)}>${inside}</button>`;
    if (p.id === room.me) return html`<button type="button" key=${p.id} class=${kind} aria-label="Hop" onClick=${room.hop}>${inside}</button>`;
    return html`<div key=${p.id} class=${kind} title=${say}>${inside}</div>`;
  })}</div>`;
}

function Lobby({ room, say, onBig, onGuides }) {
  const guests = room.people.filter((p) => !p.host);
  const riders = (guests.length ? guests : room.people).slice(-10);
  const guides = html`<${Button} kind="small plain howbtn" onClick=${onGuides}><${Pic} of="i/red-question-mark" size="26" />How to play the games<//>`;
  if (!room.isHost) return html`<section class="lobby guest"><div class="welcome"><h1>You're in, ${room.who(room.me).name}!</h1>
    <p class="lead">${room.host.name} is about to open a booth. Until then, tap your animal to hop.</p>${guides}</div><${FerrisWheel} riders=${riders} me=${room.me} onHop=${room.hop} /></section><${TeamScores} room=${room} />`;
  return html`<section class="lobby"><div><${Invite} code=${room.code} password=${room.password} say=${say} onBig=${onBig} />
      <p class="lead count" aria-live="polite">${guests.length ? html`<b>${many(guests.length, 'guest')}</b> ${guests.length === 1 ? 'is' : 'are'} here. Choose a booth!` : 'Let your guests scan this. You can open a booth any time.'}</p>${guides}</div>
    <${FerrisWheel} riders=${riders} me=${room.me} onHop=${room.hop} /></section>
    <${TeamScores} room=${room} />
    <${Booths} room=${room} />`;
}

function Room({ code, token, go }) {
  const [state, setState] = useState(null);
  const [bye, setBye] = useState('');
  const [away, setAway] = useState(false);
  const [toast, setToast] = useState(null);
  const [open, setOpen] = useState('');
  const [muted, setMuted] = useState(sound.muted);
  const line = useRef();
  const say = (text) => setToast({ text, at: Date.now() });

  useEffect(() => {
    const names = {};
    line.current = new Line(code, token, (m) => {
      if (m.t === 'state') {
        setAway(false);
        for (const p of m.people) { if (!names[p.id] && Object.keys(names).length) sound.hop(); names[p.id] = p.name; }
        setState(m);
      }
      if (m.t === 'quick') quick.hear(m);
      if (m.t === 'gone') setAway(true);
      if (m.t === 'oops') { sound.sad(); say(m.text); }
      if (m.t === 'bye') { if (m.why === 'busy') say('This place is open on too many pages. Please wait a little.'); else { rooms.forget(code); setBye(m.why); } }
      if (m.t === 'boop') {
        sound.hop();
        if (!calm()) document.querySelectorAll(`[data-hop="${CSS.escape(m.id)}"]`).forEach((face) => face.animate(
          [{ transform: 'none' }, { transform: 'translateY(-34px) rotate(-14deg) scale(1.1, 1.15)' }, { transform: 'translateY(0) scale(1.15, .85)' }, { transform: 'none' }], { duration: 480, easing: 'ease-out' }));
      }
    });
    return () => { line.current.end(); quick.forget(); };
  }, [code, token]);

  useEffect(() => {
    if (!toast) return;
    const timer = setTimeout(() => setToast(null), 4200);
    return () => clearTimeout(timer);
  }, [toast]);

  const game = state?.game || '';
  useLayoutEffect(() => { document.documentElement.dataset.game = game; scrollTo(0, 0); return () => { document.documentElement.dataset.game = ''; }; }, [game]);
  useEffect(() => { // The top bar needs something behind it as soon as the page moves below it.
    const moved = () => document.documentElement.classList.toggle('scrolled', scrollY > 6);
    moved();
    addEventListener('scroll', moved, { passive: true });
    return () => { removeEventListener('scroll', moved); document.documentElement.classList.remove('scrolled'); };
  }, []);

  // The screen stays on while the page is open. Nobody wants to unlock a phone to buzz.
  useEffect(() => {
    let lock;
    const ask = () => { if (document.visibilityState === 'visible') navigator.wakeLock?.request('screen').then((l) => { lock = l; }).catch(() => {}); };
    ask();
    document.addEventListener('visibilitychange', ask);
    return () => { document.removeEventListener('visibilitychange', ask); lock?.release().catch(() => {}); };
  }, []);

  if (bye) {
    const [of, title, text] = {
      closed: ['i/circus-tent', 'The fair has moved on', 'This room is closed. Thank you for playing!'],
      left: ['i/waving-hand', 'Bye bye!', 'You have left the room.'],
      kicked: ['i/flying-saucer', 'Whoosh!', 'The host took you out of the room.'],
    }[bye] || ['a/ghost', 'Nobody knows you here', 'Your place in this room is gone. You can join again with its code.'];
    return html`<${Notice} of=${of} title=${title} go=${go}>${text}<//>`;
  }
  if (!state) return html`<main class="narrow"><div class="waiting"><${Pic} of="i/ferris-wheel" size="150" class="bob" /><h2>${away ? 'Knocking again…' : 'Opening the gate…'}</h2></div></main>`;

  const people = new Map(state.people.map((p) => [p.id, p]));
  const act = (what, more = {}) => {
    const sent = line.current.send({ t: 'act', do: what, game: state.game, ...more });
    if (!sent) say('No connection right now. Please try again in a moment.');
    return sent;
  };
  const room = {
    ...state, act, say, isHost: people.get(state.me).host, host: state.people.find((p) => p.host),
    teams: state.teams || [],
    team: (name) => state.teams?.find((t) => t.name === name) || { name, picture: 'popcorn', ids: [], points: 0 }, // It can be gone, if all of its people are.
    who: (id) => people.get(id) || { id, name: 'Somebody', avatar: 'ghost' },
    hop: () => line.current.send({ t: 'boop' }),
  };
  const Play = GAMES[game]?.play;
  const person = open.startsWith('person:') && people.get(open.slice(7));
  return html`<header class="bar">
      ${room.isHost && game ? html`<button type="button" class="chip" aria-label="All booths" onClick=${() => act('goto', { game: '' })}>‹ <span class="wide">All booths</span><span class="slim">Booths</span></button>` : html`<b class="logo small">Lazy<span>Fair</span></b>`}
      <span class="gap"></span>
      <button type="button" class="chip codechip" aria-label=${`Room ${code}, invite people`} onClick=${() => setOpen('invite')}><${Pic} of="i/ticket" size="26" />${code}</button>
      <button type="button" class="chip" aria-label=${muted ? 'Sound on' : 'Sound off'} onClick=${() => { sound.muted = !muted; setMuted(!muted); sound.pop(); }}><${Pic} of=${muted ? 'i/muted-speaker' : 'i/speaker-high-volume'} size="26" /></button>
      <button type="button" class="chip" aria-label="More" onClick=${() => setOpen('more')}>•••</button>
    </header>
    ${away && html`<p class="away" role="status">Lost the connection. Looking for it…</p>`}
    <main class="room">
      ${game && html`<div class="signpost"><h1 class="sign"><span>${GAMES[game].name}</span></h1><button type="button" class="help" aria-label="How to play" title="How to play" onClick=${() => { sound.pop(); setOpen('guide'); }} /></div>`}
      ${Play ? html`<${Play} room=${room} key=${game} />` : html`<${Lobby} room=${room} say=${say} onBig=${() => setOpen('poster')} onGuides=${() => { sound.pop(); setOpen('guide'); }} />`}
    </main>
    <${Hill}><${Crowd} room=${room} onPerson=${(id) => setOpen('person:' + id)} /><//>
    ${open === 'invite' && html`<${Dialog} title="Bring your friends" onClose=${() => setOpen('')}><${Invite} code=${code} password=${state.password} say=${say} onBig=${room.isHost && (() => setOpen('poster'))} /><//>`}
    ${open === 'guide' && html`<${Guides} game=${game} onClose=${() => setOpen('')} />`}
    ${open === 'poster' && html`<${Poster} room=${room} onClose=${() => setOpen('')} />`}
    ${open === 'more' && html`<${Dialog} title="Your place" onClose=${() => setOpen('')}>
      <p>Going to use another phone or browser? Your private link brings you back as <b>${room.who(room.me).name}</b>${room.isHost ? ', the host' : ''}. Don't give it to anybody.</p>
      <${Button} onClick=${() => copy(`${location.origin}/r/${code}#me=${token}`, (text) => { setOpen(''); say(text); })}><${Pic} of="i/key" size="28" />Copy my private link<//>
      <hr /><p class="small">${room.isHost ? 'Closing ends the room for everybody, and deletes all of it.' : 'If you leave, your place, points and wishes are gone. To only take a break, just close the page.'} Unused rooms go away after 7 days, or after 90 if they have wish lists.</p>
      <${Button} kind="danger" onClick=${() => { if (confirm(room.isHost ? 'Close this room for everybody?' : 'Leave this room?')) act(room.isHost ? 'closeRoom' : 'leave'); setOpen(''); }}>${room.isHost ? 'Close the room' : 'Leave the room'}<//>
    <//>`}
    ${person && html`<${Person} room=${room} who=${person} onClose=${() => setOpen('')} />`}
    ${toast && html`<p class="toast" role="alert" key=${toast.at}>${toast.text}</p>`}`;
}

function App() {
  const [code, go] = useAddress();
  const [token, setToken] = useState(() => rooms.token(code));
  const [shown, setShown] = useState(code);
  if (shown !== code) { setShown(code); setToken(rooms.token(code)); return null; }
  if (!code) return html`<${Home} go=${go} />`;
  if (code.startsWith('guide')) return html`<${GuidePage} of=${code} go=${go} />`;
  if (!token) return html`<${Join} code=${code} go=${go} onIn=${setToken} />`;
  return html`<${Room} code=${code} token=${token} key=${code + token} go=${go} />`;
}

render(html`<${App} />`, document.getElementById('app'));
