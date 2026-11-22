// What npm/scripts/packages.mjs writes. Run with: node --test 'npm/test/*.test.mjs'
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const script = fileURLToPath(new URL('../scripts/packages.mjs', import.meta.url));

function build() {
  const dir = mkdtempSync(join(tmpdir(), 'devdojo-packages-'));
  const fake = join(dir, 'devdojo');
  writeFileSync(fake, 'binary');
  const binaries = ['darwin-arm64', 'darwin-x64', 'linux-arm64', 'linux-x64', 'win32-x64'].flatMap((k) => ['--binary', k + '=' + fake]);
  execFileSync(process.execPath, [script, '--version', '1.2.3', '--out', join(dir, 'out'), ...binaries]);
  return join(dir, 'out');
}

test('devdojo depends on each platform package npm has, at the same version', () => {
  const out = build();
  const main = JSON.parse(readFileSync(join(out, 'devdojo', 'package.json'), 'utf8'));
  assert.equal(main.name, 'devdojo');
  assert.equal(main.version, '1.2.3');
  assert.deepEqual(main.optionalDependencies, {
    'devdojo-darwin-arm64': '1.2.3',
    'devdojo-darwin-x64': '1.2.3',
    'devdojo-linux-arm64': '1.2.3',
    'devdojo-linux-x64': '1.2.3',
  });
});

test('Windows is left out of npm until npm allows its name, even with its binary given', () => {
  const out = build();
  assert.equal(existsSync(join(out, 'devdojo-win32-x64')), false);
});
