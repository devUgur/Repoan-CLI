#!/usr/bin/env node
import { spawnSync } from 'node:child_process';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const action = process.argv[2] ?? 'check';

const goCommands = {
  check: ['go', 'test', './...'],
  test: ['go', 'test', './...'],
  lint: ['go', 'vet', './...'],
  build: ['go', 'build', './...'],
};

function fail(message) {
  console.error(`\u274c ${message}`);
  process.exit(1);
}

function goAvailable() {
  const probe = spawnSync('go', ['version'], { stdio: 'ignore' });
  return !probe.error;
}

function readJson(rel) {
  const file = join(root, rel);
  if (!existsSync(file)) fail(`${rel} fehlt`);
  try {
    JSON.parse(readFileSync(file, 'utf8'));
  } catch (error) {
    fail(`${rel} ist kein gültiges JSON: ${error.message}`);
  }
}

function goFilesIn(dir) {
  const files = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const abs = join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...goFilesIn(abs));
    } else if (entry.isFile() && entry.name.endsWith('.go')) {
      files.push(abs);
    }
  }
  return files;
}

function staticChecks() {
  readJson('package.json');
  readJson('.release-please-manifest.json');
  readJson('.repoan/baseline.json');

  const goMod = join(root, 'go.mod');
  if (!existsSync(goMod)) fail('go.mod fehlt');
  const goModContent = readFileSync(goMod, 'utf8');
  if (!/^module github\.com\/repoan\/repoan\s*$/m.test(goModContent)) {
    fail('go.mod: Modulpfad muss github.com/repoan/repoan sein');
  }

  const mainGo = join(root, 'main.go');
  if (!existsSync(mainGo)) fail('main.go fehlt');
  if (!/^package main\b/m.test(readFileSync(mainGo, 'utf8'))) {
    fail('main.go: package main fehlt');
  }

  for (const dir of ['cmd', 'internal']) {
    const abs = join(root, dir);
    if (!existsSync(abs)) fail(`${dir}/ fehlt`);
    if (goFilesIn(abs).length === 0) fail(`${dir}/ enthält keine .go-Dateien`);
  }
}

const command = goCommands[action];
if (!command) fail(`Unbekannte Aktion: ${action}`);

if (goAvailable()) {
  const result = spawnSync(command[0], command.slice(1), {
    stdio: 'inherit',
    cwd: root,
  });
  process.exit(result.status ?? 1);
}

staticChecks();
console.log(
  `\u2705 statische Prüfung bestanden (${action}); Go ist hier nicht verfügbar – echte Go-Prüfung läuft in CI.`,
);
