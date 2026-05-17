import { renderHook, act } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import {
  getLastEventSource,
  installMockEventSource,
  resetMockEventSource,
} from '../test/mocks/eventSource';

import usePool from './usePool';
import { API_BASE_URL } from '../config';
import {
  DEFAULT_SIDE_A_COLOR,
  DEFAULT_SIDE_B_COLOR,
} from '../constants/colors';

beforeEach(() => {
  installMockEventSource();
});

afterEach(() => {
  vi.clearAllMocks();
  resetMockEventSource();
});

describe('usePool', () => {
  it('receives pool updates and cleans up', () => {
    const event = { id: 1, market: 'parimutuel' };
    const { result, unmount } = renderHook(() => usePool(event));
    const es = getLastEventSource();
    act(() => {
      es.onmessage({
        data: JSON.stringify({ sideA: 'A', sideB: 'B', totalA: 10, payoutA: 2 }),
      });
    });
    expect(globalThis.EventSource).toHaveBeenCalledWith(
      `${API_BASE_URL}/pool?eventID=1`,
      { withCredentials: true }
    );
    expect(result.current).toEqual({
      sideA: 'A',
      sideB: 'B',
      sideAColor: DEFAULT_SIDE_A_COLOR,
      sideBColor: DEFAULT_SIDE_B_COLOR,
      totalA: 10,
      totalB: 0,
      totalPool: 0,
      payoutA: 2,
      payoutB: 1,
    });
    unmount();
    expect(es.close).toHaveBeenCalled();
  });

  it('does nothing when event is null', () => {
    renderHook(() => usePool(null));
    expect(globalThis.EventSource).not.toHaveBeenCalled();
  });

  it('does nothing when market is not parimutuel', () => {
    renderHook(() => usePool({ id: 1, market: 'moneyline' }));
    expect(globalThis.EventSource).not.toHaveBeenCalled();
  });

  it('logs errors from the source', () => {
    const event = { id: 1, market: 'parimutuel' };
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {});
    renderHook(() => usePool(event));
    const es = getLastEventSource();
    act(() => {
      es.onerror(new Error('fail'));
    });
    expect(spy).toHaveBeenCalled();
    expect(es.close).toHaveBeenCalled();
    spy.mockRestore();
  });

  it('does not reconnect when the event reference changes but id stays the same', () => {
    const { rerender } = renderHook(({ ev }) => usePool(ev), {
      initialProps: { ev: { id: 1, market: 'parimutuel' } },
    });

    expect(globalThis.EventSource).toHaveBeenCalledTimes(1);

    // change the event object reference without changing the id
    rerender({ ev: { id: 1, market: 'parimutuel' } });

    expect(globalThis.EventSource).toHaveBeenCalledTimes(1);
  });
});
