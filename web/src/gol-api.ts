export interface GOLApi {
  init(width: number, height: number): void;
  step(): void;
  setCell(x: number, y: number, alive: boolean): void;
  toggleCell(x: number, y: number): void;
  clear(): void;
  seed(probability: number, seed: number): void;
  resize(width: number, height: number, center: boolean): void;
  getCells(): Uint8Array;
  getWidth(): number;
  getHeight(): number;
}

type GlobalWithWasm = typeof globalThis & {
  Go?: new () => {
    importObject: WebAssembly.Imports;
    run(instance: WebAssembly.Instance): void;
  };
  GOL?: Partial<GOLApi>;
};

let golPromise: Promise<GOLApi> | null = null;

function assertGOL(api: Partial<GOLApi> | undefined): asserts api is GOLApi {
  if (!api) {
    throw new Error('WASM runtime did not expose globalThis.GOL');
  }
  const required: (keyof GOLApi)[] = [
    'init',
    'step',
    'setCell',
    'toggleCell',
    'clear',
    'seed',
    'resize',
    'getCells',
    'getWidth',
    'getHeight'
  ];
  for (const key of required) {
    if (typeof api[key] !== 'function') {
      throw new Error(`WASM API is missing method: ${String(key)}`);
    }
  }
}

function loadScript(src: string): Promise<void> {
  const existing = document.querySelector(`script[data-wasm-exec=\"${src}\"]`);
  if (existing) {
    return Promise.resolve();
  }

  return new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.src = src;
    script.async = true;
    script.dataset.wasmExec = src;
    script.onload = () => resolve();
    script.onerror = () => reject(new Error(`Failed to load script: ${src}`));
    document.head.appendChild(script);
  });
}

async function instantiateWasm(go: { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): void }): Promise<void> {
  const response = await fetch('/game_of_life.wasm');
  if (!response.ok) {
    throw new Error(`Unable to fetch WASM binary: ${response.status} ${response.statusText}`);
  }

  let instance: WebAssembly.Instance;
  if ('instantiateStreaming' in WebAssembly) {
    const result = await WebAssembly.instantiateStreaming(response, go.importObject);
    instance = result.instance;
  } else {
    const bytes = await response.arrayBuffer();
    const result = await WebAssembly.instantiate(bytes, go.importObject);
    instance = result.instance;
  }

  go.run(instance);
}

function waitForGOL(glob: GlobalWithWasm, timeoutMs: number): Promise<GOLApi> {
  const start = Date.now();
  return new Promise((resolve, reject) => {
    const tick = () => {
      try {
        assertGOL(glob.GOL);
        resolve(glob.GOL);
        return;
      } catch {
        if (Date.now() >= start+timeoutMs) {
          reject(new Error('Timed out waiting for globalThis.GOL'));
          return;
        }
        setTimeout(tick, 16);
      }
    };
    tick();
  });
}

export async function loadGOL(glob: GlobalWithWasm = globalThis as GlobalWithWasm): Promise<GOLApi> {
  if (glob.GOL) {
    assertGOL(glob.GOL);
    return glob.GOL;
  }

  if (golPromise) {
    return golPromise;
  }

  golPromise = (async () => {
    await loadScript('/wasm_exec.js');
    if (!glob.Go) {
      throw new Error('Go WASM runtime (Go) was not found after loading wasm_exec.js');
    }

    const go = new glob.Go();
    await instantiateWasm(go);
    return waitForGOL(glob, 2500);
  })();

  return golPromise;
}

export function __resetWasmForTests(glob: GlobalWithWasm = globalThis as GlobalWithWasm): void {
  golPromise = null;
  delete glob.GOL;
}
