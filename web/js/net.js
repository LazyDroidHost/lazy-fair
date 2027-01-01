// The live connection to a room. It comes back by itself after a break.
import { clock } from './lib.js';

export class Line {
  constructor(code, token, on) {
    Object.assign(this, { code, token, on, tries: 0 });
    this.back = () => { if (document.visibilityState === 'visible' && !this.open) { this.tries = 0; this.connect(); } };
    document.addEventListener('visibilitychange', this.back);
    addEventListener('online', this.back);
    this.connect();
  }

  get open() { return this.socket && this.socket.readyState <= WebSocket.OPEN; }

  connect() {
    clearTimeout(this.timer);
    if (this.ended || this.open) return;
    clock.forget();
    const socket = this.socket = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws/${this.code}`);
    // A phone that wakes up can have a connection that is dead and doesn't know it. The server sends something every 8 seconds.
    const alive = () => { clearTimeout(this.silence); this.silence = setTimeout(() => socket.close(), 25000); };
    alive();
    socket.onopen = () => socket.send(JSON.stringify({ token: this.token }));
    socket.onmessage = ({ data }) => {
      if (socket !== this.socket || this.ended) return;
      alive();
      const message = JSON.parse(data);
      if (message.t === 'ping') { socket.send('{"t":"pong"}'); return; }
      if (message.t === 'state') { this.tries = 0; clock.heard(message.now); }
      if (message.t === 'bye' && message.why !== 'busy') this.end();
      this.on(message);
    };
    socket.onclose = () => {
      if (socket !== this.socket || this.ended) return;
      clearTimeout(this.silence);
      this.on({ t: 'gone' });
      this.timer = setTimeout(() => this.connect(), Math.min(400 * 1.7 ** this.tries++, 8000) * (0.7 + Math.random() * 0.6));
    };
  }

  send(message) {
    if (this.socket?.readyState !== WebSocket.OPEN) return false;
    this.socket.send(JSON.stringify(message));
    return true;
  }

  end() {
    this.ended = true;
    clearTimeout(this.timer);
    clearTimeout(this.silence);
    document.removeEventListener('visibilitychange', this.back);
    removeEventListener('online', this.back);
    this.socket?.close();
  }
}
