// Validate the generated Pages artifact without requiring a local HTTP server.
import assert from 'node:assert/strict';
import { readFile, access } from 'node:fs/promises';

for (const file of [
  'index.html',
  'site.css',
  'site.js',
  'wasm_exec.js',
  'booba/booba.js',
  'ntwebterm/ntwebterm.js',
  'ntwebterm/ghostty-vt.wasm',
  'LICENSE',
  'THIRD_PARTY_NOTICES.md',
]) {
  await access(`web/${file}`);
}

const runtimeNotices = (await readFile('web/ntwebterm/THIRD-PARTY-NOTICES.txt', 'utf8')).trim();
const notices = await readFile('web/THIRD_PARTY_NOTICES.md', 'utf8');
assert.ok(runtimeNotices && notices.includes(runtimeNotices), 'site notices include the bundled ntwebterm licenses');

for (const demo of ['editor', 'subgraphs', 'mcp']) {
  const bytes = await readFile(`web/demos/${demo}.wasm`);
  assert.deepEqual([...bytes.subarray(0, 4)], [0, 97, 115, 109], `${demo}: WASM header`);
  assert.ok(WebAssembly.validate(bytes), `${demo}: valid WASM`);
}

const html = await readFile('web/index.html', 'utf8');
assert.ok(html.includes('id="source"'), 'demo source link present');
for (const [, path] of html.matchAll(/(?:src|href)="([^"?#]+)"/g)) {
  if (/^(https?:|\.\/)/.test(path)) continue;
  await access(`web/${path}`);
}
for (const name of ['editor', 'grid', 'subgraphs', 'mcp']) {
  assert.ok(html.includes(`data-demo="${name}"`), `${name}: navigation`);
}
for (const examplePath of ['examples/editor', 'examples/subgraphs', 'examples/mcp']) {
  await access(examplePath);
}

console.log('Site links, booba/ntwebterm runtime assets, notices, and three WASM binaries verified.');
