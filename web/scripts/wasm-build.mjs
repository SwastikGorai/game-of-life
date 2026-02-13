import { mkdir, copyFile } from 'node:fs/promises';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawn } from 'node:child_process';

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);
const webDir = resolve(__dirname, '.');
const publicDir = resolve(webDir, 'public');
const repoRoot = resolve(webDir, '..');

function run(command, args, options = {}) {
  return new Promise((resolvePromise, reject) => {
    const child = spawn(command, args, {
      stdio: 'inherit',
      shell: false,
      ...options
    });

    child.on('error', reject);
    child.on('close', (code) => {
      if (code === 0) {
        resolvePromise(undefined);
      } else {
        reject(new Error(`${command} ${args.join(' ')} failed with exit code ${code ?? 'unknown'}`));
      }
    });
  });
}

async function getGoRoot() {
  let output = '';
  await new Promise((resolvePromise, reject) => {
    const child = spawn('go', ['env', 'GOROOT'], { shell: false });

    child.stdout.on('data', (chunk) => {
      output += String(chunk);
    });
    child.stderr.pipe(process.stderr);

    child.on('error', reject);
    child.on('close', (code) => {
      if (code === 0) {
        resolvePromise(undefined);
      } else {
        reject(new Error(`go env GOROOT failed with exit code ${code ?? 'unknown'}`));
      }
    });
  });

  const goroot = output.trim();
  if (!goroot) {
    throw new Error('go env GOROOT returned an empty path');
  }
  return goroot;
}

async function main() {
  await mkdir(publicDir, { recursive: true });

  const goroot = await getGoRoot();
  const wasmExecSrc = resolve(goroot, 'lib', 'wasm', 'wasm_exec.js');
  const wasmExecDst = resolve(publicDir, 'wasm_exec.js');
  await copyFile(wasmExecSrc, wasmExecDst);

  await run(
    'go',
    ['build', '-o', resolve(publicDir, 'game_of_life.wasm'), '../cmd/game-of-life-wasm'],
    {
      cwd: webDir,
      env: {
        ...process.env,
        GOOS: 'js',
        GOARCH: 'wasm'
      }
    }
  );

  console.log('Built web/public/game_of_life.wasm and web/public/wasm_exec.js');
}

main().catch((err) => {
  console.error(err.message);
  process.exit(1);
});
