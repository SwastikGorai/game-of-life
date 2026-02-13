import { loadGOL, type GOLApi } from './gol-api';
import { createWebGPURenderer, UnsupportedWebGPUError, type WebGPURenderer } from './renderer/webgpu';

const DEFAULT_BOARD_WIDTH = 192;
const DEFAULT_BOARD_HEIGHT = 108;
const DEFAULT_SPEED_MS = 80;
const DEFAULT_RANDOM_PROBABILITY = 0.33;
const MIN_SPEED_MS = 20;
const MAX_SPEED_MS = 500;

type DrawMode = 'alive' | 'dead' | null;

export interface AppDeps {
  loadGOL: () => Promise<GOLApi>;
  createWebGPURenderer: (canvas: HTMLCanvasElement) => Promise<WebGPURenderer>;
}

function htmlEscape(input: string): string {
  return input
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#039;');
}

function renderError(root: HTMLElement, title: string, detail: string, retryable: boolean, onRetry: (() => void) | null): void {
  root.innerHTML = `
    <div class="fallback">
      <h1>${htmlEscape(title)}</h1>
      <p>${htmlEscape(detail)}</p>
      <p>WebGPU requires HTTPS (or localhost) and an up-to-date browser GPU stack.</p>
      ${retryable ? '<button id="retry-btn" type="button">Retry</button>' : ''}
    </div>
  `;

  if (retryable && onRetry) {
    const retryButton = root.querySelector('#retry-btn');
    if (retryButton instanceof HTMLButtonElement) {
      retryButton.addEventListener('click', onRetry);
    }
  }
}

function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value));
}

function getCellFromPointer(event: PointerEvent, canvas: HTMLCanvasElement, width: number, height: number): [number, number] | null {
  const rect = canvas.getBoundingClientRect();
  if (rect.width <= 0 || rect.height <= 0) {
    return null;
  }

  const relX = event.clientX - rect.left;
  const relY = event.clientY - rect.top;
  if (relX < 0 || relY < 0 || relX >= rect.width || relY >= rect.height) {
    return null;
  }

  const x = clamp(Math.floor((relX / rect.width) * width), 0, width - 1);
  const y = clamp(Math.floor((relY / rect.height) * height), 0, height - 1);
  return [x, y];
}

export async function bootstrap(
  root: HTMLElement,
  deps: AppDeps = {
    loadGOL,
    createWebGPURenderer
  }
): Promise<void> {
  if (!('gpu' in navigator)) {
    renderError(
      root,
      'WebGPU Not Available',
      'This browser does not support WebGPU. Try Chrome/Edge 121+ or Safari Technology Preview with WebGPU enabled.',
      false,
      null
    );
    return;
  }

  root.innerHTML = `
    <div class="app-shell">
      <header class="app-header">
        <h1>Conway's Game of Life</h1>
        <p>Go/WASM simulation with WebGPU rendering</p>
      </header>
      <section class="controls" aria-label="simulation controls">
        <button id="play-btn" type="button">Play</button>
        <button id="step-btn" type="button">Step (N)</button>
        <button id="random-btn" type="button">Random (R)</button>
        <button id="clear-btn" type="button">Clear (C)</button>
        <label class="speed-control" for="speed-input">
          Speed
          <input id="speed-input" type="range" min="${MIN_SPEED_MS}" max="${MAX_SPEED_MS}" value="${DEFAULT_SPEED_MS}" />
          <span id="speed-value">${DEFAULT_SPEED_MS}ms</span>
        </label>
      </section>
      <section class="canvas-wrap">
        <canvas id="gol-canvas" aria-label="game grid"></canvas>
      </section>
      <footer class="app-footer">
        <p>Mouse: left drag paints alive, right drag paints dead | Space play/pause | +/- speed</p>
      </footer>
    </div>
  `;

  const canvas = root.querySelector('#gol-canvas');
  const playBtn = root.querySelector('#play-btn');
  const stepBtn = root.querySelector('#step-btn');
  const randomBtn = root.querySelector('#random-btn');
  const clearBtn = root.querySelector('#clear-btn');
  const speedInput = root.querySelector('#speed-input');
  const speedValue = root.querySelector('#speed-value');

  if (!(canvas instanceof HTMLCanvasElement) ||
      !(playBtn instanceof HTMLButtonElement) ||
      !(stepBtn instanceof HTMLButtonElement) ||
      !(randomBtn instanceof HTMLButtonElement) ||
      !(clearBtn instanceof HTMLButtonElement) ||
      !(speedInput instanceof HTMLInputElement) ||
      !(speedValue instanceof HTMLSpanElement)) {
    throw new Error('App mount failed due to missing DOM elements');
  }

  let gol: GOLApi;
  let renderer: WebGPURenderer;

  try {
    gol = await deps.loadGOL();
    renderer = await deps.createWebGPURenderer(canvas);
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    const unsupported = err instanceof UnsupportedWebGPUError;
    renderError(root, unsupported ? 'WebGPU Not Available' : 'Failed To Start Renderer', message, !unsupported, () => {
      bootstrap(root, deps).catch(console.error);
    });
    return;
  }

  let width = DEFAULT_BOARD_WIDTH;
  let height = DEFAULT_BOARD_HEIGHT;
  let running = false;
  let speedMs = DEFAULT_SPEED_MS;
  let tickTimer: ReturnType<typeof setInterval> | null = null;
  let drawMode: DrawMode = null;

  function renderNow(): void {
    renderer.render(gol.getCells(), width, height);
  }

  function stopLoop(): void {
    if (tickTimer !== null) {
      clearInterval(tickTimer);
      tickTimer = null;
    }
  }

  function startLoop(): void {
    stopLoop();
    tickTimer = setInterval(() => {
      gol.step();
      renderNow();
    }, speedMs);
  }

  function setRunning(next: boolean): void {
    running = next;
    playBtn.textContent = running ? 'Pause' : 'Play';
    if (running) {
      startLoop();
    } else {
      stopLoop();
    }
  }

  function updateSpeed(nextSpeed: number): void {
    speedMs = clamp(nextSpeed, MIN_SPEED_MS, MAX_SPEED_MS);
    speedInput.value = String(speedMs);
    speedValue.textContent = `${speedMs}ms`;
    if (running) {
      startLoop();
    }
  }

  function randomize(): void {
    const seed = Date.now() & 0x7fffffff;
    gol.seed(DEFAULT_RANDOM_PROBABILITY, seed);
    renderNow();
  }

  function paintPointer(event: PointerEvent, mode: Exclude<DrawMode, null>): void {
    const cell = getCellFromPointer(event, canvas, width, height);
    if (!cell) {
      return;
    }
    gol.setCell(cell[0], cell[1], mode === 'alive');
    if (!running) {
      renderNow();
    }
  }

  canvas.addEventListener('contextmenu', (event) => {
    event.preventDefault();
  });

  canvas.addEventListener('pointerdown', (event) => {
    if (event.button === 0) {
      drawMode = 'alive';
    } else if (event.button === 2) {
      drawMode = 'dead';
    } else {
      return;
    }

    canvas.setPointerCapture(event.pointerId);
    paintPointer(event, drawMode);
  });

  canvas.addEventListener('pointermove', (event) => {
    if (!drawMode) {
      return;
    }
    paintPointer(event, drawMode);
  });

  canvas.addEventListener('pointerup', () => {
    drawMode = null;
  });

  canvas.addEventListener('pointercancel', () => {
    drawMode = null;
  });

  playBtn.addEventListener('click', () => {
    setRunning(!running);
  });

  stepBtn.addEventListener('click', () => {
    gol.step();
    renderNow();
  });

  randomBtn.addEventListener('click', () => {
    randomize();
  });

  clearBtn.addEventListener('click', () => {
    setRunning(false);
    gol.clear();
    renderNow();
  });

  speedInput.addEventListener('input', () => {
    updateSpeed(Number(speedInput.value));
  });

  window.addEventListener('resize', () => {
    renderer.resize();
    renderNow();
  });

  window.addEventListener('keydown', (event) => {
    const target = event.target;
    if (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) {
      return;
    }

    switch (event.key.toLowerCase()) {
      case ' ':
        event.preventDefault();
        setRunning(!running);
        return;
      case 'n':
        gol.step();
        renderNow();
        return;
      case 'r':
        randomize();
        return;
      case 'c':
        setRunning(false);
        gol.clear();
        renderNow();
        return;
      case '+':
      case '=':
        updateSpeed(speedMs - 10);
        return;
      case '-':
      case '_':
        updateSpeed(speedMs + 10);
        return;
      default:
        return;
    }
  });

  gol.init(width, height);
  updateSpeed(DEFAULT_SPEED_MS);
  renderNow();
}
