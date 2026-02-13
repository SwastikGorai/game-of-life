import { beforeEach, afterEach, describe, expect, it, vi } from 'vitest';

import { bootstrap, type AppDeps } from './app';
import type { GOLApi } from './gol-api';
import type { WebGPURenderer } from './renderer/webgpu';

function createMockGOL(): GOLApi {
  const state = {
    width: 3,
    height: 3,
    cells: new Uint8Array(9)
  };

  return {
    init: vi.fn((w: number, h: number) => {
      state.width = w;
      state.height = h;
      state.cells = new Uint8Array(w * h);
    }),
    step: vi.fn(() => undefined),
    setCell: vi.fn((x: number, y: number, alive: boolean) => {
      const i = y * state.width + x;
      if (i >= 0 && i < state.cells.length) {
        state.cells[i] = alive ? 1 : 0;
      }
    }),
    toggleCell: vi.fn(() => undefined),
    clear: vi.fn(() => state.cells.fill(0)),
    seed: vi.fn(() => state.cells.fill(1)),
    resize: vi.fn(() => undefined),
    getCells: vi.fn(() => state.cells),
    getWidth: vi.fn(() => state.width),
    getHeight: vi.fn(() => state.height)
  };
}

function createDeps(gol: GOLApi): { deps: AppDeps; renderer: WebGPURenderer } {
  const renderer: WebGPURenderer = {
    render: vi.fn(),
    resize: vi.fn(),
    destroy: vi.fn()
  };

  return {
    deps: {
      loadGOL: vi.fn(async () => gol),
      createWebGPURenderer: vi.fn(async () => renderer)
    },
    renderer
  };
}

describe('app controls', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    Object.defineProperty(navigator, 'gpu', {
      value: {},
      configurable: true
    });
  });

  afterEach(() => {
    vi.useRealTimers();
    document.body.innerHTML = '';
  });

  it('wires control buttons to GOL API', async () => {
    const root = document.createElement('div');
    document.body.appendChild(root);

    const gol = createMockGOL();
    const { deps, renderer } = createDeps(gol);

    await bootstrap(root, deps);

    const stepBtn = root.querySelector('#step-btn') as HTMLButtonElement;
    const randomBtn = root.querySelector('#random-btn') as HTMLButtonElement;
    const clearBtn = root.querySelector('#clear-btn') as HTMLButtonElement;

    stepBtn.click();
    randomBtn.click();
    clearBtn.click();

    expect(gol.init).toHaveBeenCalledWith(192, 108);
    expect(gol.step).toHaveBeenCalled();
    expect(gol.seed).toHaveBeenCalled();
    expect(gol.clear).toHaveBeenCalled();
    expect(renderer.render).toHaveBeenCalled();
  });

  it('runs tick loop while playing and stops on pause', async () => {
    const root = document.createElement('div');
    document.body.appendChild(root);

    const gol = createMockGOL();
    const { deps } = createDeps(gol);

    await bootstrap(root, deps);

    const playBtn = root.querySelector('#play-btn') as HTMLButtonElement;

    playBtn.click();
    vi.advanceTimersByTime(250);

    const callsAfterRun = (gol.step as unknown as { mock: { calls: unknown[] } }).mock.calls.length;
    expect(callsAfterRun).toBeGreaterThan(2);

    playBtn.click();
    vi.advanceTimersByTime(250);

    const callsAfterPause = (gol.step as unknown as { mock: { calls: unknown[] } }).mock.calls.length;
    expect(callsAfterPause).toBe(callsAfterRun);
  });
});
