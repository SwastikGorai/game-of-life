import { __resetWasmForTests, loadGOL, type GOLApi } from './gol-api';

function makeAPI(): GOLApi {
  return {
    init: () => undefined,
    step: () => undefined,
    setCell: () => undefined,
    toggleCell: () => undefined,
    clear: () => undefined,
    seed: () => undefined,
    resize: () => undefined,
    getCells: () => new Uint8Array(1),
    getWidth: () => 1,
    getHeight: () => 1
  };
}

describe('loadGOL', () => {
  afterEach(() => {
    __resetWasmForTests();
  });

  it('returns existing global API when available', async () => {
    const api = makeAPI();
    (globalThis as typeof globalThis & { GOL?: GOLApi }).GOL = api;

    const got = await loadGOL();
    expect(got).toBe(api);
  });

  it('rejects invalid global API shape', async () => {
    (globalThis as typeof globalThis & { GOL?: Partial<GOLApi> }).GOL = {
      init: () => undefined
    };

    await expect(loadGOL()).rejects.toThrow('WASM API is missing method');
  });
});
