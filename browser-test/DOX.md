# browser-test

Sub-root: a Node.js project of its own. It's only for tests, and never a part of a release.

## Purpose
Plays every game in a real browser, with a host and several guests at the same time, and makes the pictures of the guides.

## Ownership
Owns everything in this folder, and the pictures in `../docs/images`. What the games do belongs to the parent.

## Local Contracts
- Set up once: `npm ci && npx playwright install chromium`, and `webkit` for the engine of Safari.
- `npm test` has the host on a computer, `npm run phones` has everybody on phones and with long names. `npm test -- quiz` plays only one game.
- `ENGINE` chooses the browser, `JOBS` how many games run at once, and `PART=1/2` the first half of them.
- Each run builds and starts a server of its own, on a random port and with a temporary folder. So `npm test` and `npm run phones` can run at the same time. Two runs of the same one can't: both empty the same folder of pictures.
- Every page says yes to each question of the browser. To say no in a test, take that listener away first: two answers to one question end the whole run, and leave its server behind.

## Verification
- A run ends with `No problems.` and exit code 0. A mistake in the console of a page also counts as a problem.
- After a change of the pages, look at the pictures in `shots/` and `shots-phones/`.

## Feature Map
- **Play all games** — one test for each booth, and for the entrance and the lobby. Start: `play.js` (`tests`).
- **Check of the looks** — finds what sticks out, overlaps, is cut off or is too small to tap. Start: `play.js` (`look`).
- **Pictures of the guides** — `npm run pictures`. Start: `play.js`. Files: `../docs/images/`.

## Child DOX Index
- (none)
