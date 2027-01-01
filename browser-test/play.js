// Plays every game in a real browser, with a host on a computer and guests on phones, all at the same time.
//
//   npm test                  everything, or some of it: npm test -- quiz santa
//   npm run phones            the same with the host on a phone too, and with long names
//   npm run pictures          also makes the pictures in docs/images
//   ENGINE=webkit npm test    in the engine of Safari, or ENGINE=firefox
//
// It finds games that don't work, mistakes in the console, missing pictures, and pages that are too wide for a phone.
import { spawn, execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import * as playwright from 'playwright';

const here = import.meta.dirname;
const words = process.argv.slice(2);
const pictures = words.includes('--pictures');
const phones = words.includes('--phones');
const only = words.filter((w) => !w.startsWith('--'));
const engine = process.env.ENGINE || 'chromium';
const work = mkdtempSync(join(tmpdir(), 'lazy-fair-'));
const shots = join(here, phones ? 'shots-phones' : 'shots');
rmSync(shots, { recursive: true, force: true });
mkdirSync(shots, { recursive: true });

execFileSync('go', ['build', '-o', join(work, 'lazy-fair'), '.'], { cwd: join(here, '..'), stdio: 'inherit' });
const PORT = 18000 + Math.floor(Math.random() * 2000);
const server = spawn(join(work, 'lazy-fair'), { env: { ...process.env, HOST: '127.0.0.1', PORT, DATA_DIR: work, TRUST_PROXY: 'forwarded' }, stdio: 'inherit' });
const local = `http://127.0.0.1:${PORT}`;
for (let i = 0; i < 50; i++) { try { await fetch(local + '/healthz'); break; } catch { await wait(100); } }

// In the pictures, the room should have a nice address.
const URL = pictures ? 'http://fair.example.com' : local;
const browser = await playwright[engine].launch(pictures ? { args: [`--host-resolver-rules=MAP fair.example.com:80 127.0.0.1:${PORT}`] } : {});

const PHONE = phones ? { width: 360, height: 740 } : { width: 390, height: 800 }, DESK = phones ? PHONE : { width: 1180, height: 800 };
const WIDTHS = [320, 360, 393, 430]; // A small old phone, and what most people have.
const MORE = phones ? [[740, 360], [820, 1100]] : []; // A phone on its side, and a tablet.
// The longest names that people can have, and short ones next to them.
const NAMES = phones ? ['Maximiliana-Josefina', 'Bartholomew Wigglebu', 'Jo', 'WWWWWWWWWWWWWWWWWWWW', 'Eñe', 'Fatima', 'Gus'] : ['Ana', 'Ben', 'Chloé', 'Dong-hyun', 'Eñe', 'Fatima', 'Gus'];
const [ANA, BEN, CHLOE, DONG] = NAMES;
const ANIMALS = Object.fromEntries(NAMES.map((name, i) => [name, ['fox', 'panda', 'frog', 'tiger-face', 'unicorn', 'penguin', 'octopus'][i]]));
const problems = [];
// What browsers say that isn't our mistake: the wrong password that we try, a font that Firefox repairs, a room that isn't
// there, and the style that Playwright adds for a picture in WebKit.
const FINE = /status of 40[34]|downloadable font|preloaded with link preload|Refused to apply a stylesheet/;
let visitors = 0;

function wait(ms) { return new Promise((r) => setTimeout(r, ms)); }

async function open(label, name, size) {
  // Each comes from an address of their own, as on the internet.
  const context = await browser.newContext({ viewport: size, deviceScaleFactor: pictures ? 2 : 1, hasTouch: size === PHONE, isMobile: phones && engine !== 'firefox', extraHTTPHeaders: { 'X-Forwarded-For': `10.0.0.${++visitors}` } });
  await context.addInitScript((me) => { if (!localStorage.getItem('fair:me')) localStorage.setItem('fair:me', JSON.stringify(me)); }, { avatar: ANIMALS[name] });
  await context.addInitScript(() => { // hold(true) stops the time of a page and what it hears, so a picture isn't too late.
    const Real = WebSocket, real = Date.now, heard = [];
    let still = 0;
    window.WebSocket = class extends Real {
      set onmessage(what) { super.onmessage = (e) => { if (still && e.data.includes('"t":"state"')) heard.push(() => what(e)); else what(e); }; }
    };
    Date.now = () => still || real();
    window.hold = (on) => { still = on ? real() : 0; if (!on) heard.splice(0).forEach((tell) => tell()); };
  });
  // Without a graphics chip, this engine needs most of a processor core per page to move the sky. Only the sky stands still.
  if (engine === 'webkit') await context.addInitScript(() => {
    const sheet = new CSSStyleSheet();
    sheet.replaceSync('.sun, .cloud { animation-play-state: paused !important; }');
    document.adoptedStyleSheets = [sheet];
  });
  const page = await context.newPage();
  page.label = `${label}-${name}`;
  page.setDefaultTimeout(15000);
  page.on('console', (m) => { if (['error', 'warning'].includes(m.type()) && !FINE.test(m.text())) problems.push(`${page.label}: ${m.text()}`); });
  page.on('pageerror', (e) => problems.push(`${page.label}: ${e.stack}`));
  page.on('dialog', (d) => d.accept());
  return page;
}

// look finds what a person would see at once, and a test usually doesn't. It runs in the page.
function look() {
  const wrong = [];
  const name = (e) => `${e.tagName.toLowerCase()}${typeof e.className === 'string' && e.className ? '.' + e.className.trim().replace(/\s+/g, '.') : ''} "${(e.textContent || e.value || '').trim().slice(0, 24)}"`;
  const box = (e) => e.getBoundingClientRect();
  const middle = (e) => (box(e).left + box(e).right) / 2;
  const scope = document.querySelector('dialog[open]') || document.getElementById('app');
  const seen = [...scope.querySelectorAll('*')].filter((e) => box(e).width > 0 && box(e).height > 0 && getComputedStyle(e).visibility !== 'hidden'
    && !e.closest('.ferris, .prizewheel, .snow, .hill > svg, .awning, .shaking, .knob, .switch input, option'));
  for (const e of scope.querySelectorAll('img')) if (e.parentElement.offsetWidth && getComputedStyle(e).display !== 'none' && !(e.offsetWidth && e.offsetHeight)) wrong.push(`invisible: ${name(e)} ${e.getAttribute('src')}`);
  for (const e of seen) {
    const at = box(e);
    if (at.left < -1 || at.right > innerWidth + 1) wrong.push(`off the screen: ${name(e)} ${Math.round(at.left)} to ${Math.round(at.right)}`);
    const around = !e.matches('dialog, dialog *') === !scope.matches('dialog') && e.parentElement.closest('.panel, .group, .booth, .arena, .fighter, .weapon, .picker, .queue li, .inside, .ticket, .answer, .ranking li, .scores li, .group li, .theirs li, .step, .sign, .question, .btn, .chip');
    if (around && scope.contains(around) && !e.closest('.lost')) {
      const edge = box(around);
      if (at.left < edge.left - 1 || at.right > edge.right + 1) wrong.push(`sticks out of ${name(around)}: ${name(e)} by ${Math.round(Math.max(edge.left - at.left, at.right - edge.right))}`);
    }
    const text = [...e.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim());
    if (text && e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).overflowX === 'hidden' && !e.closest('.crowd')) wrong.push(`text is cut: ${name(e)}`);
    if (text && parseFloat(getComputedStyle(e).fontSize) < 11.5) wrong.push(`tiny text: ${name(e)}`);
    if (e.matches('button, a.btn, input, select, textarea') && (at.height < 38 || at.width < 38) && !e.matches('input[type=radio]')) wrong.push(`hard to hit: ${name(e)} ${Math.round(at.width)} x ${Math.round(at.height)}`);
  }
  const taps = seen.filter((e) => e.matches('.btn, .chip, .close, .stepper button, .judge button, .answer, .weapon, .picker, input, textarea, .someone') && !e.closest('.bar'));
  taps.forEach((a, i) => taps.slice(i + 1).forEach((b) => {
    if (a.contains(b) || b.contains(a)) return;
    const p = box(a), q = box(b);
    if (Math.min(p.right, q.right) - Math.max(p.left, q.left) > 2 && Math.min(p.bottom, q.bottom) - Math.max(p.top, q.top) > 2) wrong.push(`on top of each other: ${name(a)} and ${name(b)}`);
  }));
  for (const one of scope.querySelectorAll('.booth:not(:hover)')) {
    if (['.wares', '.awning', '.wares img:nth-child(2)'].some((part) => Math.abs(middle(one.querySelector(part)) - middle(one)) > 0.6)) wrong.push(`not in the middle of the booth: ${one.dataset.game}`);
  }
  const arena = scope.querySelector('.arena');
  if (arena) {
    const [left, right] = arena.querySelectorAll('.fighter');
    if (!arena.matches('.w0, .w1') && Math.abs((middle(left) + middle(right)) / 2 - middle(arena)) > 1.5) wrong.push('the fighters are not even');
    for (const one of [left, right]) for (const e of one.children) if (!one.matches('.lost, .won') && Math.abs(middle(e) - middle(one)) > 1.5) wrong.push(`not below each other: ${name(e)}`);
  }
  for (const e of scope.querySelectorAll('.panel.center > *, .verdict > *, .waiting > *, .buzzing > *, .row.middle')) {
    if (box(e).width && Math.abs(middle(e) - middle(e.parentElement)) > 1.5) wrong.push(`not in the middle: ${name(e)}`);
  }
  return [...new Set(wrong)];
}

// settle ends what is still moving because the page has another size now.
const settle = (page) => page.evaluate(() => document.getAnimations().forEach((a) => a instanceof CSSTransition && a.finish()));

async function shot(page, name, whole = true) {
  const broken = await page.evaluate(() => {
    hold(true);
    document.getElementById('confetti').replaceChildren(); // It's in front of what we want to see.
    return [...document.images].filter((i) => i.complete && !i.naturalWidth).map((i) => i.src);
  });
  if (broken.length) problems.push(`${name}: no picture ${broken}`);
  const size = page.viewportSize();
  for (const [width, height] of size.width < 600 ? [...WIDTHS.map((w) => [w, size.height]), ...MORE] : [[size.width, size.height]]) {
    if (width !== page.viewportSize().width) {
      await page.setViewportSize({ width, height });
      await page.waitForFunction((w) => innerWidth === w || document.documentElement.clientWidth === w, width, { timeout: 2000 }).catch(() => {});
      await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));
    }
    await settle(page);
    for (const wrong of await page.evaluate(look)) problems.push(`${name}, ${width} wide: ${wrong}`);
  }
  await page.setViewportSize(size);
  await settle(page);
  if (pictures) await page.evaluate(() => scrollTo(0, 0));
  await page.screenshot({ path: join(shots, name + '.png'), fullPage: whole && !pictures });
  await page.evaluate(() => hold(false));
}

async function room(label, guests, password) {
  const host = await open(label, ANA, DESK);
  await host.goto(URL);
  await host.getByRole('button', { name: 'Open a room' }).click();
  await host.getByLabel('Your name').fill(ANA);
  if (password) await host.getByLabel('Room password').fill(password);
  await host.getByRole('button', { name: 'Open it' }).click();
  await host.waitForURL(/\/r\//);
  const pages = [];
  for (const name of Object.keys(ANIMALS).slice(1, guests + 1)) {
    const page = await open(label, name, PHONE);
    await page.goto(host.url());
    await page.getByLabel('Your name').fill(name);
    if (password) {
      await page.getByLabel('Room password').fill('nope');
      await page.getByRole('button', { name: 'Let me in' }).click();
      await page.getByText("That isn't the password").waitFor();
      if (name === BEN) await shot(page, 'join-phone');
      await page.getByLabel('Room password').fill(password);
    }
    await page.getByRole('button', { name: 'Let me in' }).click();
    await page.getByText(`You're in, ${name}!`).waitFor();
    pages.push(page);
  }
  return [host, ...pages];
}
const booth = (host, name) => host.getByRole('button', { name: new RegExp('^' + name) }).click();
const btn = (page, name) => page.getByRole('button', { name, exact: true });

const tests = {
  async home() {
    const page = await open('home', ANA, DESK), phone = await open('home', BEN, PHONE);
    await Promise.all([page.goto(URL), phone.goto(URL)]);
    await wait(900);
    await shot(page, 'home');
    await shot(phone, 'home-phone');
    await phone.getByRole('button', { name: 'Open a room' }).click();
    await shot(phone, 'open-phone');
    await phone.getByRole('button', { name: 'Choose another animal' }).click();
    await shot(phone, 'animals-phone');
    await phone.goto(URL + '/r/BBBBB');
    await phone.getByText('Nobody here').waitFor();
    await shot(phone, 'nobody-phone');
  },

  async lobby() {
    const [host, ben, chloe] = await room('lobby', 6, 'sesame');
    await host.getByText('6 guests').waitFor();
    await wait(700);
    await shot(host, 'lobby');
    await shot(ben, 'lobby-phone');
    await host.getByRole('button', { name: /^Gus/ }).click();
    await wait(300);
    await shot(host, 'person', false);
    await btn(host, 'Remove from the room').click();
    await shot(host, 'person-sure', false);
    await btn(host, 'Yes, remove Gus').click();
    await host.getByText('5 guests').waitFor();
    await host.getByRole('button', { name: /^Room/ }).click();
    await wait(400);
    await shot(host, 'invite', false);
    await host.keyboard.press('Escape');
    await btn(ben, 'More').click();
    await wait(300);
    await shot(ben, 'more-phone', false);
    await ben.keyboard.press('Escape');
    if (!pictures && engine === 'chromium') { // The others don't let a test read what was copied.
      await chloe.context().grantPermissions(['clipboard-read', 'clipboard-write']);
      await btn(chloe, 'More').click();
      await btn(chloe, 'Copy my private link').click();
      const other = await open('lobby', 'Gus', PHONE);
      await other.goto(await chloe.evaluate(() => navigator.clipboard.readText()));
      await other.getByText(`You're in, ${CHLOE}!`).waitFor();
      if (other.url().includes('#')) problems.push('the private link stays in the address');
    }
    await ben.reload();
    await ben.getByText(`You're in, ${BEN}!`).waitFor();
    await btn(host, 'More').click();
    await btn(host, 'Close the room').click();
    await ben.getByText('The fair has moved on').waitFor();
    await shot(ben, 'closed-phone');
    await btn(ben, 'To the entrance').click();
    await shot(host, 'closed');
  },

  async rps() {
    const [host, ben, chloe] = await room('rps', 2);
    await booth(host, 'Rock Paper Scissors');
    await shot(ben, 'rps-wait-phone');
    await host.locator('.picker').nth(0).click();
    await host.locator('.picker').nth(1).click();
    if (phones) await host.getByRole('radio', { name: '5 rounds' }).click(); // The most stars.
    for (const now of ['4', '5']) { await host.getByLabel('Seconds to choose').getByLabel('More').click(); await host.getByLabel('Seconds to choose').getByText(now, { exact: true }).waitFor(); }
    await shot(host, 'rps-setup');
    await btn(host, 'Fight!').click();
    await ben.getByText('Get ready…').waitFor();
    await ben.getByText('Your choice?').waitFor();
    await shot(ben, 'rps-phone');
    await host.getByText('Nobody chose in time. Again!').waitFor();
    await btn(host, 'Next round').click();
    await btn(ben, 'rock').click();
    await chloe.getByText('Ready!').waitFor();
    await shot(chloe, 'rps-watch-phone');
    await host.getByText('You were too slow!').waitFor();
    await ben.getByText(`${ANA} was too slow!`).waitFor();
    await wait(2200);
    await shot(chloe, 'rps-slow-phone');
    await ben.getByText(`${ANA} starts the next round.`).waitFor();
    if (await ben.getByRole('button', { name: /Next round|Rematch/ }).count()) problems.push('a guest can go on to the next round');
    const rounds = [['rock', 'scissors'], ['rock', 'rock'], ['paper', 'rock']];
    if (phones) rounds.splice(1, 0, ['scissors', 'paper'], ['scissors', 'paper'], ['scissors', 'paper']);
    for (const [i, [a, b]] of rounds.entries()) {
      await btn(host, 'Next round').click();
      await Promise.all([btn(host, a).click(), btn(ben, b).click()]);
      await host.getByText('Rock, paper, scissors…').waitFor();
      await host.getByRole('button', { name: /Next round|Rematch!/ }).waitFor();
      if (!i) { await wait(2200); await shot(host, 'rps-round'); await shot(ben, 'rps-round-phone'); }
    }
    await host.getByText('You win the fight!').waitFor();
    await ben.getByText(`${ANA} wins the fight!`).waitFor();
    await wait(2500);
    await shot(host, 'rps');
    await shot(ben, 'rps-over-phone');
    await btn(host, 'Start over').click();
    await btn(host, 'Fight!').click(); // The same two are still chosen.
    await ben.getByText('Get ready…').waitFor();
  },

  async buzzer() {
    const [host, ...g] = await room('buzzer', 4);
    await booth(host, 'First to Buzz');
    await g[0].getByText('Wait…').waitFor();
    await shot(g[0], 'buzzer-wait-phone');
    await shot(host, 'buzzer-start');
    await btn(host, 'Open the buzzers').click();
    await btn(g[0], '3').waitFor();
    await shot(g[0], 'buzzer-count-phone');
    await btn(host, 'Close the buzzers').click();
    await btn(host, 'Start over').click();
    await btn(host, 'Open the buzzers').click();
    await btn(g[3], '2').dispatchEvent('pointerdown'); // Too early.
    await g[3].getByText('Too early!').waitFor();
    await shot(g[3], 'buzzer-early-phone');
    await btn(g[3], 'Buzz!').waitFor(); // It opens all the same.
    await btn(g[0], 'Buzz!').waitFor();
    await wait(300);
    await shot(g[0], 'buzzer-phone');
    await g[2].locator('.buzzer').dispatchEvent('pointerdown');
    await wait(150);
    await g[0].keyboard.press('Space');
    await wait(80);
    await g[1].locator('.buzzer').dispatchEvent('pointerdown');
    await g[2].getByText("You're 1st").waitFor();
    await g[0].getByText("You're 2nd").waitFor();
    await g[1].getByText("You're 3rd").waitFor();
    await btn(host, `${DONG} is wrong`).click();
    await btn(host, `${BEN} is right`).click();
    await wait(600);
    await shot(host, 'buzzer');
    await shot(g[0], 'buzzer-ranking');
    const less = host.getByLabel('Seconds to count down').getByLabel('Less');
    await less.click();
    await host.getByLabel('Seconds to count down').getByText('2', { exact: true }).waitFor();
    await btn(host, 'Next round').click();
    await host.getByText('Round 2: get ready…').waitFor();
    await shot(host, 'buzzer-count');
    await btn(g[0], 'Buzz!').waitFor();
    await host.getByText('Earlier rounds').click();
    await shot(host, 'buzzer-earlier');
    await btn(host, 'Close the buzzers').click();
    await host.getByText('Round 2 is closed').waitFor();
    await g[0].getByText('Too late for this round.').waitFor();
    await btn(host, 'Start over').click();
    await host.getByText('Ready for the first question?').waitFor();
    await btn(host, 'Open the buzzers').click();
    await host.getByText('Round 1: the buzzers are open!').waitFor();
    await btn(g[0], 'Buzz!').dispatchEvent('pointerdown');
    await g[0].getByText("You're 1st").waitFor();
    for (const page of [g[1], g[2]]) { await page.locator('.buzzer').dispatchEvent('pointerdown'); await page.getByText("You're ").waitFor(); }
    for (const name of [BEN, DONG, CHLOE]) await btn(host, `${name} is right`).click();
    await btn(host, 'Next round').click();
    await btn(g[0], 'Buzz!').dispatchEvent('pointerdown');
    await btn(host, `${BEN} is right`).click();
    await btn(host, 'Finish').click();
    await g[0].getByText('You won! Take a bow.').waitFor();
    await g[1].getByText('You came 2nd.').waitFor();
    await g[2].getByText('You came 2nd.').waitFor(); // They share the step.
    await g[3].getByText('No points this time.').waitFor();
    await wait(1500);
    await shot(host, 'buzzer-podium');
    await shot(g[0], 'buzzer-podium-phone');
    await btn(host, 'Keep playing').click();
    await host.getByText('Round 2 is closed').waitFor();
  },

  async wheel() {
    const [host, ...g] = await room('wheel', 6);
    await booth(host, 'Spin the Wheel');
    await host.getByText('Winners leave the wheel').click();
    await shot(host, 'wheel-start');
    await shot(g[0], 'wheel-wait-phone');
    await btn(host, 'Spin').click();
    await g[0].getByText('Round and round').waitFor();
    const winner = (await host.locator('.winner h2').textContent()).replace('!', '');
    const below = await host.evaluate(() => { // Whose slice is below the pointer?
      const turn = new DOMMatrix(getComputedStyle(document.querySelector('.disc')).transform);
      const names = [...document.querySelectorAll('.disc text')].map((t) => t.textContent);
      return names[Math.floor((((-Math.atan2(turn.b, turn.a) * 180 / Math.PI) % 360) + 360) % 360 / (360 / names.length))];
    });
    if (below.replace('…', '') !== winner.slice(0, below.replace('…', '').length)) problems.push(`the wheel points to ${below}, but ${winner} won`);
    for (const page of g) {
      const says = await page.locator('.winner h2').textContent();
      if ((says === "It's you!") !== (page.label === 'wheel-' + winner)) problems.push(`${page.label} sees ${says}, but ${winner} won`);
    }
    await wait(600);
    await shot(host, 'wheel');
    await shot(g[0], 'wheel-phone');
    await btn(host, 'Spin').click();
    await host.getByText('Round and round').waitFor();
    await host.getByText('Round and round').waitFor({ state: 'hidden' });
    await btn(host, 'Start over').click();
    await g[0].getByText('6 people on the wheel').waitFor();
  },

  async draws() {
    const [host, ...g] = await room('draws', 6);
    await booth(host, 'Group Mixer');
    await shot(g[0], 'groups-wait-phone');
    await host.getByRole('button', { name: new RegExp('^' + ANA) }).click();
    await host.getByText("I'm in the draws too").click();
    await host.keyboard.press('Escape');
    await host.getByText('7 people make 4 groups: 2 + 2 + 2 + 1').waitFor();
    await host.getByRole('radio', { name: 'Never fewer than 2' }).click();
    await host.getByText('7 people make 3 groups: 3 + 2 + 2').waitFor();
    await shot(host, 'groups-start');
    await btn(host, 'Mix them up!').click();
    await g[0].getByText("You're in the").waitFor();
    await wait(1100);
    await shot(host, 'groups');
    await shot(g[0], 'groups-phone');
    await btn(host, 'All booths').click();
    await g[0].getByText(`You're in, ${BEN}!`).waitFor();
    await booth(host, 'Who Goes When');
    await btn(host, 'Line up!').click();
    await host.getByText('Here they come…').waitFor();
    await host.getByText('Here they come…').waitFor({ state: 'hidden' });
    await wait(600);
    await shot(host, 'order');
    await shot(g[0], 'order-phone');
    await btn(host, 'Start over').click();
    await g[0].getByText('Get your ducks in a row').waitFor();
    await host.getByText('7 people will line up.').waitFor(); // The host still takes part.
    await btn(host, 'All booths').click();
    await booth(host, 'Group Mixer');
    await btn(host, 'Start over').click();
    await g[0].getByText('Who will you end up with?').waitFor();
    await btn(host, 'Mix them up!').waitFor();
  },

  async closest() {
    const [host, ...g] = await room('closest', 4);
    await booth(host, 'Closest Guess');
    await host.getByLabel('The question').fill('How many kilos does the pumpkin weigh?');
    await host.getByLabel('Your secret number').fill('1234.56');
    await host.getByLabel('Seconds to guess').fill('300');
    await shot(host, 'closest-setup');
    await btn(host, 'Start guessing').click();
    const guess = async (page, n, shown) => { await page.getByLabel('Your guess').fill(n); await btn(page, "That's my guess").click(); await page.getByText(shown, { exact: true }).waitFor(); };
    await guess(g[0], '1.234', 'Only up to 2 digits after the point.');
    await guess(g[1], '1234.50', '1,234.5');
    await guess(g[0], '1234,62', '1,234.62'); // As close, but later.
    await guess(g[2], '900', '900');
    await guess(g[3], '5000000', '5,000,000');
    await host.getByText('4 of 4 guests have guessed').waitFor();
    await shot(host, 'closest-open');
    await shot(g[0], 'closest-phone');
    await btn(host, 'Show the number').click();
    await g[1].getByText('And the secret number is…').waitFor();
    await shot(g[1], 'closest-rolling-phone');
    await g[1].getByText('You were closest!').waitFor();
    await host.getByText(`${CHLOE} was closest!`).waitFor();
    await wait(2500);
    await shot(host, 'closest');
    await shot(g[1], 'closest-ranking');
    await btn(host, 'Start over').click();
    await g[1].getByText('A secret number is coming').waitFor();
    await host.getByLabel('Your secret number').fill('5');
    if (await host.getByLabel('Seconds to guess').inputValue() !== '300') problems.push('the time to guess is forgotten');
    await host.getByLabel('Seconds to guess').fill('1');
    await btn(host, 'Start guessing').click();
    await g[1].getByText('Nobody guessed.').waitFor(); // By itself.
    await shot(g[1], 'closest-nobody-phone');
    await btn(host, 'Start over').click();
    await host.getByLabel('Your secret number').fill('5');
    await host.getByLabel('Seconds to guess').fill('60');
    await btn(host, 'Start guessing').click();
    await g[1].getByLabel('Your guess').waitFor();
    await btn(host, 'Start over').click();
    await host.getByLabel('Your secret number').waitFor();
  },

  async quiz() {
    const [host, ...g] = await room('quiz', 4);
    await booth(host, 'Quiz Show');
    await host.getByLabel('Question 1', { exact: true }).fill('How many hearts does an octopus have?');
    for (const [i, choice] of ['One', 'Three', 'Eight', 'It lost count'].entries()) await host.getByLabel(`Choice ${i + 1}`).fill(choice);
    await host.getByRole('radio').nth(1).click();
    await shot(host, 'quiz-editor');
    await btn(host, 'All booths').click();
    await booth(host, 'Quiz Show');
    if (await host.getByLabel('Choice 2').inputValue() !== 'Three') problems.push('the quiz is lost when the host goes back');
    await btn(host, 'Paste or copy as text').click();
    const text = host.getByLabel('Questions', { exact: true });
    await shot(host, 'quiz-text', false);
    await text.fill((pictures ? '' : '(60) ') + await text.inputValue() + '\n\n(5) True?\n- No\n* Yes'); // Slow machines need more time for all the pictures.
    await btn(host, 'Use these').click();
    await btn(host, 'Start the quiz').click();
    await g[0].locator('.three').waitFor();
    await wait(500);
    await shot(g[0], 'quiz-reading-phone');
    await btn(g[0], 'Three').waitFor();
    await wait(500);
    await shot(g[0], 'quiz-phone');
    await shot(host, 'quiz-question');
    await btn(g[0], 'Three').click();
    await btn(g[1], 'Three').click();
    await btn(g[2], 'One').click();
    await g[0].getByText('Locked in!').waitFor();
    await shot(g[0], 'quiz-locked-phone');
    await btn(g[3], 'Eight').click();
    await g[0].getByText('Right! +').waitFor();
    await g[2].getByText('Nope!').waitFor();
    await wait(2000); // The right answer hops first.
    await shot(host, 'quiz');
    await shot(g[0], 'quiz-right');
    await btn(host, 'Next question').click();
    await btn(g[1], 'Yes').click();
    await wait(400);
    await btn(g[2], 'Yes').click(); // So all three steps of the podium are taken.
    await g[0].getByText('Too slow!').waitFor();
    await btn(host, 'And the winner is…').click();
    await g[1].getByText('You won!').waitFor();
    await wait(1500);
    await shot(host, 'quiz-winner');
    await shot(g[1], 'quiz-winner-phone');
    await btn(host, 'Start over').click();
    await host.getByLabel('Question 2', { exact: true }).waitFor();
  },

  async santa() {
    const [host, ...g] = await room('santa', 3);
    await booth(host, 'Instant Santa');
    await host.getByLabel('A note for everybody').fill('Up to 20 euros. We meet on December 20th!');
    await btn(host, 'Save').click();
    await g[0].getByText('Up to 20 euros').waitFor();
    for (const page of g) {
      await page.getByLabel('Wish 1', { exact: true }).fill('Socks with tacos on them');
      await page.getByLabel('Link for wish 1').fill('taco-socks.example/size-42?color=salsa');
      await btn(page, '+ Another wish').click();
      await page.getByLabel('Wish 2', { exact: true }).fill('A tiny cactus');
      await btn(page, 'Save my wishes').click();
      await btn(page, 'Saved').waitFor();
    }
    await host.getByText('3 people, 3 wish lists').waitFor();
    await shot(host, 'santa');
    await shot(g[0], 'santa-wishes-phone');
    await btn(host, 'Draw the names').click();
    await host.getByText('The names are drawn!').waitFor();
    await shot(host, 'santa-drawn');
    await shot(g[0], 'santa-gift-phone');
    const got = [];
    for (const page of g) {
      await btn(page, 'See who you got').click();
      got.push(await page.locator('h2.big').textContent());
    }
    if (new Set(got).size !== 3 || got.some((name, i) => g[i].label === 'santa-' + name)) problems.push('a bad draw: ' + got);
    await wait(900);
    await shot(g[0], 'santa-phone');
    await btn(g[0], 'Link').click();
    await g[0].getByText('This link leaves LazyFair').waitFor();
    await wait(400);
    await shot(g[0], 'santa-link', false);
    const link = g[0].getByRole('link', { name: 'Open the link' });
    if (await link.getAttribute('href') !== 'https://taco-socks.example/size-42?color=salsa') problems.push('a wrong link');
    if (await link.getAttribute('rel') !== 'noopener noreferrer nofollow') problems.push('the other website could reach back');
    await btn(host, 'Start over').click();
    await host.getByText('3 people, 3 wish lists').waitFor(); // The wishes stay.
  },
};

const games = Object.keys(tests).filter((name) => !only.length || only.includes(name));
const play = async (name) => {
  const start = Date.now();
  try {
    await tests[name]();
    console.log(`ok    ${name}, ${((Date.now() - start) / 1000).toFixed(1)} s`);
  } catch (e) {
    problems.push(`${name}: ${e.message.slice(0, 900)}`);
  }
};
// All at the same time, or as many as JOBS says.
await Promise.all([...Array(Number(process.env.JOBS) || games.length)].map(async () => { while (games.length) await play(games.shift()); }));

if (pictures && !problems.length) {
  const page = await browser.newPage({ viewport: { width: 1600, height: 900 } });
  const read = (name) => `data:image/png;base64,${readFileSync(join(shots, name + '.png')).toString('base64')}`;
  const save = async (name, from, width) => writeFileSync(join(here, '../docs/images', name + '.webp'), Buffer.from(await page.evaluate(async ([from, width]) => {
    const picture = new Image();
    picture.src = from;
    await picture.decode();
    const canvas = Object.assign(document.createElement('canvas'), { width, height: Math.round(width * picture.height / picture.width) });
    const pen = canvas.getContext('2d');
    pen.imageSmoothingQuality = 'high';
    pen.drawImage(picture, 0, 0, canvas.width, canvas.height);
    return canvas.toDataURL('image/webp', 0.86).split(',')[1];
  }, [from, width]), 'base64'));
  mkdirSync(join(here, '../docs/images'), { recursive: true });
  for (const name of ['lobby', 'rps', 'buzzer', 'quiz', 'closest', 'wheel', 'groups', 'order']) await save(name, read(name), 1180);
  for (const name of ['santa-link', 'santa-phone']) await save(name, read(name), 585);
  const phone = (name, style) => `<img class="phone" src="${read(name)}" style="${style}">`;
  const look = `<style>body{margin:0;overflow:hidden;background:transparent}img{display:block}.phone{width:292px;border:11px solid #33184a;border-radius:46px;box-shadow:0 12px 0 rgba(51,24,74,.25)}
    .desk{width:1120px;border:12px solid #33184a;border-radius:30px;box-shadow:0 14px 0 rgba(51,24,74,.25)}.box{position:relative;border-radius:36px;overflow:hidden;background:linear-gradient(#4fbdf0,#d3f2ff 75%,#7ccf6b 75%,#4da548)}</style>`;
  const draw = async (name, width, height, inside) => {
    await page.setViewportSize({ width, height });
    await page.setContent(`${look}<div class="box" style="width:${width}px;height:${height}px">${inside}</div>`);
    await wait(400);
    await save(name, `data:image/png;base64,${(await page.screenshot({ omitBackground: true })).toString('base64')}`, width);
  };
  await draw('hero', 1600, 900, `<img class="desk" src="${read('lobby')}" style="position:absolute;left:56px;top:52px">${phone('buzzer-phone', 'position:absolute;right:52px;top:215px;transform:rotate(4deg)')}${phone('quiz-phone', 'position:absolute;right:318px;top:268px;transform:rotate(-4deg)')}`);
  await draw('phones', 1600, 760, ['rps-phone', 'quiz-right', 'wheel-phone', 'groups-phone', 'santa-phone'].map((name, i) => phone(name, `position:absolute;left:${34 + i * 310}px;top:${i % 2 ? 78 : 44}px;transform:rotate(${i % 2 ? 1.6 : -1.6}deg)`)).join(''));
}

console.log(problems.length ? '\nProblems:\n' + problems.join('\n') : 'No problems.');
await browser.close();
server.kill();
await new Promise((r) => server.once('exit', r));
rmSync(work, { recursive: true });
process.exit(problems.length ? 1 : 0);
