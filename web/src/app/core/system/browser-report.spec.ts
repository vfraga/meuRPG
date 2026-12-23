import { ErrorHandler, Type } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { Code, ConnectError } from '@connectrpc/connect';

import {
  BrowserReporter,
  browserOf,
  errorClass,
  isNotCounted,
  ngCode,
  parseFrames,
  routePattern,
} from './browser-report';
import {
  BROWSER_REPORTER,
  BROWSER_REPORTS,
  ErrorReporter,
  preloadBrowserReporter,
} from './browser-report-loader';
import { ChunkReloadErrorHandler, PAGE_RELOAD } from './chunk-reload';
import { nextTurn } from '../../../test-settle';

const ORIGIN = 'https://x.test';
const CHUNK = `${ORIGIN}/chunk-ABCD1234.js`;
const FRAME = { file: 'chunk-ABCD1234.js', line: 1, column: 20 };
const TYPED = 'Zorvak4321';

describe('errorClass', () => {
  it('names the standard errors, the DOMException names and ConnectError', () => {
    expect(errorClass(new TypeError('a'))).toBe('TypeError');
    expect(errorClass(new Error('a'))).toBe('Error');
    expect(errorClass(new DOMException('a', 'QuotaExceededError'))).toBe('QuotaExceededError');
    expect(errorClass(new ConnectError('a', Code.Internal))).toBe('ConnectError');
  });

  it('says "other" for anything else', () => {
    const custom = new Error('a');
    custom.name = TYPED;
    for (const value of [custom, TYPED, undefined, null, 4, { name: 'TypeError' }]) {
      expect(errorClass(value)).toBe('other');
    }
  });
});

describe('ngCode', () => {
  it('reads the code of an Angular error', () => {
    expect(ngCode(Object.assign(new Error('NG0201: No provider'), { code: -201 }))).toBe(201);
    expect(ngCode(Object.assign(new Error('NG0750'), { code: -750 }))).toBe(750);
    expect(ngCode(Object.assign(new Error('NG01002'), { code: 1002 }))).toBe(1002);
  });

  it('takes no other numeric code', () => {
    expect(ngCode(new ConnectError('a', Code.Internal))).toBeUndefined();
    expect(ngCode(new DOMException('a', 'QuotaExceededError'))).toBeUndefined();
    expect(ngCode(Object.assign(new Error('boom'), { code: 42 }))).toBeUndefined();
    expect(ngCode(TYPED)).toBeUndefined();
  });
});

describe('parseFrames', () => {
  const v8 = (head: string) =>
    `${head}\n    at a (${CHUNK}:1:20)\n    at async B.c (${ORIGIN}/main-ABCD1234.js:2:3)\n    at ${CHUNK}:4:5`;

  it('reads a Chrome stack', () => {
    expect(
      parseFrames(v8('TypeError: x is not a function'), 'TypeError', 'x is not a function', ORIGIN),
    ).toEqual([
      FRAME,
      { file: 'main-ABCD1234.js', line: 2, column: 3 },
      { file: 'chunk-ABCD1234.js', line: 4, column: 5 },
    ]);
    expect(parseFrames(`Error\n    at a (${CHUNK}:1:20)`, 'Error', '', ORIGIN)).toEqual([FRAME]);
  });

  it('reads Firefox and Safari stacks', () => {
    const firefox = `a@${CHUNK}:1:20\n@${CHUNK}:1:20\nasync*b/<@${CHUNK}:1:20\n`;
    expect(parseFrames(firefox, 'TypeError', 'x is undefined', ORIGIN)).toEqual([
      FRAME,
      FRAME,
      FRAME,
    ]);
    const safari = `a@${CHUNK}:1:20\nforEach@[native code]\nglobal code@${CHUNK}:1:20\n${CHUNK}:1:20`;
    expect(parseFrames(safari, 'TypeError', 'no', ORIGIN)).toEqual([FRAME, FRAME, FRAME]);
  });

  it('keeps only the top-level scripts of the own origin', () => {
    const stack = [
      'Error: a',
      '    at a (https://other.test/chunk-ABCD1234.js:1:20)',
      '    at a (chrome-extension://abc/content.js:1:20)',
      `    at a (${ORIGIN}/media/deep.js:1:20)`,
      `    at a (${ORIGIN}/styles.css:1:20)`,
      `    at eval (eval at a (${CHUNK}:1:20), <anonymous>:3:4)`,
      `    at a (${CHUNK}:1:20)`,
    ].join('\n');
    expect(parseFrames(stack, 'Error', 'a', ORIGIN)).toEqual([FRAME]);
  });

  it('keeps at most ten', () => {
    const stack = `Error: a\n${`    at a (${CHUNK}:1:20)\n`.repeat(12)}`;
    expect(parseFrames(stack, 'Error', 'a', ORIGIN)).toHaveLength(10);
  });

  it('never reads a frame from the message', () => {
    const fake = `${ORIGIN}/chunk-ZZZZ9999.js:7:7`;
    for (const message of [`bad\n    at ${TYPED} (${fake})`, `    at a (${fake})`, `x@${fake}`]) {
      expect(parseFrames(v8(`Error: ${message}`), 'Error', message, ORIGIN)).toHaveLength(3);
      expect(parseFrames(`Error: ${message}`, 'Error', message, ORIGIN)).toEqual([]);
    }
  });

  it('drops the frames when it cannot tell where the message ends', () => {
    const stack = v8(`Error: first\n    at a (${ORIGIN}/chunk-ZZZZ9999.js:7:7)`);
    expect(parseFrames(stack, 'Error', 'changed', ORIGIN)).toEqual([]);
    expect(parseFrames(stack, 'Error', 'first', ORIGIN)).toHaveLength(4);
    expect(parseFrames(v8(`Error: ${TYPED}\nmore text`), 'Error', TYPED, ORIGIN)).toEqual([]);
    expect(parseFrames(v8(`Error: ${TYPED}`), 'Error', '', ORIGIN)).toHaveLength(3);
  });

  it('has none without a stack', () => {
    expect(parseFrames(undefined, 'Error', 'a', ORIGIN)).toEqual([]);
  });
});

describe('browserOf', () => {
  const mozilla = 'Mozilla/5.0 (X11) AppleWebKit/537.36 (KHTML, like Gecko)';
  it.each([
    [`${mozilla} Chrome/150.0.0.0 Safari/537.36`, 'chrome', 150],
    [`${mozilla} Chrome/150.0.0.0 Safari/537.36 Edg/149.0`, 'edge', 149],
    [`${mozilla} Chrome/150.0.0.0 Safari/537.36 OPR/120.0`, 'opera', 120],
    [`${mozilla} SamsungBrowser/28.0 Chrome/130.0 Mobile Safari/537.36`, 'samsung', 28],
    [`${mozilla} CriOS/150.0 Mobile/15E148 Safari/604.1`, 'chrome_ios', 150],
    ['Mozilla/5.0 (X11; rv:140.0) Gecko/20100101 Firefox/140.0', 'firefox', 140],
    [`${mozilla} FxiOS/141.0 Mobile/15E148 Safari/605.1`, 'firefox', 141],
    [`${mozilla} Version/19.1 Safari/605.1.15`, 'safari', 19],
    [TYPED, 'other', 0],
  ])('%s', (agent, browser, major) => {
    expect(browserOf(agent)).toEqual({ browser, browser_major: major });
  });
});

describe('routePattern', () => {
  it('joins the patterns of the active route, never the address', async () => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([
          { path: '', children: [] },
          { path: 'campaigns/:id', children: [{ path: 'prep', children: [] }] },
        ]),
      ],
    });
    const router = TestBed.inject(Router);
    expect(routePattern(router.routerState.snapshot.root)).toBe('other');
    await router.navigateByUrl('/');
    expect(routePattern(router.routerState.snapshot.root)).toBe('/');
    await router.navigateByUrl(`/campaigns/${TYPED}/prep`);
    expect(routePattern(router.routerState.snapshot.root)).toBe('campaigns/:id/prep');
  });
});

describe('isNotCounted', () => {
  it('drops aborts, transient calls and failed fetches, wrapped or not', () => {
    const dropped = [
      new DOMException('a', 'AbortError'),
      new ConnectError('a', Code.Canceled),
      new ConnectError('a', Code.Unavailable),
      new ConnectError('a', Code.DeadlineExceeded),
      new ConnectError('a', Code.Unauthenticated),
      new TypeError('Failed to fetch'),
      new TypeError('Failed to fetch (x.test)'),
      new TypeError('NetworkError when attempting to fetch resource.'),
      new TypeError('Load failed'),
      // The connection lost while a body is read.
      new TypeError('network error'),
      new TypeError('Error in input stream'),
      new TypeError('The network connection was lost.'),
      new ConnectError('a', Code.Unknown, undefined, undefined, new TypeError('network error')),
    ];
    for (const err of dropped) {
      expect(isNotCounted(err)).toBe(true);
      expect(isNotCounted({ rejection: err })).toBe(true);
      expect(isNotCounted(new Error('wrap', { cause: err }))).toBe(true);
    }
  });

  it('keeps the rest, a repeated chunk error among them', () => {
    expect(isNotCounted(new ConnectError('a', Code.Internal))).toBe(false);
    expect(isNotCounted(new TypeError('Failed to fetch dynamically imported module: x'))).toBe(
      false,
    );
    expect(isNotCounted(undefined)).toBe(false);
  });
});

describe('the report', () => {
  let send: ReturnType<typeof vi.fn<(url: string, init: RequestInit) => Promise<Response>>>;
  let load: ReturnType<typeof vi.fn<() => Promise<Type<ErrorReporter>>>>;
  let enabled: boolean;
  let script: HTMLScriptElement;

  function setup() {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: PAGE_RELOAD, useValue: vi.fn() },
        { provide: ErrorHandler, useClass: ChunkReloadErrorHandler },
        { provide: BROWSER_REPORTS, useValue: enabled },
        { provide: BROWSER_REPORTER, useValue: load },
      ],
    });
    return TestBed.inject(ErrorHandler);
  }

  const bodies = () => send.mock.calls.map((c) => JSON.parse((c[1] as RequestInit).body as string));
  const failure = (n = 0) =>
    Object.assign(new TypeError(TYPED), {
      stack: `TypeError: ${TYPED}\n    at a (${location.origin}/chunk-ABCD1234.js:1:${n + 1})`,
    });

  beforeEach(() => {
    send = vi.fn(() => Promise.resolve(new Response(null, { status: 204 })));
    vi.stubGlobal('fetch', send);
    vi.spyOn(console, 'error').mockImplementation(() => undefined);
    enabled = true;
    load = vi.fn(() => Promise.resolve(BrowserReporter));
    script = document.createElement('script');
    script.type = 'text/plain';
    script.src = '/main-ABCD1234.js';
    document.head.append(script);
    history.replaceState(null, '');
  });

  afterEach(() => {
    script.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    history.replaceState(null, '');
  });

  it('sends the fields and no text of the error, with no cookie', async () => {
    setup().handleError(failure());
    await nextTurn();
    expect(send).toHaveBeenCalledTimes(1);
    const [url, init] = send.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/browser-errors');
    expect(init).toMatchObject({ method: 'POST', credentials: 'omit', keepalive: true });
    expect(init.headers).toEqual({ 'Content-Type': 'application/json' });
    expect(init.body).not.toContain(TYPED);
    expect(bodies()[0]).toEqual({
      class: 'TypeError',
      route: 'other',
      build: 'main-ABCD1234.js',
      ...browserOf(navigator.userAgent),
      frames: [{ file: 'chunk-ABCD1234.js', line: 1, column: 1 }],
    });
  });

  it('drops a line of a message whose file does not have the shape of a build file', async () => {
    const line = `    at a (${location.origin}/Zorvak.js:1:2)`;
    setup().handleError(
      // The message was cut after the stack was captured, so its second line reads as a frame.
      Object.assign(new TypeError('bad'), {
        stack: `TypeError: bad\n${line}\n    at b (${location.origin}/chunk-ABCD1234.js:1:20)`,
      }),
    );
    await nextTurn();
    expect((send.mock.calls[0][1] as RequestInit).body).not.toContain('Zorvak');
    expect(bodies()[0].frames).toEqual([FRAME]);
  });

  // The one limit: a frame-shaped line left by a message changed after the throw gives its file and two numbers.
  it('takes only the file and the two numbers of a frame-shaped line of a changed message', async () => {
    const line = `    at ${TYPED} (${location.origin}/chunk-ABCD1234.js:77:88)`;
    setup().handleError(
      Object.assign(new TypeError('bad'), {
        stack: `TypeError: bad\n${line}\n    at ${TYPED}\n    at b (${location.origin}/chunk-ABCD1234.js:1:20)`,
      }),
    );
    await nextTurn();
    expect((send.mock.calls[0][1] as RequestInit).body).not.toContain(TYPED);
    expect(bodies()[0]).toEqual({
      class: 'TypeError',
      route: 'other',
      build: 'main-ABCD1234.js',
      ...browserOf(navigator.userAgent),
      frames: [{ file: 'chunk-ABCD1234.js', line: 77, column: 88 }, FRAME],
    });
  });

  it('takes any thrown value, and unwraps a rejection', async () => {
    const handler = setup();
    handler.handleError(TYPED);
    handler.handleError(undefined);
    handler.handleError({ [TYPED]: TYPED });
    handler.handleError({ rejection: new RangeError(TYPED) });
    await nextTurn();
    // The first three are the same report.
    expect(bodies().map((b) => b.class)).toEqual(['other', 'RangeError']);
  });

  it('sends each distinct report once, and at most ten', async () => {
    const handler = setup();
    handler.handleError(failure());
    handler.handleError(failure());
    await nextTurn();
    expect(send).toHaveBeenCalledTimes(1);
    for (let n = 1; n < 15; n++) {
      handler.handleError(failure(n));
    }
    await nextTurn();
    expect(send).toHaveBeenCalledTimes(10);
  });

  it('sends nothing for a chunk error the page reloads for, and sends a repeated one', async () => {
    const handler = setup();
    const chunk = () => new TypeError('Failed to fetch dynamically imported module: x');
    handler.handleError(chunk());
    await nextTurn();
    expect(send).not.toHaveBeenCalled();
    handler.handleError(chunk());
    await nextTurn();
    expect(send).toHaveBeenCalledTimes(1);
  });

  it('sends nothing while the page is leaving, or for what does not count', async () => {
    const handler = setup();
    handler.handleError(new ConnectError(TYPED, Code.Unavailable));
    window.dispatchEvent(new Event('beforeunload'));
    handler.handleError(failure());
    await nextTurn();
    expect(send).not.toHaveBeenCalled();
    expect(console.error).toHaveBeenCalledTimes(2);
  });

  describe('loaded ahead of any error', () => {
    let idle: (() => void)[];

    beforeEach(() => {
      idle = [];
      vi.stubGlobal('requestIdleCallback', (run: () => void) => idle.push(run));
    });

    async function start() {
      const handler = setup();
      TestBed.runInInjectionContext(() => preloadBrowserReporter());
      expect(load).not.toHaveBeenCalled();
      await TestBed.inject(Router).navigateByUrl('/');
      idle.forEach((run) => run());
      await nextTurn();
      return handler;
    }

    it('loads once the first page has settled and the browser is idle', async () => {
      const handler = await start();
      expect(load).toHaveBeenCalledTimes(1);
      expect(send).not.toHaveBeenCalled();
      handler.handleError(failure());
      await nextTurn();
      expect(send).toHaveBeenCalledTimes(1);
      expect(load).toHaveBeenCalledTimes(1);
    });

    it('is silent when that load fails, and asks again at the error', async () => {
      load.mockImplementationOnce(() => Promise.reject(new TypeError(TYPED)));
      const handler = await start();
      expect(console.error).not.toHaveBeenCalled();
      handler.handleError(failure());
      await nextTurn();
      expect(load).toHaveBeenCalledTimes(2);
      expect(send).toHaveBeenCalledTimes(1);
    });

    it('waits a moment where there is no idle callback', async () => {
      vi.stubGlobal('requestIdleCallback', undefined);
      vi.useFakeTimers();
      try {
        setup();
        TestBed.runInInjectionContext(() => preloadBrowserReporter());
        await TestBed.inject(Router).navigateByUrl('/');
        expect(load).not.toHaveBeenCalled();
        await vi.advanceTimersByTimeAsync(5000);
        expect(load).toHaveBeenCalledTimes(1);
      } finally {
        vi.useRealTimers();
      }
    });

    it('loads nothing in a development build', async () => {
      enabled = false;
      await start();
      expect(load).not.toHaveBeenCalled();
    });
  });

  it('sends nothing in a development build', async () => {
    enabled = false;
    setup().handleError(failure());
    await nextTurn();
    expect(load).not.toHaveBeenCalled();
    expect(send).not.toHaveBeenCalled();
    expect(console.error).toHaveBeenCalledTimes(1);
  });

  it('is silent when the send or the reporter itself fails', async () => {
    send.mockImplementation(() => Promise.reject(new TypeError('Failed to fetch')));
    load.mockImplementationOnce(() =>
      Promise.reject(new TypeError('Importing a module script failed.')),
    );
    const handler = setup();
    handler.handleError(failure());
    await nextTurn();
    handler.handleError(failure(1));
    await nextTurn();
    expect(send).toHaveBeenCalledTimes(1);
    expect(console.error).toHaveBeenCalledTimes(2);
  });
});
