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
const FINE = /status of 40[34]|downloadable font|preloaded with link preload|Refused to apply a stylesheet|willReadFrequently/;
let visitors = 0;
const opened = {}; // The pages of each game. They are closed after it: too many at once are too much for the sound of a computer.

function wait(ms) { return new Promise((r) => setTimeout(r, ms)); }

async function open(label, name, size) {
  // Each comes from an address of their own, as on the internet.
  const context = await browser.newContext({ viewport: size, deviceScaleFactor: pictures ? 2 : 1, hasTouch: size === PHONE, isMobile: phones && engine !== 'firefox', extraHTTPHeaders: { 'X-Forwarded-For': `10.0.0.${++visitors}` } });
  await context.addInitScript((me) => { if (!localStorage.getItem('fair:me')) localStorage.setItem('fair:me', JSON.stringify(me)); }, { avatar: ANIMALS[name] });
  await context.addInitScript(() => { // hold(true) stops the time of a page and what it hears, so a picture isn't too late.
    const Real = WebSocket, real = Date.now, heard = [];
    let still = 0;
    window.WebSocket = class extends Real {
      set onmessage(what) { super.onmessage = (e) => { if (still && e.data.includes('"t":"state"')) heard.push(() => what(e)); else if (window.slow && e.data.includes('"t":"quick"')) setTimeout(() => what(e), window.slow); else what(e); }; }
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
  (opened[label] ||= []).push(context);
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
    && !e.closest('.ferris, .prizewheel, .snow, .rope, .hill > svg, .awning, .shaking, .knob, .switch input, option'));
  for (const e of scope.querySelectorAll('*')) if (e.getClientRects().length && !e.offsetWidth && e.offsetHeight && e.textContent.trim()) wrong.push(`no width: ${name(e)}`);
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
    for (const n of text ? e.childNodes : []) for (const { 0: word, index } of n.nodeType === 3 ? n.textContent.matchAll(/[\p{L}\d']{2,}/gu) : []) { // A longer name may need two lines, but not a short word.
      if (word.length > 10) continue;
      const part = document.createRange();
      part.setStart(n, index);
      part.setEnd(n, index + word.length);
      const tops = [...part.getClientRects()].map((r) => r.top);
      if (Math.max(...tops) - Math.min(...tops) > 8) wrong.push(`broken word: ${word} in ${name(e)}`);
    }
    if (text && at.height > 70 && at.height > at.width * 3) wrong.push(`squeezed: ${name(e)} ${Math.round(at.width)} x ${Math.round(at.height)}`);
    if (text && parseFloat(getComputedStyle(e).fontSize) < 11.5) wrong.push(`tiny text: ${name(e)}`);
    if (e.matches('button, a.btn, input, select, textarea') && (at.height < 38 || at.width < 38) && !e.matches('input[type=radio]')) wrong.push(`hard to hit: ${name(e)} ${Math.round(at.width)} x ${Math.round(at.height)}`);
  }
  const taps = seen.filter((e) => e.matches('.btn, .chip, .close, .stepper button, .judge button, .answer, .weapon, .picker, input, textarea, .someone') && !e.closest('.bar, .withcard .caller')); // Those two stay on top while the page moves below them.
  taps.forEach((a, i) => taps.slice(i + 1).forEach((b) => {
    if (a.contains(b) || b.contains(a)) return;
    const p = box(a), q = box(b);
    if (Math.min(p.right, q.right) - Math.max(p.left, q.left) > 2 && Math.min(p.bottom, q.bottom) - Math.max(p.top, q.top) > 2) wrong.push(`on top of each other: ${name(a)} and ${name(b)}`);
  }));
  for (const one of scope.querySelectorAll('.booth:not(:hover)')) {
    if (['.wares', '.awning', '.wares img:nth-child(2)'].some((part) => Math.abs(middle(one.querySelector(part)) - middle(one)) > 0.6)) wrong.push(`not in the middle of the booth: ${one.dataset.game}`);
  }
  for (const e of scope.querySelectorAll('.huge.word')) { // The longest secret word.
    const before = e.firstChild.data, line = (word) => { e.firstChild.data = word; return box(e).height; };
    if (line('photographer') > line('a') + 1) wrong.push("the longest word doesn't fit into a line");
    e.firstChild.data = before;
  }
  for (const e of scope.querySelectorAll('.spyteam b:not(.count), .team h2')) { // The longest names of teams. Some systems draw letters a little wider.
    e.style.letterSpacing = '.06em';
    const before = e.firstChild.data, line = (word) => { e.firstChild.data = word; return box(e).height; };
    for (const word of ['Watermelons', 'Suspicious', 'Strawberries']) if (line(word) > line('a') + 1) wrong.push(`${word} doesn't fit into a line`);
    e.firstChild.data = before;
    e.style.letterSpacing = '';
  }
  for (const e of scope.querySelectorAll('b.code')) { // Codes are random, so this takes the widest one that there can be.
    const before = [e.firstChild.data, e.style.getPropertyValue('--em')];
    e.firstChild.data = 'WWWWW';
    e.style.setProperty('--em', '5.50');
    if (e.scrollWidth > e.parentElement.clientWidth || box(e).right > box(e.parentElement).right + 1 || e.getClientRects().length > 1) wrong.push(`the widest code doesn't fit: ${e.scrollWidth} in ${e.parentElement.clientWidth}`);
    e.firstChild.data = before[0];
    e.style.setProperty('--em', before[1]);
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
    // A fast computer only has short times. The pages need room for the longest ones, too.
    const texts = document.createTreeWalker(document.getElementById('app'), NodeFilter.SHOW_TEXT);
    window.before = [];
    while (texts.nextNode()) if (/^(after )?\+?\d+\.\d{3} s$/.test(texts.currentNode.data)) { window.before.push([texts.currentNode, texts.currentNode.data]); texts.currentNode.data = texts.currentNode.data.replace(/\d+\.\d{3}/, '299.999'); }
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
  await page.evaluate(() => window.before.forEach(([text, was]) => { text.data = was; }));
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
    await page.locator('input:focus').waitFor(); // The page puts the cursor there. Otherwise, it can do so while we type somewhere else.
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

// teamsOf makes teams in Group Mixer, and goes on to a game.
async function teamsOf(host, size, game, there) {
  if (there) await btn(host, 'To the Group Mixer').click(); else await booth(host, 'Group Mixer');
  await host.getByLabel('People in a group').getByText(String(size), { exact: true }).waitFor();
  await btn(host, 'Mix them up!').click();
  await btn(host, game).click();
}

// nobody ends a team game in which no team had a point.
async function nobody(host, start, skip, finish) {
  if (!await btn(host, start).count()) await btn(host, 'Start over').click();
  await btn(host, start).click();
  await btn(host, skip).click();
  await btn(host, finish).click();
  await host.getByText('Nobody got a point').waitFor();
  await host.reload();
  await host.getByText('Nobody got a point').waitFor();
}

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

  async guides() {
    const page = await open('guides', ANA, DESK), phone = await open('guides', BEN, PHONE);
    await Promise.all([page.goto(URL), phone.goto(URL + '/guide')]);
    await phone.getByRole('heading', { name: 'How to play' }).waitFor();
    await shot(phone, 'guides-phone');
    const links = await phone.locator('.guidelink').evaluateAll((all) => all.map((a) => [a.getAttribute('href'), a.textContent]));
    if (await page.locator('a.booth').count() !== links.length || links.length < 23) problems.push(`${links.length} guides for ${await page.locator('a.booth').count()} booths`);
    for (const [href, name] of links) { // All of them, each on a page of its own.
      await phone.goto(URL + href);
      await phone.getByRole('heading', { name, exact: true }).waitFor();
      if (await phone.locator('.howto li').count() < 3) problems.push(`${href} has no steps`);
      if ((await phone.locator('.guide').textContent()).includes('*')) problems.push(`${href} has stars that aren't text`);
      await phone.waitForLoadState('networkidle');
      await shot(phone, 'guide-' + href.split('/').pop() + '-phone');
    }
    await page.locator('a.booth', { hasText: 'Word Spies' }).click();
    await page.getByRole('heading', { name: 'Word Spies' }).waitFor();
    if (!page.url().endsWith('/guide/word-spies') || !(await page.title()).includes('Word Spies')) problems.push('the guide has a wrong address or title');
    await wait(400);
    await shot(page, 'guide');
    await page.getByRole('link', { name: 'All guides' }).click();
    await shot(page, 'guides');
    await page.goBack();
    await page.getByRole('heading', { name: 'Word Spies' }).waitFor();
    await page.goto(URL + '/guide/nothing');
    await page.getByRole('heading', { name: 'How to play' }).waitFor();

    const [host, ben] = await room('guides', 1); // And in a game, without leaving it.
    await btn(ben, 'How to play the games').click();
    await ben.getByRole('button', { name: 'Bingo' }).click();
    await ben.getByRole('heading', { name: 'How to play Bingo' }).waitFor();
    await shot(ben, 'guide-window-phone', false);
    await btn(ben, 'Close').click();
    await booth(host, "Who's Most Likely");
    await ben.locator('button.help').click();
    await ben.getByText('Nobody sees who you voted for').waitFor();
    await btn(ben, 'All guides').click();
    await ben.getByRole('button', { name: 'Doodle Race' }).waitFor();
    await btn(ben, 'Close').click();
    await host.locator('button.help').click();
    await wait(300);
    await shot(host, 'guide-window', false);
  },

  async lobby() {
    const [host, ben, chloe] = await room('lobby', 6, 'sesame');
    await host.getByText('6 guests').waitFor();
    await wait(700);
    await shot(host, 'lobby');
    const games = (await host.evaluate(() => fetch('/js/app.js').then((r) => r.text()))).match(/const GAMES = \{[^]*?\n\};/)[0].split('\n').slice(1, -1); // Each in one line.
    if (await host.locator('button.booth').count() !== games.length) problems.push(`${await host.locator('button.booth').count()} booths in the rows instead of ${games.length}`);
    await shot(ben, 'lobby-phone');
    await btn(host, 'Maximize for a big screen').click();
    await host.locator('.poster').waitFor();
    await wait(500);
    await shot(host, 'poster', false);
    if (await host.evaluate(() => { const d = document.querySelector('.poster'); return d.scrollHeight - d.clientHeight; }) > 1) problems.push('the poster is higher than the page');
    if (!phones && !pictures) for (const [width, height] of [[1280, 720], [1920, 1080], [3840, 2160], [1080, 1920], [1024, 768]]) { // Projectors and big displays.
      await host.setViewportSize({ width, height });
      await wait(150);
      for (const wrong of await host.evaluate(look)) problems.push(`poster, ${width} x ${height}: ${wrong}`);
      const share = await host.evaluate(() => { const b = document.querySelector('.poster .qr').getBoundingClientRect(), d = document.querySelector('.poster'); return [b.width / Math.min(innerWidth, innerHeight), d.scrollHeight - d.clientHeight]; });
      if (share[0] < 0.65 || share[1] > 1) problems.push(`poster, ${width} x ${height}: the QR code has ${Math.round(share[0] * 100)}% of the page, and ${share[1]} pixels are out of sight`);
      await host.screenshot({ path: join(shots, `poster-${width}.png`) });
    }
    await host.setViewportSize(DESK);
    await host.keyboard.press('Escape');
    await host.locator('.poster').waitFor({ state: 'detached' });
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
    await ben.getByRole('button', { name: /^Room/ }).click();
    await ben.locator('dialog .qr').waitFor();
    if (await btn(ben, 'Maximize for a big screen').count()) problems.push('a guest can maximize the invitation');
    await ben.keyboard.press('Escape');
    await btn(ben, 'More').click();
    await wait(300);
    await shot(ben, 'more-phone', false);
    await ben.keyboard.press('Escape');
    if (!pictures && engine === 'chromium') { // The others don't let a test read what was copied.
      await chloe.context().grantPermissions(['clipboard-read', 'clipboard-write']);
      await btn(chloe, 'More').click();
      await btn(chloe, 'Copy my private link').click();
      const other = await open('lobby', 'Gus', PHONE);
      const link = await chloe.evaluate(() => navigator.clipboard.readText());
      await other.goto(link);
      await other.getByText(`You're in, ${CHLOE}!`).waitFor();
      if (other.url().includes('#')) problems.push('the private link stays in the address');
      // Ben is in the room already. The link asks first, and he says no, so he has to be himself after the reload below.
      let asked = '';
      ben.removeAllListeners('dialog');
      ben.once('dialog', (dialog) => { asked = dialog.message(); dialog.dismiss(); });
      await ben.goto(link);
      await wait(300);
      ben.on('dialog', (dialog) => dialog.accept());
      if (!asked.includes('for another person')) problems.push('a private link takes the place of somebody without asking');
      if (ben.url().includes('#')) problems.push('a refused private link stays in the address');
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
    await btn(host, 'Any two').click();
    await host.locator('.picker[aria-pressed="true"]').nth(1).waitFor();
    for (const picker of await host.locator('.picker').all()) if (await picker.getAttribute('aria-pressed') === 'true') await picker.click();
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
    await host.getByText("I'm playing too").click();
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
    await host.locator('.champion', { hasText: CHLOE }).getByText('was closest!').waitFor();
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
    await text.fill((pictures ? '' : '(60) ') + await text.inputValue() + '\n\n(8) True?\n- No\n* Yes'); // Slow machines need more time for all the pictures.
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

  async poll() {
    const [host, ...g] = await room('poll', 4);
    await booth(host, 'Quick Poll');
    await g[0].getByText('Your opinion, please!').waitFor();
    await shot(g[0], 'poll-wait-phone');
    await host.getByLabel('Your question').fill('What do we eat on Friday?');
    for (const [i, text] of ['Pizza', 'Sushi', 'Something nobody has ever heard of before'].entries()) await host.getByLabel(`Choice ${i + 1}`, { exact: true }).fill(text);
    await host.getByLabel('Choices that each person can take').getByLabel('More').click();
    await host.getByLabel('Extra choices that guests may add').getByLabel('More').click();
    await host.getByRole('radio', { name: 'The whole room' }).click();
    if (await host.getByLabel('Minutes to vote').inputValue() !== '5') problems.push('the poll has other minutes than 5');
    await shot(host, 'poll-setup');
    await btn(host, 'Ask everybody').click();
    await g[0].getByText('Take up to 2 more').waitFor();
    await g[0].getByText('5:00').or(g[0].getByText(/4:5\d/)).waitFor();
    await g[0].getByLabel('Another choice').fill('Tacos');
    await btn(g[0], 'Add it').click();
    await g[1].getByRole('button', { name: 'Tacos' }).waitFor();
    for (const page of g) await page.getByLabel('Another choice').waitFor({ state: 'detached' }); // One for the whole room.
    for (const [page, picks] of [[g[0], ['Tacos', 'Pizza']], [g[1], ['Tacos']], [g[2], ['Sushi', 'Tacos']]]) for (const one of picks) {
      await page.getByRole('button', { name: one }).click();
      await page.getByRole('button', { name: one, pressed: true }).waitFor();
    }
    await g[0].getByText("That's all 2").waitFor();
    await host.getByText('3 people have voted').waitFor();
    await shot(host, 'poll-open');
    await shot(g[0], 'poll-phone');
    await btn(host, 'Close the poll now').click();
    await g[0].getByText('3 people voted, with up to 2 choices each.').waitFor();
    await wait(1400);
    if (!/Tacos\s*3/.test(await host.locator('.bars li').first().innerText())) problems.push('the poll counts wrong');
    await shot(host, 'poll');
    await shot(g[0], 'poll-result-phone');
    await btn(host, 'Start over').click();
    if (await host.getByLabel('Choice 2', { exact: true }).inputValue() !== 'Sushi') problems.push('the poll forgets its choices');
    await host.getByLabel('Extra choices that guests may add').getByLabel('Less').click();
    await host.getByLabel('Choices that each person can take').getByLabel('Less').click();
    await btn(host, 'Ask everybody').click();
    for (const page of g) await page.getByRole('button', { name: 'Sushi' }).click();
    await host.getByText('4 people voted.').waitFor(); // Nobody can add anything, so it ends when all are done.
  },

  async sides() {
    const [host, ...g] = await room('sides', 5);
    await booth(host, 'This or That');
    await g[0].getByText('This or that?').waitFor();
    await host.getByLabel('This').fill('Pizza');
    await host.getByLabel('or that').fill('Tacos');
    await shot(host, 'sides-setup');
    await btn(host, 'Choose your side!').click();
    await g[0].getByText('Tap your side!').waitFor();
    await shot(g[0], 'sides-start-phone');
    for (const [i, side] of ['Pizza', 'Tacos', 'Tacos', 'Pizza', 'Tacos'].entries()) await btn(g[i], side).click();
    await btn(g[0], 'Tacos').click(); // Changes sides.
    await host.getByText('5 people have a side.').waitFor();
    await wait(700);
    await shot(host, 'sides');
    await shot(g[0], 'sides-phone');
    await btn(host, 'Stop! Nobody moves').click();
    await g[0].getByText('Tacos!').waitFor();
    await g[0].getByText('80%').waitFor();
    await wait(700);
    await shot(host, 'sides-done');
    await shot(g[0], 'sides-done-phone');
    await btn(host, 'Next pair').click();
    await btn(host, 'Another pair').click();
    await host.getByText('Time limit').click();
    await host.getByLabel('This', { exact: true }).fill('Speak every language'); // The longest words.
    await host.getByLabel('or that').fill('Play every instrument');
    await host.getByLabel('Seconds to choose').fill('5');
    await shot(host, 'sides-limit');
    await btn(host, 'Choose your side!').click();
    await g[0].locator('.timer').waitFor();
    await g[0].locator('.sideBtn').first().click();
    await shot(g[0], 'sides-limit-phone');
    await g[0].locator('.field.done').waitFor(); // Nobody has to stop it.
    await btn(host, 'Next pair').click();
    if (await host.getByLabel('Seconds to choose').inputValue() !== '5') problems.push('This or That forgets the time limit');
  },

  async likely() {
    const [host, ...g] = await room('likely', 4);
    await booth(host, "Who's Most Likely");
    await shot(g[0], 'likely-wait-phone');
    await btn(host, 'Another idea').click();
    await host.getByLabel("Who's most likely to…").fill('befriend a ghost');
    await shot(host, 'likely-setup');
    await btn(host, 'Ask everybody').click();
    await g[0].getByText("Who's most likely to befriend a ghost?").waitFor();
    await g[0].locator('.picker').nth(1).click();
    await g[0].getByText('Your secret is safe.').waitFor();
    await wait(500);
    await shot(g[0], 'likely-phone');
    await shot(host, 'likely-open');
    await g[1].locator('.picker').nth(1).click();
    await g[2].locator('.picker').nth(0).click();
    await g[3].locator('.picker').nth(1).click(); // The last one, so it ends.
    await g[1].getByText("It's you!").waitFor();
    await wait(2200);
    await shot(host, 'likely');
    await shot(g[1], 'likely-you-phone');
    await btn(host, 'Next question').click(); // And now with two winners.
    await btn(host, 'Ask everybody').click();
    for (const [i, page] of g.entries()) { await page.locator('.picker').nth(i % 2).click(); if (i < 3) await page.getByText('Your secret is safe.').waitFor(); }
    await host.locator('.several').waitFor();
    await wait(2000); // They bounce at first, and some computers are slow.
    await shot(host, 'likely-two');
    await btn(host, 'Next question').click(); // A host who plays is waited for, but only until the time is over.
    await host.getByText("I'm playing too").click();
    await host.getByText('Time limit').click();
    await host.getByLabel('Seconds to vote').fill('7');
    await shot(host, 'likely-limit');
    await btn(host, 'Ask everybody').click();
    await Promise.all(g.map((page) => page.locator('.picker').nth(0).click()));
    await host.getByText('4 votes so far').waitFor();
    await wait(600);
    await shot(g[0], 'likely-limit-phone');
    if (!await host.locator('.timer').count()) problems.push("Who's Most Likely doesn't wait for a host who plays");
    await host.getByText("It's you!").waitFor();
  },

  async lies() {
    const [host, ...g] = await room('lies', 3);
    await booth(host, 'Two Truths');
    const names = [BEN, CHLOE, DONG], lies = ['I once shook hands with a penguin.', 'I can whistle with my nose.', 'I have a twin.'];
    for (const [i, page] of g.entries()) {
      await page.getByLabel('Something true').fill(['I have been on TV.', 'I can juggle five lemons.', 'My first pet was a snail called Turbo, and it lived in the kitchen for years.'][i]);
      await page.getByLabel('Something else that is true').fill('I have never seen the sea.');
      await page.getByLabel('A lie').fill(lies[i]);
      if (!i) await shot(page, 'lies-write-phone');
      if (i < 2) await btn(page, "I'm ready").click();
    }
    await g[0].getByText("You're ready!").waitFor();
    await host.getByText('2 of 3 players are ready').waitFor();
    await host.getByLabel('Seconds to guess').fill('100');
    await shot(host, 'lies-start');
    await shot(g[0], 'lies-ready-phone');
    await btn(host, 'Start with somebody').click();
    await host.getByText('Which one is a lie').waitFor();
    for (let turn = 0; turn < 2; turn++) {
      const title = await host.locator('.speaker h2').textContent();
      const who = names.findIndex((name) => title.includes(name)), others = [0, 1, 2].filter((i) => i !== who);
      if (!turn) { await shot(g[others[0]], 'lies-phone'); await shot(g[who], 'lies-mine-phone'); }
      await g[others[0]].getByRole('button', { name: lies[who] }).click();
      await g[others[0]].getByText('You can still change your mind.').waitFor();
      await g[others[1]].getByRole('button', { name: 'I have never seen the sea.' }).click();
      await g[others[0]].getByText('You found the lie! +1').waitFor();
      await g[others[1]].getByText('Fooled! That one is true.').waitFor();
      await g[who].getByText('You fooled 1 person! +1').waitFor();
      await wait(1200);
      await g[who].getByText('That was you!').waitFor();
      if (!turn) { await shot(host, 'lies'); await shot(g[others[0]], 'lies-found-phone'); await btn(host, 'Next person').click(); await host.getByText('Which one is a lie').waitFor(); }
    }
    await shot(g[2], 'lies-late-phone'); // Can still write now.
    await btn(host, 'And the winner is…').click();
    await g[0].locator('.podium').waitFor();
    await wait(1500);
    await shot(host, 'lies-podium');
    await btn(host, 'Keep playing').click();
    await btn(host, 'Start over').click();
    await host.getByText('0 of 3 players are ready').waitFor();
  },

  async odd() {
    const [host, ...g] = await room('odd', 4);
    await booth(host, 'Odd One Out');
    const names = [BEN, CHLOE, DONG, NAMES[4]];
    await shot(host, 'odd-setup');
    await shot(g[0], 'odd-wait-phone');
    await btn(host, 'Hand out the words').click();
    await Promise.all(g.map((page) => page.locator('.secretcard').waitFor()));
    const odd = (await Promise.all(g.map((page) => page.getByText("You're the odd one out!").count()))).indexOf(1);
    const words = await Promise.all(g.map((page, i) => i === odd ? '' : page.locator('.secretcard .huge').textContent()));
    if (odd < 0 || new Set(words.filter(Boolean)).size !== 1) problems.push('the secret words are wrong: ' + words);
    if ((await host.content()).includes(`>${words.find(Boolean)}<`)) problems.push('the host can see the secret word');
    for (const hint of ['Crunchy', 'Incomprehensibilities', 'Saturday']) {
      const title = host.locator('.speaker h2');
      const before = await title.textContent(), turn = names.findIndex((name) => before === `It's ${name}'s turn`);
      await g[turn].getByLabel('Your turn! One word, please').fill(hint);
      if (hint === 'Saturday') { await shot(g[turn], 'odd-turn-phone'); await shot(g[odd], 'odd-phone'); await shot(host, 'odd-hints'); }
      await btn(g[turn], 'Say it').click();
      await host.getByText(hint).waitFor();
    }
    await host.getByRole('button', { name: /^Skip/ }).click();
    await g[0].getByText('Who is the odd one out?').waitFor();
    await shot(g[0], 'odd-vote-phone');
    for (const [i, page] of g.entries()) await page.getByRole('button', { name: names[i === odd ? (odd + 1) % 4 : odd] }).last().click();
    await host.getByText('Caught!').waitFor();
    await wait(2200);
    await shot(host, 'odd');
    await shot(g[odd], 'odd-caught-phone');
    await btn(host, 'Next round').click();
    await g[0].locator('.secretcard').waitFor();
    if (await g[0].locator('.timer').count()) problems.push('Odd One Out has a time limit that nobody wanted');
    await btn(host, 'Start over').click();
    await host.getByText('Time limit').click();
    await host.getByLabel('Seconds for each word').fill('5');
    await shot(host, 'odd-limit');
    await btn(host, 'Hand out the words').click();
    await Promise.all([host, ...g].map((page) => page.locator('.timer').waitFor()));
    await shot(host, 'odd-limit-hints');
    await Promise.all(g.map(async (page) => { if (await page.getByLabel('Your turn! One word, please').count()) await shot(page, 'odd-limit-phone'); }));
    await host.getByText('said nothing').first().waitFor(); // Nobody has to skip anybody.
    for (let i = 1; i < 4; i++) await host.getByRole('button', { name: /^Skip/ }).click();
    await g[0].getByText('Who is the odd one out?').waitFor();
    await host.getByText('And nobody noticed!').waitFor();
    await btn(host, 'Next round').click();
    await g[0].locator('.timer').waitFor(); // The limit stays.
  },

  async hints() {
    const [host, ...g] = await room('hints', 4);
    const names = [BEN, CHLOE, DONG, NAMES[4]];
    await booth(host, 'One Hint Each');
    await g[0].getByText('One word, many hints').waitFor();
    await btn(host, 'Choose who guesses').waitFor();
    await shot(host, 'hints-setup');
    await shot(g[0], 'hints-wait-phone');
    const roles = async () => {
      await host.getByText('has to guess').first().waitFor();
      const who = names.indexOf((await host.locator('.speaker h2').textContent()).replace(' has to guess', ''));
      await g[who].getByText('You guess!').waitFor();
      return [g[who], g.filter((_, i) => i !== who)];
    };
    await btn(host, 'Choose who guesses').click();
    let [guesser, writers] = await roles();
    await Promise.all(writers.map((page) => page.locator('.secretcard').waitFor()));
    const word = await writers[0].locator('.huge.word').textContent();
    for (const page of [host, guesser]) if ((await page.content()).includes(`>${word}<`)) problems.push('somebody can see the secret word who should not');
    await shot(writers[0], 'hints-write-phone');
    await shot(guesser, 'hints-guesser-phone');
    for (const [i, hint] of ['Zigzag', 'zigzags', 'Incomprehensibilities'].entries()) {
      await writers[i].getByLabel('One word as a hint').fill(hint);
      if (i === 2) { await shot(writers[0], 'hints-sent-phone'); await shot(host, 'hints-write'); }
      await btn(writers[i], 'Send it').click();
      if (i < 2) await writers[i].getByText('Your hint:').waitFor();
    }
    await guesser.getByText('Incomprehensibilities').waitFor();
    if (/zigzag/i.test(await guesser.content() + await host.content())) problems.push('the hints that are the same can be seen');
    await writers[0].getByText('zigzags').waitFor();
    await shot(guesser, 'hints-guess-phone');
    await shot(writers[0], 'hints-thinking-phone');
    await shot(host, 'hints-guess');
    await guesser.getByLabel('What is the word?').fill('Something else');
    await btn(guesser, "That's it!").click();
    await host.getByText('Not quite!').waitFor();
    await wait(500);
    await shot(host, 'hints-wrong');
    await btn(host, 'Close enough, it counts').click();
    await guesser.getByText('Right!').waitFor();
    await wait(2200);
    await shot(host, 'hints');
    await shot(guesser, 'hints-right-phone');
    await btn(host, 'Next word').click();
    [guesser, writers] = await roles();
    await writers[0].getByLabel('One word as a hint').fill('Lonely');
    await btn(writers[0], 'Send it').click();
    await host.getByText('1 of 3 hints is here').waitFor();
    await btn(host, 'Go on without the rest').click();
    await btn(guesser, 'No idea').click();
    await host.getByText('no idea').waitFor();
    await btn(host, 'Finish').click();
    await host.getByText('1 of 2').waitFor();
    await wait(2500);
    await shot(host, 'hints-over');
    await shot(g[0], 'hints-over-phone');
    await btn(host, 'Start over').click();
    await host.getByText('Time limit').click();
    await host.getByLabel('Seconds for the hints').fill('5');
    await shot(host, 'hints-limit');
    await btn(host, 'Choose who guesses').click();
    await g[0].locator('.timer').waitFor();
    await shot(g[0], 'hints-limit-phone');
    await host.getByText('There are no hints').waitFor(); // Nobody has to go on.
    await host.getByText('has no idea').waitFor();
  },

  async teams() {
    const [host, ...g] = await room('teams', 6);
    await booth(host, 'Group Mixer');
    await btn(host, 'Mix them up!').click();
    await host.getByText('These are your teams').waitFor();
    const names = await host.locator('.group h2').allTextContents();
    await btn(host, 'Change the scores').click();
    for (const n of ['1', '2']) { await host.getByLabel(`Points of the ${names[2]}`).getByLabel('More').click(); await host.getByLabel(`Points of the ${names[2]}`).getByText(n, { exact: true }).waitFor(); }
    await wait(1100);
    await shot(host, 'teams-change');
    await btn(host, 'Done').click();
    await host.getByRole('heading', { name: 'Team scores' }).waitFor();
    await shot(host, 'teams-mixer');
    await shot(g[0], 'teams-mixer-phone');
    await btn(host, 'Tug of War').click();
    await host.getByRole('radio', { name: 'Two of your teams' }).waitFor();
    await host.locator('.picker').nth(2).click();
    await host.locator('.picker').nth(2).and(host.locator('[aria-pressed="true"]')).waitFor();
    await host.getByLabel('Seconds to pull').fill('5');
    await shot(host, 'teams-tug-setup');
    await shot(g[0], 'teams-tug-phone');
    const pullers = [];
    for (const page of g) if (await page.getByText('You pull for the').count()) pullers.push(page);
    if (pullers.length !== 4) problems.push(`${pullers.length} people pull instead of 4`);
    const team = await pullers[0].locator('.lead b').textContent();
    await btn(host, 'Grab the rope!').click();
    await btn(pullers[0], 'Pull!').waitFor();
    for (let i = 0; i < 10; i++) { await pullers[0].locator('.buzzer').dispatchEvent('pointerdown'); await wait(40); }
    await host.getByText(`The ${team} win!`).waitFor();
    const points = team === names[2] ? '3' : '1';
    await host.locator('.teamscores li', { hasText: team }).getByText(points, { exact: true }).last().waitFor();
    await wait(700);
    await shot(host, 'teams-tug-won');
    await shot(pullers[0], 'teams-tug-won-phone');
    await host.getByRole('radio', { name: 'Everybody, in two new teams' }).click();
    await btn(host, 'Mix the teams').waitFor();
    await shot(host, 'teams-tug-own');
    await btn(host, 'All booths').click();
    await host.getByRole('heading', { name: 'Team scores' }).waitFor();
    await g[0].getByRole('heading', { name: 'Team scores' }).waitFor();
    await shot(host, 'teams-lobby');
    await shot(g[0], 'teams-lobby-phone');
    await btn(host, 'See your teams').click();
    await btn(host, 'Mix again').click();
    await host.getByRole('heading', { name: 'Team scores' }).waitFor({ state: 'detached' });
  },

  async three() {
    const [host, ...g] = await room('three', 4);
    await booth(host, 'Three Rounds');
    await g[0].getByText('Write 3 words').waitFor();
    await shot(host, 'three-start');
    await shot(g[0], 'three-write-phone');
    await host.getByLabel('Words from each of you').getByLabel('Less').click();
    await g[0].getByText('Write 2 words').waitFor();
    const LISTS = [['Banana', 'Ferris wheel'], ['bananas', 'photographer'], ['Incomprehensibilities', 'The day after tomorrow in the afternoon'], ['Moon', 'Dinosaur']];
    for (const [i, page] of g.entries()) {
      await page.getByLabel('Word 1').fill(LISTS[i][0]);
      await page.getByLabel('Word 2').fill(LISTS[i][1]);
      await btn(page, "I'm ready").click();
      await page.getByText("You're ready!").waitFor();
    }
    await shot(g[0], 'three-written-phone');
    await btn(host, 'To the Group Mixer').click();
    await btn(host, 'Mix them up!').click();
    await btn(host, 'Three Rounds').click();
    await host.getByText('2 teams are ready to play.').waitFor();
    await host.getByLabel('Seconds for a turn').fill('20');
    await shot(host, 'three-setup');
    await btn(host, 'Start the first round').click();
    const names = [BEN, CHLOE, DONG, NAMES[4]];
    const speaker = async () => { // All pages have to agree on who it is. They don't all hear of it at the same moment.
      for (let i = 0; i < 100; i++, await wait(50)) {
        const turns = await Promise.all(g.map((page) => page.getByText("It's your turn!").count())), who = turns.indexOf(1);
        if (turns.filter(Boolean).length === 1 && await host.getByText(`${names[who]} is next`, { exact: true }).count()) return g[who];
      }
      throw new Error('nobody, or more than one, has a turn');
    };
    let one = await speaker();
    await shot(host, 'three-ready');
    await shot(one, 'three-ready-phone');
    await btn(host, 'Somebody else from this team').click();
    await one.getByText('is next').waitFor();
    one = await speaker();
    await btn(one, 'Show me the first word').click();
    await one.locator('.secretcard').waitFor();
    const word = () => one.locator('.huge.word').textContent();
    const next = async (button) => { const before = await word(); await btn(one, button).click(); await one.waitForFunction((was) => document.querySelector('.huge.word')?.textContent !== was, before); return before; };
    const first = await word();
    for (const page of [host, ...g]) if (page !== one && (await page.content()).includes(`>${first}<`)) problems.push('somebody can see the word who should not');
    await shot(host, 'three-play');
    await shot(one, 'three-word-phone');
    await shot(g.find((page) => page !== one), 'three-guess-phone');
    await next('Skip');
    await next('They got it!');
    const wrong = await next('They got it!');
    await host.getByText('2 words in this turn, and 5 left').waitFor();
    await btn(host, 'Stop this turn').click();
    await host.getByText('2 words for the').waitFor();
    await btn(host, `${wrong} counts`).click();
    await host.getByText('1 word for the').waitFor();
    await shot(host, 'three-turn');
    await shot(g[0], 'three-turn-phone');
    for (const last of ['On to round 2', 'On to round 3', 'And the winner is…']) {
      const go = last === 'On to round 2' ? 'Next team' : last === 'On to round 3' ? 'On to round 2' : 'On to round 3';
      await btn(host, go).click();
      one = await speaker();
      if (last !== 'On to round 2') await shot(one, `three-${go.at(-1)}-phone`);
      await btn(one, 'Show me the first word').click();
      await one.locator('.secretcard').waitFor();
      while (await one.locator('.huge.word').count()) {
        if (await btn(one, 'Skip').isDisabled()) { await btn(one, 'They got it!').click(); break; }
        await next('They got it!');
      }
      await btn(host, last).waitFor();
    }
    await shot(host, 'three-last');
    await btn(host, 'And the winner is…').click();
    await host.getByText(' win!').waitFor();
    await host.getByRole('heading', { name: 'Team scores' }).waitFor();
    await wait(2500);
    await shot(host, 'three');
    await shot(g[0], 'three-over-phone');
    await btn(host, 'Start over').click();
    await host.getByText('0 of 4 players are ready').waitFor();
    for (const [i, page] of g.entries()) {
      await page.getByLabel('Word 1').fill(LISTS[i][0]);
      await page.getByLabel('Word 2').fill(LISTS[i][1]);
      await btn(page, "I'm ready").click();
      await page.getByText("You're ready!").waitFor();
    }
    await nobody(host, 'Start the first round', 'Skip this team', 'Finish');
  },

  async teamquiz() {
    const [host, ...g] = await room('teamquiz', 4);
    await teamsOf(host, 2, 'Quiz Show');
    await host.getByText('A team gets the average of its people').waitFor();
    await host.getByLabel('Question 1', { exact: true }).fill('How many hearts does an octopus have?');
    for (const [i, choice] of ['One', 'Three'].entries()) await host.getByLabel(`Choice ${i + 1}`).fill(choice);
    await host.getByRole('radio').nth(3).click(); // The first two are for who plays.
    await shot(host, 'teamquiz-editor');
    await btn(host, 'Start the quiz').click();
    await btn(g[0], 'Three').waitFor();
    await btn(g[0], 'Three').click();
    for (const page of g.slice(1)) await btn(page, 'One').click();
    await g[0].getByText('Right! +').waitFor();
    await host.getByRole('heading', { name: 'The teams' }).waitFor();
    await wait(1500);
    await shot(host, 'teamquiz-answer');
    await shot(g[0], 'teamquiz-answer-phone');
    await btn(host, 'And the winner is…').click();
    await host.getByText(' win!').waitFor();
    await host.getByRole('heading', { name: 'Team scores' }).waitFor();
    await wait(1500);
    await shot(host, 'teamquiz-over');
    await shot(g[0], 'teamquiz-over-phone');
  },

  async top() {
    const answers = Object.fromEntries(readFileSync(join(here, '../internal/fair/words_teams.go'), 'utf8').split('\n').filter((line) => /\?\|/.test(line)).map((line) => line.split('|')).map(([q, ...rest]) => [q, rest.map((a) => a.split('/')[0])]));
    const [host, ...g] = await room('top', 4);
    await booth(host, 'Top Answers');
    await shot(g[0], 'top-wait-phone');
    await teamsOf(host, 2, 'Top Answers', host);
    await host.getByText('2 teams are ready to play.').waitFor();
    await host.getByLabel('Seconds for each answer').fill('60');
    await shot(host, 'top-setup');
    await btn(host, 'Ask the first question').click();
    await host.locator('.question').waitFor();
    const right = answers[await host.locator('.question').textContent()];
    const say = async (text) => { // Somebody from the team whose turn it is.
      let page;
      for (let i = 0; i < 100 && !page; i++, await wait(50)) for (const one of g) if (await one.getByLabel('Talk it over').count()) page = one;
      await page.getByLabel('Talk it over').fill(text);
      await btn(page, "That's our answer").click();
      await host.getByText(text === 'Xylophonist' ? 'is not on the board' : 'is on the board!').waitFor();
      await page.locator('form').waitFor({ state: 'detached' }).catch(() => {});
      return page;
    };
    await wait(400);
    await shot(host, 'top-question');
    const one = await say(right[0]);
    await shot(one, 'top-right-phone');
    await say('Xylophonist');
    await wait(500);
    await shot(host, 'top');
    await shot(one, 'top-turn-phone');
    await say(right[3]);
    await btn(host, 'Show all answers').click();
    await host.getByText(right[5], { exact: true }).waitFor();
    await wait(500);
    await shot(host, 'top-all');
    await shot(g[0], 'top-all-phone');
    await btn(host, 'Next question').click();
    await host.getByText('Question 2').waitFor();
    await btn(host, 'Show all answers').click();
    await btn(host, 'Finish').click();
    await host.getByText(' win!').waitFor();
    await wait(1500);
    await shot(host, 'top-over');
    await shot(one, 'top-over-phone');
    await nobody(host, 'Ask the first question', 'Show all answers', 'Finish');
  },

  async dontsay() {
    const [host, ...g] = await room('dontsay', 4);
    await teamsOf(host, 2, "Don't Say It");
    await g[0].getByText('Watch your words!').waitFor();
    await host.getByLabel('Turns for each team').getByLabel('Less').click();
    await host.getByLabel('Turns for each team').getByLabel('Less').click();
    await shot(host, 'dontsay-setup');
    await btn(host, 'Start with a team').click();
    const turn = async () => { // The speaker, and the one who guesses, and somebody who listens.
      let speaker;
      for (let i = 0; i < 100 && !speaker; i++, await wait(50)) for (const one of g) if (await one.getByText("It's your turn!").count()) speaker = one;
      const guesser = (await Promise.all(g.map(async (page) => [page, await page.getByText('You guess.').count()]))).find(([, n]) => n)[0];
      return [speaker, guesser, g.find((page) => page !== speaker && page !== guesser)];
    };
    let [speaker, guesser, listener] = await turn();
    await shot(host, 'dontsay-ready');
    await shot(listener, 'dontsay-ready-phone');
    await btn(speaker, 'Show me the first card').click();
    await listener.locator('.talkcard').waitFor();
    const word = await speaker.locator('.huge.word').textContent();
    if (word !== await listener.locator('.huge.word').textContent()) problems.push('the other team sees another card');
    for (const page of [host, guesser]) if ((await page.content()).includes(`>${word}<`)) problems.push('somebody can see the card who should not');
    await shot(speaker, 'dontsay-card-phone');
    await shot(listener, 'dontsay-bell-phone');
    await shot(guesser, 'dontsay-guess-phone');
    await btn(speaker, 'They got it!').click();
    await host.getByText('1 word for the').waitFor();
    await speaker.waitForFunction((was) => document.querySelector('.huge.word').textContent !== was, word);
    const second = await speaker.locator('.huge.word').textContent();
    await listener.getByText(second, { exact: true }).waitFor();
    await wait(1100); // Nobody can hear it sooner, so the bell doesn't count before.
    await listener.locator('.bell').click();
    await speaker.waitForFunction((was) => document.querySelector('.huge.word').textContent !== was, second);
    await shot(host, 'dontsay-play');
    await btn(host, 'Stop this turn').click();
    await btn(host, `${second} counts`).waitFor();
    await wait(300);
    await shot(host, 'dontsay');
    await shot(speaker, 'dontsay-turn-phone');
    await btn(host, 'Next team').click();
    await host.getByText('Turn 1 of 1').waitFor();
    [speaker] = await turn();
    await btn(speaker, 'Show me the first card').click();
    await btn(speaker, 'Skip').waitFor();
    await btn(speaker, 'Skip').click();
    await btn(host, 'Stop this turn').click();
    await btn(host, 'And the winner is…').click();
    await host.getByText(' win!').waitFor();
    await wait(1500);
    await shot(host, 'dontsay-over');
    await shot(speaker, 'dontsay-over-phone');
    await nobody(host, 'Start with a team', 'Skip this team', 'Finish');
  },

  async spies() {
    const [host, ...g] = await room('spies', 6);
    await teamsOf(host, 2, 'Word Spies');
    await g[0].getByText('Top secret').waitFor();
    await host.locator('.picker').nth(2).click();
    await host.getByText('Time limit').click();
    await shot(host, 'spies-setup');
    await btn(host, 'Put the words on the table').click();
    await host.locator('.spyboard').waitFor();
    const find = async (what) => { for (let i = 0; i < 100; i++, await wait(50)) for (const one of g) if (await what(one).count()) return one; throw new Error('nobody can do that'); };
    const clue = async (text) => {
      const chief = await find((page) => page.getByLabel('One word that leads your team'));
      await chief.getByLabel('One word that leads your team').fill(text);
      await chief.getByRole('radio', { name: '3', exact: true }).click();
      return chief;
    };
    let chief = await clue('Incomprehensibilities');
    if (await host.locator('.spy.k3, .spy.k0, .spy.k1').count()) problems.push('the big screen shows whose words they are');
    await shot(chief, 'spies-clue-phone');
    await shot(host, 'spies-clue');
    await btn(chief, 'Give this clue').click();
    const guesser = await find((page) => page.getByRole('button', { name: 'Which one?' }));
    const side = (await host.locator('.spyteam.on').getAttribute('class')).includes('n0') ? 0 : 1;
    const words = (kind) => chief.locator(`.spy.k${kind}:not(.open) span`).allTextContents();
    const turn = async (page, word) => { await page.locator('.spy', { hasText: new RegExp(`^${word}$`) }).click(); await btn(page, `Turn over “${word}”`).click(); await host.locator('.spy.open', { hasText: new RegExp(`^${word}$`) }).waitFor(); };
    await guesser.locator('.spy').first().click();
    await shot(guesser, 'spies-guess-phone');
    await guesser.locator('.spy').first().click();
    await turn(guesser, (await words(side))[0]);
    await turn(guesser, (await words(side))[0]);
    await wait(600); // The word hops.
    await shot(host, 'spies');
    await turn(guesser, (await words(2))[0]);
    await find((page) => page.getByLabel('One word that leads your team'));
    chief = await clue('Zigzag');
    await btn(chief, 'Give this clue').click();
    const other = await find((page) => page.getByRole('button', { name: 'Which one?' }));
    await turn(other, (await words(3))[0]);
    await host.getByText('ran into the trap!').waitFor();
    await wait(1500);
    await shot(host, 'spies-over');
    await shot(guesser, 'spies-over-phone');
    await btn(host, 'Play again').click();
    await find((page) => page.getByLabel('One word that leads your team'));
  },

  async race() {
    const [host, ...g] = await room('race', 4);
    await teamsOf(host, 2, 'Doodle Race');
    await g[0].getByText('Sharpen your pencil').waitFor();
    await host.getByLabel('Seconds to draw').fill('120');
    await shot(host, 'race-setup');
    await btn(host, 'Start the race').click();
    await host.getByText('Get ready…').waitFor();
    await shot(host, 'race-count');
    const artists = [], guessers = [];
    for (const page of g) { await page.locator('.canvasside').waitFor(); (await page.getByText('You draw for the').count() ? artists : guessers).push(page); }
    if (artists.length !== 2) problems.push(`${artists.length} people draw instead of 2`);
    await shot(artists[0], 'race-think-phone');
    const word = await artists[0].locator('.wordline').textContent();
    if (word !== await artists[1].locator('.wordline').textContent()) problems.push('the teams have different words');
    for (const page of [host, ...guessers]) if ((await page.content()).includes(`>${word}<`)) problems.push('somebody can see the word who should not');
    const team = async (page) => / for the (.*)$/.exec(await page.locator('.canvasside .progress').textContent())[1];
    if (await team(guessers[0]) !== await team(artists[0])) guessers.reverse();
    for (const page of artists) await page.getByText('No letters, please!').waitFor();
    const line = async (artist, from, to) => {
      await artist.locator('canvas').scrollIntoViewIfNeeded();
      const box = await artist.locator('canvas').boundingBox(), at = ([x, y]) => [box.x + x * box.width, box.y + y * box.height];
      await artist.mouse.move(...at(from));
      await artist.mouse.down();
      for (let i = 1; i <= 12; i++) { await artist.mouse.move(...at([from[0] + (to[0] - from[0]) * i / 12, from[1] + (to[1] - from[1]) * i / 12 + Math.sin(i) * 0.02])); await wait(15); }
      await artist.mouse.up();
    };
    const ink = (canvas) => canvas.evaluate((c) => { const d = c.getContext('2d').getImageData(0, 0, 1000, 750).data; let n = 0; for (let i = 0; i < d.length; i += 4) if (d[i + 3] && (d[i] < 250 || d[i + 1] < 250 || d[i + 2] < 250)) n++; return n; });
    const same = async (what, a, b) => {
      for (let i = 0; i < 30; i++, await wait(100)) { const [one, two] = [await ink(a), await ink(b)]; if (one > 500 && Math.abs(one - two) <= one / 50) return; }
      problems.push(`${what}: ${await ink(a)} and ${await ink(b)} dots`);
    };
    const paint = async (artist, lines) => { for (const [color, from, to] of lines) { await artist.getByRole('radio', { name: color }).click(); await line(artist, from, to); } };
    await paint(artists[0], [['Blue', [0.15, 0.75], [0.85, 0.75]], ['Red', [0.25, 0.5], [0.5, 0.2]], ['Red', [0.5, 0.2], [0.75, 0.5]]]);
    await paint(artists[1], [['Green', [0.2, 0.3], [0.8, 0.3]], ['Purple', [0.2, 0.3], [0.5, 0.8]]]);
    await same('the first team', artists[0].locator('canvas'), guessers[0].locator('canvas'));
    await same('the second team', artists[1].locator('canvas'), guessers[1].locator('canvas'));
    if (await host.locator('canvas').count()) problems.push('the big screen shows drawings too early');
    await guessers[0].getByLabel('Your guess').fill('a grumpy xylophonist'); // Not with a word that they could have to draw.
    await btn(guessers[0], 'Guess').click();
    await artists[0].getByText('a grumpy xylophonist').waitFor();
    await shot(host, 'race-draw');
    await shot(artists[0], 'race-draw-phone');
    await shot(guessers[0], 'race-guess-phone');
    if (/grumpy/.test(await guessers[1].content() + await host.content())) problems.push('the other team sees the guesses');
    await guessers[1].reload(); // The drawing comes back.
    await guessers[1].locator('canvas').waitFor();
    await same('after opening the page again', artists[1].locator('canvas'), guessers[1].locator('canvas'));
    const before = [await ink(artists[0].locator('canvas')), await ink(artists[1].locator('canvas'))], winner = await team(guessers[1]);
    await guessers[1].getByLabel('Your guess').fill(word.toUpperCase());
    await btn(guessers[1], 'Guess').click();
    await host.getByText(`found it for the ${winner}!`).waitFor();
    await host.locator('.gallery canvas').nth(1).waitFor();
    for (const page of [host, artists[0]]) { // Everybody gets both, also the one that they haven't seen before.
      await wait(400);
      const after = [await ink(page.locator('.gallery canvas').nth(0)), await ink(page.locator('.gallery canvas').nth(1))].sort((a, b) => a - b);
      [...before].sort((a, b) => a - b).forEach((n, i) => { if (Math.abs(n - after[i]) > n / 50) problems.push(`the gallery of ${page.label} has ${after} dots instead of ${before}`); });
    }
    await wait(2500);
    await shot(host, 'race');
    await shot(artists[1], 'race-show-phone');
    await btn(host, 'Next word').click();
    await host.getByText('They all draw the same word!').waitFor();
    await btn(host, 'Show the word now').click();
    await host.getByText('Nobody got it.').waitFor();
    await btn(host, 'Finish').click();
    await host.getByText(' win!').waitFor();
    await wait(1500);
    await shot(host, 'race-over');
    await shot(g[0], 'race-over-phone');
    await nobody(host, 'Start the race', 'Show the word now', 'Finish');
  },

  async coin() {
    const [host, ...g] = await room('coin', 6);
    await booth(host, 'Heads or Tails');
    await g[0].getByText('Heads or tails?').waitFor();
    await btn(host, 'Everybody, stand up!').waitFor();
    await shot(host, 'coin-setup');
    await shot(g[0], 'coin-wait-phone');
    await btn(host, 'Everybody, stand up!').click();
    await g[0].getByText("Pick a side, or you're out!").waitFor();
    await shot(g[0], 'coin-pick-phone');
    await shot(host, 'coin-pick');
    let outs = 0, flips = 0;
    for (; flips < 40; flips++) {
      const playing = [];
      for (const page of g) { await page.locator('.timer').waitFor(); if (await page.locator('.sideBtn').count()) playing.push(page); }
      if (playing.length < g.length && !outs++) await shot(g.find((page) => !playing.includes(page)), 'coin-out-phone');
      for (const [i, page] of playing.entries()) await btn(page, i % 2 ? 'Tails' : 'Heads').click();
      await host.getByText('Up it goes…').waitFor();
      if (!flips) { await wait(900); await host.screenshot({ path: join(shots, 'coin-flying.png') }); if (await host.locator('.side.best').count()) problems.push('the coin tells how it lands before it does'); }
      await host.locator('.toss h2').filter({ hasText: /^(Heads|Tails)!$/ }).waitFor();
      const lies = await host.evaluate(() => {
        const up = [...document.querySelectorAll('.toss .coin span')].filter((e) => getComputedStyle(e).visibility === 'visible').map((e) => e.querySelector('img').src.includes('lion') ? 'Heads!' : 'Tails!');
        return up.join() === document.querySelector('.toss h2').textContent ? '' : up.join();
      });
      if (lies) problems.push(`the coin shows another side than the text: ${lies}`);
      if (await host.locator('.champion').count()) break;
      await wait(400);
      if (!flips) { await shot(host, 'coin'); await shot(g[0], 'coin-show-phone'); }
      await btn(host, 'Next flip').click();
    }
    await host.getByText('is the last one standing!').waitFor();
    await wait(2500);
    await shot(host, 'coin-done');
    for (const page of g) if (await page.getByText('You are the last one standing!').count()) await shot(page, 'coin-won-phone');
    await btn(host, 'Start over').click();
    await host.getByLabel('Seconds to pick').fill('5');
    await btn(host, 'Everybody, stand up!').click();
    await btn(g[0], 'Heads').click(); // The others are too slow. If Ben is wrong, he was still the only one who was awake.
    await g[0].getByText('You are the last one standing!').waitFor();
    await btn(host, 'Play again').click();
    await g[1].getByText("Pick a side, or you're out!").waitFor();
  },

  async bingo() {
    const [host, ...g] = await room('bingo', 3);
    await booth(host, 'Bingo');
    await shot(host, 'bingo-setup');
    await btn(host, 'Hand out the cards').click();
    await g[0].locator('.cells').waitFor();
    await shot(host, 'bingo-start');
    const cards = await Promise.all(g.map(async (page) => new Set((await page.locator('.cells button').allTextContents()).map(Number))));
    await g[1].locator('.cells button').first().click();
    await g[1].getByText("That number hasn't come yet.").waitFor();
    let won = -1;
    for (let calls = 1; won < 0 && calls <= 75; calls++) {
      await host.getByRole('button', { name: /^(Draw a number|Next number)$/ }).click();
      await host.getByText(calls === 1 ? '1 number so far.' : `${calls} numbers so far.`).waitFor();
      const n = Number((await host.locator('.bigball .ball').textContent()).slice(1));
      for (const [i, page] of g.entries()) if (cards[i].has(n)) {
        const cell = page.locator('.cells').getByRole('button', { name: new RegExp(` ${n}$`) });
        await cell.click();
        await page.locator('.cells [aria-pressed="true"]', { hasText: String(n) }).first().waitFor();
        if (won < 0 && await btn(page, 'Bingo!').count()) won = i;
      }
      if (calls === 7) for (const [width, height] of [[390, 664], [360, 640], [430, 800]]) { // The newest number and the whole card, on phones with the bars of the browser.
        await g[0].setViewportSize({ width, height });
        await g[0].locator('.mycard').evaluate((e) => e.scrollIntoView({ block: 'end', behavior: 'instant' }));
        await wait(200);
        const [ball, top, bottom] = await g[0].evaluate(() => { const at = (s) => document.querySelector(s).getBoundingClientRect(); return [at('.bigball').top - at('.bar').bottom, at('.cells').top - at('.caller').bottom, innerHeight - at('.cells').bottom]; });
        if (ball < -8 || top < -1 || bottom < 0) problems.push(`bingo, ${width} x ${height}: the number and the card don't fit together: ${[ball, top, bottom].map(Math.round)}`);
        await g[0].screenshot({ path: join(shots, `bingo-fits-${width}.png`) });
        await g[0].setViewportSize(PHONE);
      }
      if (calls === 12) { await shot(g[0], 'bingo-phone'); await shot(host, 'bingo-middle'); }
    }
    await shot(g[won], 'bingo-ready-phone');
    await btn(g[won], 'Bingo!').click({ force: true }); // It never stands still.
    await g[won].getByText('You have a bingo!').waitFor();
    await wait(1200);
    await shot(host, 'bingo');
    await shot(g[won], 'bingo-won-phone');
    const [white, called] = await host.evaluate(() => [[...document.querySelectorAll('.board span')].filter((e) => getComputedStyle(e).color === 'rgb(255, 255, 255)').length, parseInt(document.querySelector('.caller .small').textContent)]);
    if (white !== called) problems.push(`the board shows ${white} of ${called} numbers as drawn`);
    await host.getByRole('button', { name: 'All booths' }).click(); // And with a card for the host.
    await booth(host, 'Bingo');
    await btn(host, 'Start over').click();
    await host.getByText("I'm playing too").click();
    await host.getByRole('radio', { name: 'The full card' }).click();
    await btn(host, 'Hand out the cards').click();
    await host.locator('.cells').waitFor();
    await btn(host, 'Draw a number').click();
    await wait(600);
    await shot(host, 'bingo-host-plays');
    await host.getByText('The numbers come by themselves').click();
    for (let i = 8; i > 3; i--) { await host.getByLabel('Seconds between two numbers').getByLabel('Less').click(); await host.getByLabel('Seconds between two numbers').getByText(String(i - 1), { exact: true }).waitFor(); }
    await g[0].getByText('3 numbers so far.').waitFor(); // Nobody has tapped for them.
    await shot(host, 'bingo-auto');
    await shot(g[0], 'bingo-auto-phone');
    await btn(host, 'Pause').click();
    await g[0].getByText('Paused.').waitFor();
    await host.getByText('Paused.').waitFor();
    const before = await host.locator('.caller .small').textContent();
    await wait(3600);
    if (await host.locator('.caller .small').textContent() !== before) problems.push('bingo goes on during a pause');
    await shot(host, 'bingo-paused');
    await btn(host, 'Go on').click();
    await btn(host, 'Pause').waitFor();
    await host.getByText('The numbers come by themselves').click();
    await btn(host, 'Next number').click();
    await btn(host, 'Start over').click();
    await host.getByText('The numbers come by themselves').click();
    await shot(host, 'bingo-auto-setup');
  },

  async tug() {
    const [host, ...g] = await room('tug', 5);
    await booth(host, 'Tug of War');
    await g[0].getByText('You pull for the').waitFor();
    await btn(host, 'Mix the teams').click();
    await host.getByLabel('Seconds to pull').fill('6');
    await shot(host, 'tug-setup');
    await shot(g[0], 'tug-wait-phone');
    const red = /Strawberries/.test(await g[0].locator('.lead').textContent());
    await btn(host, 'Grab the rope!').click();
    await g[0].locator('.buzzer').waitFor();
    await shot(g[0], 'tug-count-phone');
    await btn(g[0], 'Pull!').waitFor();
    for (let i = 0; i < 20; i++) { await g[0].locator('.buzzer').dispatchEvent('pointerdown'); await wait(40); }
    await wait(500);
    if (!/translateX\(-?\d/.test(await host.locator('.rope').getAttribute('style')) || (await host.locator('.rope').getAttribute('style')).includes('(0%')) problems.push('the rope does not move');
    await shot(host, 'tug');
    await shot(g[0], 'tug-phone');
    await host.getByText(`The ${red ? 'Strawberries' : 'Blueberries'} win!`).waitFor();
    await g[0].getByText('The strongest thumb: yours').waitFor();
    await wait(700);
    await shot(host, 'tug-won');
    await shot(g[1], 'tug-won-phone');
    await btn(host, 'Again!').click();
    await g[0].getByText('3', { exact: true }).waitFor();
  },

  async doodle() {
    const [host, ...g] = await room('doodle', 3);
    await booth(host, 'Doodle Guess');
    await host.getByLabel('Seconds to draw').fill('120');
    await shot(host, 'doodle-setup');
    await shot(g[0], 'doodle-wait-phone');
    await btn(host, 'Choose the first artist').click();
    await host.getByText('is choosing a word').waitFor();
    const names = [BEN, CHLOE, DONG];
    const title = await host.locator('.speaker h2').textContent();
    const who = names.findIndex((name) => title.includes(name)), [one, two] = [0, 1, 2].filter((i) => i !== who).map((i) => g[i]), artist = g[who];
    await shot(artist, 'doodle-words-phone');
    await shot(one, 'doodle-choosing-phone');
    const word = await artist.locator('.words button').nth(1).textContent();
    await artist.locator('.words button').nth(1).click();
    await artist.locator('canvas').waitFor();
    const line = async (from, to, steps = 12) => {
      await artist.locator('canvas').scrollIntoViewIfNeeded();
      const box = await artist.locator('canvas').boundingBox(), at = ([x, y]) => [box.x + x * box.width, box.y + y * box.height];
      await artist.mouse.move(...at(from));
      await artist.mouse.down();
      for (let i = 1; i <= steps; i++) { await artist.mouse.move(...at([from[0] + (to[0] - from[0]) * i / steps, from[1] + (to[1] - from[1]) * i / steps + Math.sin(i) * 0.03])); await wait(15); }
      await artist.mouse.up();
    };
    // The same dots have to be on both papers.
    const ink = (page) => page.locator('canvas').evaluate((c) => { const d = c.getContext('2d').getImageData(0, 0, 1000, 750).data; let n = 0; for (let i = 0; i < d.length; i += 4) if (d[i + 3] && (d[i] < 250 || d[i + 1] < 250 || d[i + 2] < 250)) n++; return n; });
    const same = async (what) => {
      for (let i = 0; i < 30; i++) { const [a, b, c] = [await ink(artist), await ink(host), await ink(one)]; if (Math.abs(a - b) <= a / 50 && b === c && (what.includes('empty') ? !a : a > 500)) return; await wait(100); }
      problems.push(`${what}: the papers differ, ${await ink(artist)}, ${await ink(host)} and ${await ink(one)} dots`);
    };
    await line([0.2, 0.7], [0.5, 0.2]);
    await same('the first line');
    await artist.getByRole('radio', { name: 'Red' }).click();
    await line([0.5, 0.2], [0.8, 0.7]);
    await same('two lines');
    await artist.getByRole('radio', { name: 'Green' }).click();
    await artist.getByRole('radio', { name: 'Thick' }).click();
    await line([0.2, 0.5], [0.8, 0.5]);
    await btn(artist, 'Undo').click();
    await wait(300);
    await same('after Undo');
    await btn(artist, 'Empty the paper').click();
    await wait(300);
    await same('an empty paper');
    await artist.evaluate(() => { window.slow = 500; }); // Whoever draws on at once, over a slow connection, must not lose anything.
    for (let i = 0; i < 4; i++) { // What gets lost is a matter of luck.
      await line([0.2, 0.3], [0.8, 0.3]);
      await btn(artist, 'Empty the paper').click();
      await line([0.1, 0.5], [0.9, 0.5], 60);
      await wait(600);
      await same('drawing on at once');
    }
    await artist.evaluate(() => { window.slow = 0; });
    await btn(artist, 'Empty the paper').click();
    await wait(300);
    await same('an empty paper again');
    await artist.getByRole('radio', { name: 'Medium' }).click();
    for (const [color, from, to] of [['Blue', [0.15, 0.75], [0.85, 0.75]], ['Brown', [0.3, 0.75], [0.3, 0.45]], ['Brown', [0.7, 0.45], [0.7, 0.75]], ['Red', [0.25, 0.45], [0.5, 0.18]], ['Red', [0.5, 0.18], [0.75, 0.45]], ['Yellow', [0.84, 0.16], [0.9, 0.2]]]) { await artist.getByRole('radio', { name: color }).click(); await line(from, to); }
    await same('a house');
    if (await one.getByText(word, { exact: true }).count() || await host.getByText(word, { exact: true }).count()) problems.push('somebody can see the word');
    for (const [page, guess] of [[one, 'a grumpy cloud'], [two, 'my old school'], [one, 'Atlantis']]) { await page.getByLabel('Your guess').fill(guess); await btn(page, 'Guess').click(); await host.getByText(guess).waitFor(); }
    await shot(two, 'doodle-phone');
    await shot(artist, 'doodle-draw-phone');
    await one.getByLabel('Your guess').fill(word.toUpperCase());
    await btn(one, 'Guess').click();
    await one.getByText("You've got it!").waitFor();
    await wait(600);
    await shot(host, 'doodle');
    await shot(one, 'doodle-found-phone');
    await one.reload(); // The drawing comes back.
    await one.locator('canvas').waitFor();
    await same('after opening the page again');
    await btn(host, 'Show the word now').click();
    await two.locator('.wordline', { hasText: word }).waitFor();
    await wait(600);
    await shot(host, 'doodle-show');
    await shot(two, 'doodle-show-phone');
    await btn(host, 'Finish').click();
    await one.locator('.podium').waitFor();
    await wait(1500);
    await shot(host, 'doodle-podium');
    await shot(one, 'doodle-podium-phone');
    await btn(host, 'Keep playing').click();
    await btn(host, 'Next artist').click();
    await host.getByText('is choosing a word').waitFor();
  },
};

const [part, parts] = (process.env.PART || '1/1').split('/').map(Number); // PART=2/3 plays the second third of them.
const games = Object.keys(tests).filter((name) => !only.length || only.includes(name)).filter((_, i) => i % parts === part - 1);
for (const name of only) if (!tests[name]) problems.push(`there is no test ${name}`);
const play = async (name) => {
  const start = Date.now();
  try {
    await tests[name]();
    console.log(`ok    ${name}, ${((Date.now() - start) / 1000).toFixed(1)} s`);
  } catch (e) {
    problems.push(`${name}: ${e.message.slice(0, 900)}`);
    for (const page of (opened[name] || []).flatMap((context) => context.pages())) await page.screenshot({ path: join(shots, `failed-${page.label}.png`) }).catch(() => {});
  }
  await Promise.all((opened[name] || []).map((context) => context.close()));
};
// Several at the same time: as many as JOBS says.
await Promise.all([...Array(Number(process.env.JOBS) || 9)].map(async () => { while (games.length) await play(games.shift()); }));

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
  for (const name of ['lobby', 'rps', 'buzzer', 'quiz', 'closest', 'wheel', 'groups', 'order', 'doodle', 'lies', 'odd', 'likely', 'sides', 'poll', 'bingo', 'tug', 'hints', 'coin', 'three', 'top', 'dontsay', 'spies', 'race']) await save(name, read(name), 1180);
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
