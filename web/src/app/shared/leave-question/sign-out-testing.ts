import { create } from '@bufbuild/protobuf';
import type { Transport } from '@connectrpc/connect';
import { vi } from 'vitest';

import { GetMeResponseSchema } from '../../../gen/meurpg/identity/v1/identity_pb';
import { CONNECT_TRANSPORT } from '../../core/connect/transport';

/** A signed-in session for the real `AuthService`: `calls` lists the RPCs it made. */
export function fakeSession() {
  const calls: string[] = [];
  const transport: Transport = {
    unary: (method) => {
      calls.push(method.name);
      return Promise.resolve({
        stream: false,
        service: method.parent,
        method,
        header: new Headers(),
        trailer: new Headers(),
        message: method.name === 'GetMe' ? create(GetMeResponseSchema, { user: { id: 'u1' } }) : {},
      }) as never;
    },
    stream(): never {
      throw new Error('no streaming RPCs');
    },
  };
  return { calls, provider: { provide: CONNECT_TRANSPORT, useValue: transport } };
}

/** jsdom's `location.assign` can't be spied on: the whole object is swapped until `restore`. */
export function stubAssign() {
  const real = window.location;
  const assign = vi.fn();
  Object.defineProperty(window, 'location', { configurable: true, value: { ...real, assign } });
  return {
    assign,
    restore: () => Object.defineProperty(window, 'location', { configurable: true, value: real }),
  };
}

/** Whether the browser would ask on a reload or a closed tab. */
export function browserAsks(): boolean {
  const event = new Event('beforeunload', { cancelable: true });
  window.dispatchEvent(event);
  return event.defaultPrevented;
}
