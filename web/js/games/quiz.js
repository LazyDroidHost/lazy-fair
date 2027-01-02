import { html, useState, useEffect, useRef, useDo, useClock, sound, store, many, shake, confetti, Pic, Face, Button, Choice, Countdown, StartOver, Podium, places, Dialog, Waiting, medal } from '../lib.js';
import { GameScores, TeamScores, TeamWin, cheer } from '../teams.js';

// Each choice has a fruit, so nobody has to rely on the color.
const FRUITS = [['i/strawberry', 'red'], ['i/blueberries', 'blue'], ['i/lemon', 'yellow'], ['i/kiwi-fruit', 'green']];
const TIMES = [5, 10, 20, 30, 45, 60, 90, 120];
const empty = () => ({ text: '', choices: ['', '', '', ''], right: 0, seconds: 20 });
const SAMPLE = `How many hearts does an octopus have?
- One
* Three
- Eight

(10) A group of flamingos is called a…
* Flamboyance
- Pinkness
- Wobble
- Salsa

Bananas are berries, but strawberries are not.
* True
- False

What did the first webcam in the world watch?
- A parking lot
- A goldfish
* A coffee pot
- The moon`;

function write(questions) {
  return questions.map((q) => (q.seconds === 20 ? '' : `(${q.seconds}) `) + q.text + '\n' + q.choices.map((c, i) => [c, i]).filter(([c]) => c.trim()).map(([c, i]) => (i === q.right ? '* ' : '- ') + c).join('\n')).join('\n\n');
}

function read(text) {
  return text.split(/\n\s*\n/).map((block) => block.split('\n').map((l) => l.trim()).filter(Boolean)).filter((lines) => lines.length).map((lines, i) => {
    const choices = lines.filter((l) => /^[*-]/.test(l)), rest = lines.filter((l) => !/^[*-]/.test(l)).join(' ');
    const [, time, question] = /^(?:\((\d+)\)\s*)?(.*)$/.exec(rest);
    const right = choices.findIndex((c) => c.startsWith('*'));
    if (!question) throw new Error(`Question ${i + 1} has no text.`);
    if (choices.length < 2 || choices.length > 4) throw new Error(`“${question.slice(0, 40)}” needs 2 to 4 choices. Each goes on a line of its own, and starts with - or *.`);
    if (right < 0 || choices.filter((c) => c.startsWith('*')).length > 1) throw new Error(`“${question.slice(0, 40)}” needs exactly one choice with a *, the right one.`);
    return { text: question, choices: choices.map((c) => c.slice(1).trim()), right, seconds: Number(time) || 20 };
  });
}

function AsText({ questions, onDone, onClose }) {
  const [text, setText] = useState(write(questions) || SAMPLE);
  const [wrong, setWrong] = useState('');
  return html`<${Dialog} title="All questions as text" wide onClose=${onClose}>
    <p>Put an empty line between questions. The right answer gets a <b>*</b>, the others a <b>-</b>. A number in front, such as <b>(10)</b>, is the time in seconds.</p>
    <textarea rows="14" aria-label="Questions" value=${text} onInput=${(e) => setText(e.target.value)} spellcheck=${false}></textarea>
    ${wrong && html`<p class="wrong" role="alert">${wrong}</p>`}
    <div class="row"><${Button} onClick=${() => { try { onDone(read(text)); } catch (e) { setWrong(e.message); } }}>Use these<//><${Button} kind="plain" onClick=${onClose}>Cancel<//></div>
  <//>`;
}

function Editor({ room }) {
  const [questions, setQuestions] = useState(() => {
    const start = room.view.questions?.length ? room.view.questions : store.get('quiz', []);
    return start.length ? start : [empty()];
  });
  const [asText, setAsText] = useState(false);
  const timer = useRef(), latest = useRef();
  const change = (next, typing) => {
    setQuestions(next);
    latest.current = next;
    store.set('quiz', next);
    clearTimeout(timer.current);
    timer.current = setTimeout(save, 900);
    if (!typing) save(); // Safari doesn't focus what you tap, so nothing else would save it if you leave right away.
  };
  const save = () => { clearTimeout(timer.current); if (latest.current) { room.act('save', { questions: latest.current }); latest.current = null; } };
  useEffect(() => () => clearTimeout(timer.current), []);
  const edit = (i, more, typing) => change(questions.map((q, j) => j === i ? { ...q, ...more } : q), typing);
  const move = (i, by) => { const next = [...questions]; [next[i], next[i + by]] = [next[i + by], next[i]]; change(next); };
  const guests = room.people.filter((p) => !p.host).length;
  return html`<div class="editor" onFocusOut=${save}>
    ${room.teams.length > 1 && html`<section class="panel center"><h2>Who plays?</h2><${Choice} label="Who plays" value=${room.view.teams} onChange=${(on) => room.act('teams', { on })} options=${[[false, 'Everybody for themselves'], [true, 'Your teams']]} />
      ${room.view.teams && html`<p>Everybody answers on their own phone. A team gets the average of its people, so the teams don't have to be equal.</p>`}</section>`}
    <div class="row middle"><${Button} kind="small plain" onClick=${() => setAsText(true)}><${Pic} of="i/memo" size="26" />Paste or copy as text<//></div>
    ${questions.map((q, i) => html`<section class="panel card" key=${i}><h2>Question ${i + 1}</h2>
      <textarea rows="2" maxlength="300" aria-label=${`Question ${i + 1}`} placeholder="What do you want to know?" value=${q.text} onInput=${(e) => edit(i, { text: e.target.value }, true)}></textarea>
      <div class="choices edit">${q.choices.map((choice, j) => html`<div key=${j} class=${'answer ' + FRUITS[j][1]}>
        <${Pic} of=${FRUITS[j][0]} size="36" /><input value=${choice} maxlength="120" aria-label=${`Choice ${j + 1}`} placeholder=${j < 2 ? `Choice ${j + 1}` : `Choice ${j + 1}, or leave it empty`} onInput=${(e) => edit(i, { choices: q.choices.map((c, k) => k === j ? e.target.value : c) }, true)} />
        <label class="isright"><input type="radio" name=${'right' + i} checked=${q.right === j} onChange=${() => { sound.pop(); edit(i, { right: j }); }} /><span>Right</span></label></div>`)}</div>
      <div class="row tools">
        <label class="inline">Time<select value=${q.seconds} onChange=${(e) => edit(i, { seconds: Number(e.target.value) })}>${[...new Set([...TIMES, q.seconds])].sort((a, b) => a - b).map((s) => html`<option value=${s} selected=${s === q.seconds}>${s} seconds</option>`)}</select></label>
        ${q.choices.length < 4 && html`<button type="button" class="chip" onClick=${() => edit(i, { choices: [...q.choices, ''] })}>+ Choice</button>`}
        <span class="gap"></span>
        <span class="together"><button type="button" class="chip" aria-label=${`Move question ${i + 1} up`} disabled=${i === 0} onClick=${() => move(i, -1)}>↑</button>
        <button type="button" class="chip" aria-label=${`Move question ${i + 1} down`} disabled=${i === questions.length - 1} onClick=${() => move(i, 1)}>↓</button>
        <button type="button" class="chip" aria-label=${`Delete question ${i + 1}`} onClick=${() => { if (!q.text && !q.choices.some(Boolean) || confirm('Delete this question?')) change(questions.length > 1 ? questions.filter((_, j) => j !== i) : [empty()]); }}><${Pic} of="i/wastebasket" size="24" /></button></span>
      </div></section>`)}
    <div class="row middle"><${Button} kind="plain" busy=${questions.length >= 100} onClick=${() => { sound.pop(); change([...questions, empty()]); }}>+ Another question<//>
      <${Button} kind="big" busy=${!guests} onClick=${() => { clearTimeout(timer.current); latest.current = null; if (room.act('start', { questions })) sound.go(); }}>Start the quiz<//></div>
    ${!guests && html`<p class="center">Somebody has to join before you can start.</p>`}
    ${asText && html`<${AsText} questions=${questions.filter((q) => q.text || q.choices.some(Boolean))} onClose=${() => setAsText(false)} onDone=${(next) => { change(next.length ? next : [empty()]); setAsText(false); }} />`}</div>`;
}

function Scores({ room, top = 5 }) {
  const { view, me } = room;
  const mine = view.ranking.findIndex((r) => r.id === me);
  const all = places(view.ranking);
  const rows = all.slice(0, top);
  if (mine >= top) rows.push(all[mine]);
  return html`<ol class="ranking">${rows.map((r) => html`<li key=${r.id} class=${r.id === me ? 'me' : ''}>${r.score ? medal(r.place - 1) : html`<b class="place">${r.place}</b>`}<${Face} who=${room.who(r.id)} size="44" /><b class="name">${room.who(r.id).name}</b>
    <span class="time"><b class="value">${r.score.toLocaleString('en-US')}</b>${r.plus > 0 && html`<small class="plus">+${r.plus}</small>`}</span></li>`)}</ol>`;
}

export function Quiz({ room }) {
  const { view, me, isHost } = room;
  const now = useClock(view.phase === 'ask' ? view.openAt : 0);
  const reading = view.phase === 'ask' && now < view.openAt;
  const count = Math.ceil((view.openAt - now) / 1000);
  useDo(reading ? count : 0, () => { if (reading) sound.knock(); else if (view.phase === 'ask') sound.go(); });
  useDo(view.phase + view.round, () => {
    if (view.phase === 'show' && !isHost) { if (view.points > 0) confetti(); else sound.sad(); }
    if (view.phase === 'show' && isHost) sound.win();
    if (view.phase === 'over' && view.teams) cheer(room, view.won); else if (view.phase === 'over') confetti(['i/trophy', 'i/star', 'i/1st-place-medal']);
  });
  if (view.phase === 'setup') return isHost ? html`<${Editor} room=${room} />` : html`<${Waiting} of="i/brain" title="Warm up your brain">${room.host.name} is getting the questions ready.<//>`;
  const inTeams = { ...room, view: { ...view, teams: room.teams.map((t) => t.name) } };
  if (view.phase === 'over') {
    return html`${view.teams ? html`<${TeamWin} room=${room} won=${view.won} /><${GameScores} room=${inTeams} title="This quiz" /><${TeamScores} room=${room} />` : html`<${Podium} room=${room} people=${view.ranking} />`}
      ${(view.teams || view.ranking.length > 3) && html`<section class="panel">${view.teams && html`<h2>The best brains</h2>`}<${Scores} room=${room} top=${isHost ? 500 : 10} /></section>`}
      ${isHost && html`<${StartOver} kind="big" onClick=${() => room.act('stop')} />`}`;
  }

  const shown = view.phase === 'show';
  const most = shown ? Math.max(1, ...view.counts) : 1;
  const may = !isHost && !shown && view.mine === undefined;
  return html`<p class="progress">Question ${view.at + 1} of ${view.total}</p>
    <h2 class="question" key=${view.round}>${view.text}</h2>
    ${reading ? html`<div class="three" key=${count}>${count}</div>` : html`
      ${!shown && html`<${Countdown} view=${view} key=${view.round} />`}
      <div class="choices">${view.choices.map((choice, i) => html`<button type="button" key=${i} disabled=${!may} class=${`answer ${FRUITS[i][1]} ${view.mine === i ? 'mine' : ''} ${shown ? (i === view.right ? 'correct' : 'faded') : !may && !isHost && view.mine !== i ? 'faded' : ''}`}
        onClick=${() => { sound.pop(); shake(20); room.act('answer', { n: i, round: view.round }); }}>
        ${shown && html`<span class="votebar" style=${{ transform: `scaleX(${view.counts[i] / most})` }}></span>`}
        <${Pic} of=${FRUITS[i][0]} size="52" /><span>${choice}</span>${shown && html`<b class="votes">${view.counts[i]}</b>`}${shown && i === view.right && html`<${Pic} of="i/check-mark-button" size="36" />`}</button>`)}</div>`}
    <div class="verdict" aria-live="polite">
      ${!reading && !shown && (isHost ? html`<h2>${many(view.answered, 'answer')}</h2>` : view.mine !== undefined && html`<h2>Locked in! Now act natural.</h2>`)}
      ${shown && !isHost && html`<h2>${view.points > 0 ? `Right! +${view.points}` : view.mine === undefined ? 'Too slow!' : 'Nope!'}</h2>`}
    </div>
    ${isHost && html`<div class="row middle">${shown ? html`<${Button} kind="big" onClick=${() => room.act('next', { round: view.round })}>${view.at + 1 < view.total ? 'Next question' : 'And the winner is…'}<//>` : html`<${Button} kind="small plain" onClick=${() => room.act('skip', { round: view.round })}>Show the answer now<//>`}</div>`}
    ${shown && view.teams && html`<${GameScores} room=${inTeams} title="The teams" plus=${view.plus} />`}
    ${shown && html`<section class="panel">${view.teams && html`<h2>The best brains</h2>`}<${Scores} room=${room} /></section>`}
    ${isHost && html`<${StartOver} sure="Go back to the questions? All points are gone." onClick=${() => room.act('stop')} />`}`;
}
