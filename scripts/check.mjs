#!/usr/bin/env node
// Einziger Prüfpfad. `npm run check` = go vet ./... && go test ./...
// Ohne Go-Toolchain: statischer Fallback (nur Dateien/Struktur prüfen).
import { spawnSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';

const hasGo = spawnSync('go', ['version'], { stdio: 'ignore' }).status === 0;

function run(args) {
  console.log(`> go ${args.join(' ')}`);
  return spawnSync('go', args, { stdio: 'inherit' }).status === 0;
}

if (hasGo) {
  process.exit(run(['vet', './...']) && run(['test', './...']) ? 0 : 1);
}

console.warn('go nicht gefunden: statischer Fallback (kein vet/test).');
const problems = [];
for (const f of ['go.mod', 'main.go']) {
  if (!existsSync(f)) problems.push(`fehlt: ${f}`);
}
if (existsSync('go.mod') && !/^module\\s+\\S+/m.test(readFileSync('go.mod', 'utf8'))) {
  problems.push('go.mod ohne module-Zeile');
}
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log('statische Prüfung ok');
