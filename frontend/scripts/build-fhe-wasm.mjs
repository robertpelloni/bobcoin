// build-fhe-wasm.mjs — regenerates the Go-WASM FHE client build artifacts that
// are gitignored in public/ (see GoFheClient.js for why they are artifacts).
//
//   node scripts/build-fhe-wasm.mjs      (or: npm run build:fhe)
//
// Produces:
//   public/fhe.wasm      — the go-fhe browser client (lattigo BGV, ~12.5 MB)
//   public/wasm_exec.js  — Go's js/wasm runtime (copied from the local Go install)
//
// Requires a local Go toolchain. The artifacts are reproducible and never committed.
import { execSync } from 'node:child_process';
import { copyFileSync, existsSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const frontendDir = resolve(here, '..');
const repoRoot = resolve(frontendDir, '..');
const goFheDir = join(repoRoot, 'go-fhe');
const publicDir = join(frontendDir, 'public');

// 1. Cross-compile the go-fhe/wasm package to js/wasm. Must run inside the
//    go-fhe module (its own go.mod) or Go can't resolve the main package.
console.log('building go-fhe/wasm -> js/wasm ...');
// -ldflags='-s -w' strips the Go symbol table + DWARF debug info from the WASM.
// The saving is marginal (the bulk is the lattigo library itself) but free; the
// round-trip is verified unchanged.
execSync('go build -ldflags="-s -w" -o "' + join(publicDir, 'fhe.wasm') + '" ./wasm', {
    cwd: goFheDir,
    stdio: 'inherit',
    env: { ...process.env, GOOS: 'js', GOARCH: 'wasm' },
});

// 2. Copy Go's wasm_exec.js runtime. Locate GOROOT via `go env GOROOT` so this
//    works regardless of the Go install path.
const goroot = execSync('go env GOROOT').toString().trim();
const wasmExec = join(goroot, 'lib', 'wasm', 'wasm_exec.js');
if (!existsSync(wasmExec)) {
    console.error('wasm_exec.js not found at', wasmExec);
    process.exit(1);
}
copyFileSync(wasmExec, join(publicDir, 'wasm_exec.js'));

console.log('done: public/fhe.wasm + public/wasm_exec.js regenerated');
