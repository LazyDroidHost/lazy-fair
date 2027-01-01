import { html, useState, useDo, sound, many, confetti, picture, FOODS, Pic, Face, Button, Choice, Stepper, StartOver, Countdown, Waiting } from '../lib.js';

const look = (choice) => picture(choice.text, 't/' + FOODS[(choice.id * 7) % FOODS.length]);

function Setup({ room }) {
  const { view } = room;
  const [question, setQuestion] = useState(view.question);
  const [choices, setChoices] = useState(view.choices.length ? view.choices : ['', '', '']);
  const [most, setMost] = useState(view.most);
  const [extra, setExtra] = useState(view.extra);
  const [shared, setShared] = useState(view.shared);
  const [minutes, setMinutes] = useState(view.minutes);
  const edit = (i, text) => setChoices(choices.map((c, j) => j === i ? text : c));
  const all = Math.max(choices.filter((c) => c.trim()).length + extra, 2);
  return html`<form class="panel" onSubmit=${(e) => { e.preventDefault(); if (room.act('start', { text: question, choices, n: Math.min(most, all), extra, on: shared, minutes: Number(minutes), round: view.round })) sound.go(); }}>
    <label>Your question<input value=${question} required maxlength="200" placeholder="What's for lunch?" autocomplete="off" onInput=${(e) => setQuestion(e.target.value)} /></label>
    <fieldset class="plainset"><legend>Choices</legend>${choices.map((c, i) => html`<div class="choicerow" key=${i}><${Pic} of=${look({ text: c, id: i + 1 })} size="36" />
      <input value=${c} maxlength="80" aria-label=${`Choice ${i + 1}`} placeholder=${i < 2 ? `Choice ${i + 1}` : `Choice ${i + 1}, or leave it empty`} autocomplete="off" onInput=${(e) => edit(i, e.target.value)} />
      ${choices.length > 2 && html`<button type="button" class="close" aria-label=${`Delete choice ${i + 1}`} onClick=${() => setChoices(choices.filter((_, j) => j !== i))}>×</button>`}</div>`)}
      <div><button type="button" class="chip" disabled=${choices.length >= 20} onClick=${() => { sound.pop(); setChoices([...choices, '']); }}>+ Choice</button></div></fieldset>
    <div class="row setting"><span>Choices that each person can take</span><${Stepper} label="Choices that each person can take" value=${Math.min(most, all)} most=${Math.min(all, 20)} onChange=${setMost} /></div>
    <div class="row setting"><span>Extra choices that guests may add</span><${Stepper} label="Extra choices that guests may add" least=${0} most=${10} value=${extra} onChange=${setExtra} /></div>
    ${extra > 0 && html`<div class="row setting"><span>${extra === 1 ? 'This one is for' : `These ${extra} are for`}</span><${Choice} label="Who the extra choices are for" value=${shared} onChange=${setShared} options=${[[false, 'Each guest'], [true, 'The whole room']]} /></div>`}
    <label class="inline seconds">Minutes to vote<input type="number" inputmode="numeric" min="1" max="60" step="1" required value=${minutes} onInput=${(e) => setMinutes(e.target.value)} /></label>
    <button class="btn big">Ask everybody</button>
  </form>`;
}

function Add({ room }) {
  const [text, setText] = useState('');
  const { more, shared, round } = room.view;
  return html`<form class="noteform" onSubmit=${(e) => { e.preventDefault(); if (text.trim() && room.act('add', { text, round })) { setText(''); sound.pop(); } }}>
    <label>${room.isHost ? 'Forgot one?' : `Something missing? ${shared ? 'The room' : 'You'} can add ${many(more, 'choice')}.`}<input value=${text} maxlength="80" autocomplete="off" aria-label="Another choice" onInput=${(e) => setText(e.target.value)} /></label>
    <button class="btn small" disabled=${!text.trim()}>Add it</button></form>`;
}

function Result({ room }) {
  const { view } = room;
  const all = view.done.length;
  const rows = [...view.choices].sort((a, b) => (b.votes || 0) - (a.votes || 0)), most = rows[0].votes || 0;
  return html`<section class="panel"><p class="center">${many(all, 'person', 'people')} voted${view.most > 1 ? `, with up to ${view.most} choices each` : ''}.</p>
    <ol class="bars">${rows.map((c, i) => html`<li key=${c.id} class=${most && (c.votes || 0) === most ? 'best' : ''}><span class="bar-fill" style=${{ transform: `scaleX(${most ? (c.votes || 0) / most : 0})`, transitionDelay: i * 0.08 + 's' }}></span>
      <${Pic} of=${look(c)} size="48" /><b class="name">${c.text}</b><span class="time"><b class="value">${c.votes || 0}</b><small>${all ? Math.round((c.votes || 0) / all * 100) : 0}%</small></span></li>`)}</ol></section>`;
}

export function Poll({ room }) {
  const { view, isHost } = room;
  const done = view.phase === 'done';
  useDo(view.phase, () => {
    if (view.phase === 'open') sound.go();
    if (done) { if (view.done.length) confetti(['i/ballot-box-with-ballot', 'i/star', 'i/bar-chart']); else sound.sad(); }
  });
  useDo(view.done?.length, () => { if (isHost && view.phase === 'open') sound.pop(); });
  if (view.phase === 'setup') return isHost ? html`<${Setup} room=${room} key=${view.round} />` : html`<${Waiting} of="i/raising-hands" title="Your opinion, please!">${room.host.name} is writing a question.<//>`;
  const title = html`<h2 class="question">${view.question}</h2>`;
  if (done) return html`${title}${view.done.length ? html`<${Result} room=${room} />` : html`<${Waiting} of="i/sleeping-face" title="Nobody voted" />`}
    ${isHost && html`<${StartOver} kind="big" onClick=${() => room.act('new')} />`}`;
  const left = view.most - view.mine.length;
  return html`${title}<${Countdown} view=${view} key=${view.round} />
    <p class="progress needed" aria-live="polite">${view.most === 1 ? (left ? 'Take one' : 'You can still change it') : left ? `Take up to ${many(left, 'more', 'more')}` : `That's all ${view.most}`}</p>
    <div class="options">${view.choices.map((c) => {
      const mine = view.mine.includes(c.id);
      return html`<div class="option" key=${c.id}><button type="button" class="picker wideone" aria-pressed=${mine} onClick=${() => { sound.pop(); room.act('vote', { n: c.id, on: !mine, round: view.round }); }}>
          <${Pic} of=${look(c)} size="52" /><span>${c.text}</span>${c.by && html`<${Face} who=${room.who(c.by)} size="34" title=${'Added by ' + room.who(c.by).name} />`}${mine && html`<${Pic} of="i/check-mark-button" size="34" class="plop" />`}</button>
        ${isHost && c.by && html`<button type="button" class="chip" aria-label=${`Take out ${c.text}`} onClick=${() => room.act('remove', { n: c.id })}><${Pic} of="i/wastebasket" size="24" /></button>`}</div>`;
    })}</div>
    ${view.more > 0 && html`<section class="panel"><${Add} room=${room} /></section>`}
    <section class="panel center"><h2 aria-live="polite">${many(view.done.length, 'person has', 'people have')} voted</h2>
      <p class="small">Nobody can see who chose what. The result comes when the time is over${view.extra ? '' : ', or when everybody is done'}.</p>
      ${isHost && html`<${Button} kind="big" onClick=${() => room.act('reveal', { round: view.round })}>Close the poll now<//>`}</section>
    ${isHost && html`<${StartOver} sure=${view.done.length > 0 && 'Delete all votes, and change the question?'} onClick=${() => room.act('new')} />`}`;
}
