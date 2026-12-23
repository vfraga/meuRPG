import { DOCUMENT } from '@angular/common';
import { Injectable, inject } from '@angular/core';
import { ActivatedRouteSnapshot, Router } from '@angular/router';
import { Code, ConnectError } from '@connectrpc/connect';

import { isChunkLoadError } from './chunk-load-error';

// The closed values of a report. The server takes no other (backend/internal/platform/browsererror/lists.json).
export const ERROR_CLASSES: readonly string[] = [
  'Error',
  'EvalError',
  'RangeError',
  'ReferenceError',
  'SyntaxError',
  'TypeError',
  'URIError',
  'AggregateError',
  'InternalError',
  'DataCloneError',
  'DataError',
  'InvalidStateError',
  'NetworkError',
  'NotAllowedError',
  'NotFoundError',
  'NotReadableError',
  'NotSupportedError',
  'OperationError',
  'QuotaExceededError',
  'SecurityError',
  'TimeoutError',
  'ConnectError',
  'other',
];

export const BROWSERS: readonly string[] = [
  'chrome',
  'chrome_ios',
  'edge',
  'firefox',
  'safari',
  'samsung',
  'opera',
  'other',
];

const ENDPOINT = '/browser-errors';
const MAX_REPORTS = 10;
const MAX_FRAMES = 10;
const MAX_DEPTH = 8;
const MAX_NG_CODE = 99999;
const MAX_POSITION = 10_000_000;
const MAX_MAJOR = 999;

/** Calls that end this way are the network's or the session's doing, not a bug of the app. */
const TRANSIENT_CODES = new Set([
  Code.Canceled,
  Code.Unavailable,
  Code.DeadlineExceeded,
  Code.Unauthenticated,
]);

/** What each engine says when `fetch` cannot reach the server, or the connection is lost while a body is read. */
const LOST_CONNECTION = [
  /^Failed to fetch( \(.*\))?$/,
  /^NetworkError when attempting to fetch resource\.?$/,
  /^Load failed( \(.*\))?$/,
  // A body: Chrome, Firefox and WebKit.
  /^network error$/,
  /^Error in input stream$/,
  /^The network connection was lost\.?$/,
];

interface Frame {
  file: string;
  line: number;
  column: number;
}

type Thrown = Partial<
  Record<'name' | 'message' | 'stack' | 'code' | 'cause' | 'rejection', unknown>
>;

function asThrown(value: unknown): Thrown | undefined {
  return typeof value === 'object' && value !== null ? (value as Thrown) : undefined;
}

function isError(value: unknown): value is Error | DOMException {
  return value instanceof Error || value instanceof DOMException;
}

/** The error itself, out of the wrappers a rejected promise travels in. */
function unwrap(error: unknown): unknown {
  let current = error;
  for (let depth = 0; depth < MAX_DEPTH; depth++) {
    const thrown = asThrown(current);
    const inner = thrown?.rejection ?? (isError(current) ? undefined : thrown?.cause);
    if (inner === undefined) {
      return current;
    }
    current = inner;
  }
  return current;
}

/** The error and what it wraps. */
function chain(error: unknown): unknown[] {
  const found: unknown[] = [];
  let current = error;
  while (current !== undefined && current !== null && found.length < MAX_DEPTH) {
    found.push(current);
    const thrown = asThrown(current);
    current = thrown?.rejection ?? thrown?.cause;
  }
  return found;
}

function isTransient(err: unknown): boolean {
  if (err instanceof ConnectError) {
    return TRANSIENT_CODES.has(err.code);
  }
  if (!isError(err)) {
    return false;
  }
  return (
    err.name === 'AbortError' ||
    (err.name === 'TypeError' && LOST_CONNECTION.some((known) => known.test(err.message)))
  );
}

/** Whether `error` is one that is not reported: an abort, a transient call or a lost connection. */
export function isNotCounted(error: unknown): boolean {
  // A lazy file that cannot load again after the reload counts, whatever it wraps.
  return !isChunkLoadError(unwrap(error)) && chain(error).some(isTransient);
}

export function errorClass(error: unknown): string {
  if (error instanceof ConnectError) {
    return 'ConnectError';
  }
  return isError(error) && ERROR_CLASSES.includes(error.name) ? error.name : 'other';
}

/** The number of an Angular error (NG0201 is 201). Only an error whose text starts with its own code is one. */
export function ngCode(error: unknown): number | undefined {
  if (!(error instanceof Error) || error instanceof ConnectError) {
    return undefined;
  }
  const code = (error as Thrown).code;
  if (typeof code !== 'number') {
    return undefined;
  }
  const number = Math.abs(code);
  const named = /^NG0?(\d+)/.exec(error.message);
  return named && Number(named[1]) === number && number >= 1 && number <= MAX_NG_CODE
    ? number
    : undefined;
}

const V8_LINE = /^\s+at (?:.*\()?(https?:\/\/[^\s()]+):(\d+):(\d+)\)?$/;
const GECKO_LOCATION = /^(https?:\/\/.+):(\d+):(\d+)$/;
const AT_LINE = /^\s+at /;
/** A script of our build: a name, a dash and the hash. */
const BUILD_SCRIPT = /^[\w.-]+-[A-Z0-9]{8}\.js$/;

/**
 * The part of a V8 stack after `Name: message`. The message may be several lines and look like frames, so it is
 * skipped as a whole, and nothing is kept when it is not found. A message changed after the stack was captured can
 * leave an old line that reads as a frame, which is sent only with the shape of a build file.
 */
function afterHeader(stack: string, name: string, message: string): string[] {
  let end = stack.indexOf('\n');
  if (message) {
    const from = stack.startsWith(`${name}: `) ? name.length + 2 : 0;
    const at = stack.indexOf(message, from);
    end = at < 0 ? -1 : at + message.length;
  }
  if (end < 0) {
    return [];
  }
  const [rest, ...lines] = stack.slice(end).split('\n');
  return rest === '' && lines.every((line) => line === '' || AT_LINE.test(line)) ? lines : [];
}

/** The lines of a stack that are frames, and how each of them is read. */
function frameLines(stack: string, name: string, message: string): (RegExpExecArray | null)[] {
  const headed = [':', '\n', undefined].includes(stack[name.length]) && stack.startsWith(name);
  if (headed || stack.split('\n').some((line) => AT_LINE.test(line))) {
    return afterHeader(stack, name, message).map((line) => V8_LINE.exec(line));
  }
  // Firefox and Safari write no message. A first line that is not a frame is a header we do not know.
  const lines = stack.split('\n').filter((line) => line !== '');
  const location = (line: string) => GECKO_LOCATION.exec(line.slice(line.lastIndexOf('@') + 1));
  const known = lines.length > 0 && (location(lines[0]) !== null || lines[0].includes('@'));
  const quoted = /[\n@]|:\/\//.test(message) && stack.includes(message);
  return known && !quoted ? lines.map(location) : [];
}

/** The frame of a matched line, when it is a build script at the top of the app's own origin. */
function frameOf(match: RegExpExecArray | null, origin: string): Frame | undefined {
  if (!match) {
    return undefined;
  }
  const [, address, line, column] = match;
  const prefix = `${origin}/`;
  const file = address.startsWith(prefix) ? address.slice(prefix.length) : '';
  const frame = { file, line: Number(line), column: Number(column) };
  const inRange = (n: number) => n >= 1 && n <= MAX_POSITION;
  return BUILD_SCRIPT.test(file) && inRange(frame.line) && inRange(frame.column)
    ? frame
    : undefined;
}

export function parseFrames(
  stack: unknown,
  name: string,
  message: string,
  origin: string,
): Frame[] {
  if (typeof stack !== 'string') {
    return [];
  }
  return frameLines(stack, name, message)
    .map((match) => frameOf(match, origin))
    .filter((frame) => frame !== undefined)
    .slice(0, MAX_FRAMES);
}

// The order matters: most browsers also name Chrome or Safari.
const AGENTS: readonly [string, RegExp][] = [
  ['edge', /\b(?:Edg|EdgA|EdgiOS)\/(\d+)/],
  ['opera', /\b(?:OPR|OPiOS)\/(\d+)/],
  ['samsung', /\bSamsungBrowser\/(\d+)/],
  ['chrome_ios', /\bCriOS\/(\d+)/],
  ['firefox', /\b(?:Firefox|FxiOS)\/(\d+)/],
  ['chrome', /\bChrome\/(\d+)/],
  ['safari', /\bVersion\/(\d+)[\d.]*.* Safari\//],
];

/** The browser's family and major version, and nothing else of the user agent. */
export function browserOf(agent: string): { browser: string; browser_major: number } {
  for (const [browser, pattern] of AGENTS) {
    const found = pattern.exec(agent);
    if (found) {
      return { browser, browser_major: Math.min(Number(found[1]), MAX_MAJOR) };
    }
  }
  return { browser: 'other', browser_major: 0 };
}

/** The pattern of the active route (`campaigns/:id/session`), never the address. */
export function routePattern(root: ActivatedRouteSnapshot): string {
  const paths: string[] = [];
  let active = false;
  for (let route = root.firstChild; route; route = route.firstChild) {
    active ||= route.routeConfig !== null;
    if (route.routeConfig?.path) {
      paths.push(route.routeConfig.path);
    }
  }
  return active ? paths.join('/') || '/' : 'other';
}

/**
 * Sends an error of this page to the server: its class, the route's pattern, the browser and where in the app's
 * scripts it was thrown. The error's message is never sent. Each distinct report goes once per page load, at most
 * ten of them, and a failed one is dropped.
 */
@Injectable({ providedIn: 'root' })
export class BrowserReporter {
  private readonly document = inject(DOCUMENT);
  private readonly router = inject(Router);
  private readonly sent = new Set<string>();

  report(error: unknown): void {
    const view = this.document.defaultView;
    const build = this.mainScript();
    if (!view || !build || this.sent.size >= MAX_REPORTS || isNotCounted(error)) {
      return;
    }
    const body = this.body(unwrap(error), build, view);
    if (this.sent.has(body)) {
      return;
    }
    this.sent.add(body);
    view
      .fetch(ENDPOINT, {
        method: 'POST',
        credentials: 'omit',
        keepalive: true,
        headers: { 'Content-Type': 'application/json' },
        body,
      })
      .catch(() => undefined);
  }

  private body(error: unknown, build: string, view: Window): string {
    const thrown = isError(error) ? error : undefined;
    return JSON.stringify({
      class: errorClass(error),
      ng_code: ngCode(error),
      route: routePattern(this.router.routerState.snapshot.root),
      build,
      ...browserOf(view.navigator.userAgent),
      frames: thrown
        ? parseFrames(thrown.stack, thrown.name, thrown.message, view.location.origin)
        : [],
    });
  }

  /** The file name of the app's main script, which tells the server which build this page runs. */
  private mainScript(): string | undefined {
    return [...this.document.scripts]
      .map((script) => script.src.slice(script.src.lastIndexOf('/') + 1))
      .find((name) => /^main-[A-Z0-9]{8}\.js$/.test(name));
  }
}
