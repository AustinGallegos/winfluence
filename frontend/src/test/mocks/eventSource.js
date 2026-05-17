import { vi } from 'vitest';

class MockEventSource {
  constructor(url, opts) {
    this.url = url;
    this.opts = opts;
    this.onmessage = null;
    this.onerror = null;
    this.close = vi.fn();
  }
}

let sources = [];

export function installMockEventSource() {
  sources = [];
  globalThis.EventSource = vi.fn(function MockEventSourceFactory(url, opts) {
    const source = new MockEventSource(url, opts);
    sources.push(source);
    return source;
  });
}

export function resetMockEventSource() {
  delete globalThis.EventSource;
  sources = [];
}

export function getEventSources() {
  return sources;
}

export function getLastEventSource() {
  return sources.at(-1);
}
