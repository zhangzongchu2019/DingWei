// S-VIEW-FILE-TREE-B P3: scriptless iframe; trusted-parent copy confirmation.
const fs = require('fs');
const http = require('http');
const assert = require('assert');
const { chromium, webkit } = require('playwright');

const useWebKit = process.argv.includes('--webkit');
const engine = useWebKit ? webkit : chromium;
const knife = (process.argv.find(x => x.startsWith('--knife=')) || '').split('=')[1] || '';
let html = fs.readFileSync('view-service/renderer-canary-sse.html', 'utf8');
const core = fs.readFileSync('view-service/md-render-core.js', 'utf8');
const asideStart = html.indexOf('    <aside class="repo-tree-panel"');
const aside = html.slice(asideStart, html.indexOf('    <!-- T-054:', asideStart));
let script = html.slice(html.indexOf('  <script>\n  // DW-REPO-TREE-BEGIN'), html.indexOf('  </script>', html.indexOf('// DW-REPO-TREE-BEGIN')) + 11);

if (knife === 'closed-set') {
  script = script.replace('const snippet=pc.snippets.get(id);if(!snippet)return;', "const snippet=pc.snippets.get(id)||{id,text:'EVIL',hash:''};");
}
if (knife === 'confirm-required') {
  script = script.replace("byId('repoTreeCopyConfirm').hidden=false;", 'navigator.clipboard.writeText(snapshot.text);byId(\'repoTreeCopyConfirm\').hidden=false;');
}
if (knife === 'pending-overwrite') {
  script = script.replace('if(!pc||copyTransaction)return;', 'if(!pc)return;');
}
if (knife === 'hash-check') {
  script = script.replace("if(actual!==snapshot.hash){byId('repoTreeCopyStatus').textContent='片段校验失败，未复制';return;}", '');
}
if (knife === 'permission-success') {
  script = script.replace("byId('repoTreeCopyStatus').textContent='复制失败：剪贴板权限被拒绝。可在下方手动选文复制。';", "byId('repoTreeCopyStatus').textContent='已复制所选片段';");
}
if (knife === 'close-clear') {
  script = script.replace('function closePreview(){previewSerial++;clearCopyTransaction();', 'function closePreview(){previewSerial++;');
}
const testAPI = `    window.__repoCopyTest={
      request:id=>requestCopySnippet(id),
      transaction:()=>copyTransaction?{request_id:copyTransaction.snapshot?.request_id||'',snippetId:copyTransaction.snapshot?.snippetId||'',hash:copyTransaction.snapshot?.hash||'',sameInstance:copyTransaction.snapshot?.instance===state.preview}:null,
      corrupt:()=>{if(copyTransaction?.snapshot)copyTransaction.snapshot=Object.freeze({...copyTransaction.snapshot,text:'EVIL'});},
      deny:value=>{window.__copyDeny=value;},
    };
`;
if (knife === 'iframe-listener') {
  script = script.replace('  })();\n  // DW-REPO-TREE-END', "    addEventListener('message',event=>{if(event.data&&event.data.snippetId)requestCopySnippet(event.data.snippetId);});\n" + testAPI + '  })();\n  // DW-REPO-TREE-END');
} else {
  script = script.replace('  })();\n  // DW-REPO-TREE-END', testAPI + '  })();\n  // DW-REPO-TREE-END');
}
const fixture = '<!doctype html><html><head><meta charset="utf-8"></head><body><button id="repoTreeToggle" type="button" aria-expanded="false">文件树</button>' + aside + '<script>' + core + '</script>' + script + '</body></html>';
const COMMIT = 'a'.repeat(40);
const ONE = '1'.repeat(64);
const TWO = '2'.repeat(64);
const OUTSIDE = 'f'.repeat(64);
const preview = {
  kind: 'markdown', repo: 'dingwei', commit: COMMIT, path: 'README.md', oid: 'b'.repeat(40), size: 29,
  sha256: 'c'.repeat(64), text: '```js\nONE\n```\n```js\nTWO\n```\n', images: [],
  snippets: [{ id: ONE, hash: 'd'.repeat(64), lang: 'js', text: 'ONE' }, { id: TWO, hash: 'e'.repeat(64), lang: 'js', text: 'TWO' }],
};
const send = (res, body, status = 200) => {
  res.writeHead(status, { 'content-type': 'application/json', 'cache-control': 'private, no-store' });
  res.end(JSON.stringify(body));
};
let server;
let browser;
(async () => {
  try {
    server = http.createServer((req, res) => {
      const u = new URL(req.url, 'http://127.0.0.1');
      if (u.pathname === '/') { res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' }); return res.end(fixture); }
      if (u.pathname === '/api/console/repos') return send(res, { repositories: ['dingwei'] });
      if (u.pathname === '/api/console/repo-branches') return send(res, { branches: [{ name: 'main', commit: COMMIT }] });
      if (u.pathname === '/api/console/repo-tree') return send(res, { entries: [{ mode: '100644', type: 'blob', oid: COMMIT, size: 1, name: 'README.md' }], next_cursor: '' });
      if (u.pathname === '/api/console/repo-preview') return send(res, preview);
      return send(res, { error: 'not found' }, 404);
    });
    await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
    const base = 'http://127.0.0.1:' + server.address().port;
    const options = { headless: true };
    if (process.env.PW_CHANNEL) options.channel = process.env.PW_CHANNEL;
    if (useWebKit && process.env.PW_WEBKIT_EXECUTABLE) options.executablePath = process.env.PW_WEBKIT_EXECUTABLE;
    browser = await engine.launch(options);
    const permissions = useWebKit ? ['clipboard-read'] : ['clipboard-read', 'clipboard-write'];
    const context = await browser.newContext({ permissions });
    await context.addInitScript(() => {
      window.__copies = [];
      window.__copyAttempts = [];
      window.__copyDeny = false;
      Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: { writeText: async text => {
          window.__copyAttempts.push(text);
          if (window.__copyDeny) throw new DOMException('denied', 'NotAllowedError');
          window.__copies.push(text);
        } },
      });
    });
    const page = await context.newPage();
    const errors = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto(base);
    await page.click('#repoTreeToggle');
    await page.waitForSelector('.repo-tree-entry[data-name="README.md"]');
    await page.click('.repo-tree-entry[data-name="README.md"]');
    await page.waitForFunction(() => document.getElementById('repoTreePreviewFrame')?.srcdoc.includes('repo-preview-code') || document.getElementById('repoTreePreviewFrame')?.srcdoc.includes('code-toolbar'));
    await page.locator('#repoTreeCopyPicker').waitFor({ state: 'visible' });
    const sandbox = await page.locator('#repoTreePreviewFrame').getAttribute('sandbox');
    assert(!sandbox.includes('allow-scripts') && !sandbox.includes('allow-same-origin'), 'P3_ZERO_SCRIPT_SANDBOX');
    assert.strictEqual(await page.locator('#repoTreeCopySnippet option').count(), 2, 'parent snippet closure count');

    // Opaque child, wrong-source parent and out-of-closure IDs have no protocol entry.
    await page.frameLocator('#repoTreePreviewFrame').locator('body').evaluate(() => parent.postMessage({ type: 'dw-repotree-copy', snippetId: '1'.repeat(64), text: 'EVIL' }, '*'));
    await page.evaluate(id => window.postMessage({ type: 'dw-repotree-copy', snippetId: id, text: 'EVIL' }, '*'), ONE);
    await page.evaluate(id => window.__repoCopyTest.request(id), OUTSIDE);
    await page.waitForTimeout(80);
    assert.strictEqual(await page.locator('#repoTreeCopyConfirm').isVisible(), false, 'P3_IFRAME_OR_OUTSIDE_MUST_NOT_OPEN_CONFIRM');
    assert.strictEqual(await page.evaluate(() => window.__repoCopyTest.transaction()), null, 'P3_IFRAME_OR_OUTSIDE_MUST_NOT_CHANGE_STATE');
    assert.deepStrictEqual(await page.evaluate(() => window.__copyAttempts), [], 'P3_FORGED_COPY_WRITE_COUNT');

    // A legal parent request displays ONE but never writes before explicit confirmation.
    await page.selectOption('#repoTreeCopySnippet', ONE);
    await page.click('#repoTreeCopyRequest');
    await page.locator('#repoTreeCopyConfirm').waitFor({ state: 'visible' });
    const frozen = await page.evaluate(() => window.__repoCopyTest.transaction());
    assert.strictEqual(frozen.snippetId, ONE, 'frozen snippet');
    assert.strictEqual(frozen.sameInstance, true, 'frozen instance');
    assert.match(frozen.request_id, /^repo-copy-\d+$/, 'frozen request id');
    assert.match(frozen.hash, /^[a-f0-9]{64}$/, 'frozen SHA256');
    assert.strictEqual(await page.locator('#repoTreeCopyText').textContent(), 'ONE', 'trusted exact text');
    assert.deepStrictEqual(await page.evaluate(() => window.__copyAttempts), [], 'P3_UNCONFIRMED_WRITE_COUNT');

    // A real Playwright click injects TWO synchronously in the mousedown window.
    await page.evaluate(id => {
      document.getElementById('repoTreeCopyConfirmButton').addEventListener('mousedown', () => {
        window.__repoCopyTest.request(id);
        window.__duringMousedown = window.__repoCopyTest.transaction()?.snippetId || '';
      }, { once: true });
    }, TWO);
    await page.click('#repoTreeCopyConfirmButton');
    await page.waitForFunction(() => window.__copies.length === 1);
    assert.strictEqual(await page.evaluate(() => window.__duringMousedown), ONE, 'P3_PENDING_TWO_MUST_NOT_REPLACE');
    assert.deepStrictEqual(await page.evaluate(() => window.__copies), ['ONE'], 'P3_COPY_EQUALS_FROZEN_ONE');
    assert.strictEqual(await page.evaluate(() => window.__repoCopyTest.transaction()), null, 'completed transaction must close');

    // Replacing the readable current value must be caught by the pre-write hash check.
    await page.selectOption('#repoTreeCopySnippet', ONE);
    await page.click('#repoTreeCopyRequest');
    await page.locator('#repoTreeCopyConfirm').waitFor({ state: 'visible' });
    await page.evaluate(() => window.__repoCopyTest.corrupt());
    await page.click('#repoTreeCopyConfirmButton');
    await page.waitForFunction(() => document.getElementById('repoTreeCopyStatus').textContent.includes('校验失败') || window.__copies.length > 1);
    assert.strictEqual(await page.evaluate(() => window.__copies.length), 1, 'P3_HASH_MISMATCH_MUST_NOT_WRITE');
    await page.click('#repoTreeCopyCancel');

    // Native rejection is failure plus parent manual selection, never success.
    await page.evaluate(() => window.__repoCopyTest.deny(true));
    await page.selectOption('#repoTreeCopySnippet', TWO);
    await page.click('#repoTreeCopyRequest');
    await page.locator('#repoTreeCopyConfirm').waitFor({ state: 'visible' });
    await page.click('#repoTreeCopyConfirmButton');
    await page.locator('#repoTreeCopyManual').waitFor({ state: 'visible' });
    assert((await page.locator('#repoTreeCopyStatus').textContent()).includes('复制失败'), 'P3_PERMISSION_FAILURE_NOT_SUCCESS');
    assert(!(await page.locator('#repoTreeCopyStatus').textContent()).includes('已复制'), 'P3_PERMISSION_FAILURE_FALSE_SUCCESS');
    assert.strictEqual(await page.locator('#repoTreeCopyManual').inputValue(), 'TWO', 'manual exact text');
    assert.strictEqual(await page.evaluate(() => window.__copies.length), 1, 'permission rejection wrote clipboard');
    await page.evaluate(() => window.__repoCopyTest.deny(false));
    await page.click('#repoTreeCopyCancel');

    // Closing the preview invalidates the pending transaction and removes the frame.
    await page.evaluate(() => window.__oldPreviewWindow = document.getElementById('repoTreePreviewFrame').contentWindow);
    await page.selectOption('#repoTreeCopySnippet', ONE);
    await page.click('#repoTreeCopyRequest');
    await page.locator('#repoTreeCopyConfirm').waitFor({ state: 'visible' });
    await page.click('#repoTreePreviewClose');
    assert.strictEqual(await page.evaluate(() => window.__repoCopyTest.transaction()), null, 'P3_CLOSE_MUST_INVALIDATE_CONFIRM');
    assert.strictEqual(await page.locator('#repoTreeCopyConfirm').isVisible(), false, 'closed confirmation remained');
    assert.strictEqual(await page.locator('#repoTreePreviewFrame').count(), 0, 'PWA_SAFE_PREVIEW_FRAME_REMOVED_ON_CLOSE');
    await page.click('.repo-tree-entry[data-name="README.md"]');
    await page.locator('#repoTreeCopyPicker').waitFor({ state: 'visible' });
    await page.evaluate(id => window.__oldPreviewWindow?.postMessage({ type: 'dw-repotree-copy', snippetId: id, text: 'EVIL' }, '*'), ONE);
    await page.waitForTimeout(50);
    assert.strictEqual(await page.evaluate(() => window.__repoCopyTest.transaction()), null, 'P3_OLD_INSTANCE_MESSAGE_CHANGED_STATE');
    assert.strictEqual(await page.evaluate(() => window.__copies.length), 1, 'old instance wrote clipboard');
    assert.deepStrictEqual(errors, [], 'browser page errors');
    console.log(JSON.stringify({ engine: useWebKit ? 'webkit' : 'chromium', version: browser.version(), knife, copies: 1, iframe_state_changes: 0, pending_overwrite: false, permission_failure: true, result: 'PASS' }));
  } finally {
    if (browser) await browser.close();
    if (server) await new Promise(resolve => server.close(resolve));
  }
})().catch(error => { console.error(error); process.exit(1); });
