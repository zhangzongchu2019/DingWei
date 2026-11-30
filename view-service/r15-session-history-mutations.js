// Confirm the history order and scroll-position assertions each detect its own regression.
const assert = require('assert');
const { spawnSync } = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');

const root = __dirname;
const source = fs.readFileSync(path.join(root, 'renderer-canary-sse.html'), 'utf8');
const cases = [
  {name:'drop_short_page_gesture_escape',from:'if (!gesture) return;',to:'return; /* mutant: no escape for a short page */',expected:'upward gesture on a short or empty history page must load older records'},
  {name:'drop_retry_gesture_latch',from:'if(before)historyRetryNeedsGesture=true;',to:'/* mutant: remove gesture latch */',expected:'history failure must not retry without another gesture'},
  {name:'drop_top_sentinel_observation',from:'if (first) historyObserver.observe(first);',to:'/* mutant: omit top sentinel observation */',expected:'automatic top sentinel must request older history',args:['--automatic-sentinel-only']},
  {
    name: 'drop_history_node_move',
    patches: [
      ['    function placeTimelineNode(node, fallbackBefore = null) {\n', '    function placeTimelineNode(node, fallbackBefore = null) {\n      if (historyApplying) { timeline.appendChild(node); return; } // mutant: omit history timestamp positioning\n'],
      ['        for (const node of added) placeTimelineNode(node);', '        /* mutant: omit history node reposition */'],
    ],
    expected: 'timeline order invalid:',
  },
  {
    name: 'drop_scroll_anchor_correction',
    from: 'if (anchor && Number.isFinite(anchorTop)) timeline.scrollTop += anchor.getBoundingClientRect().top - anchorTop;',
    to: '/* mutant: omitted scrollTop anchor correction */',
    expected: 'scroll anchor shifted',
  },
  {
    name: 'restore_live_eviction_during_paged_history',
    from: 'if (historyWindowExpanded && !timelineAtBottom) return;',
    to: '/* mutant: permit oldest-first eviction while reader is in history */',
    expected: 'post-live history prefix was evicted:',
  },
];

const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'r15-history-mutants-'));
try {
  for (const test of cases) {
    let mutated = source;
    for (const [from, to] of test.patches || [[test.from, test.to]]) {
      assert.strictEqual(mutated.split(from).length - 1, 1, `${test.name}: source anchor count for ${from}`);
      mutated = mutated.replace(from, to);
    }
    const override = path.join(temp, `${test.name}.html`);
    fs.writeFileSync(override, mutated);
    const probeArgs=[path.join(root,'r15-session-history-browser-regression.js'),...(test.args||[])];
    function originalProbe(phase){
      const env={...process.env};delete env.RENDERER_OVERRIDE;
      const r=spawnSync(process.execPath,probeArgs,{cwd:path.dirname(root),encoding:'utf8',timeout:30000,env});
      assert.strictEqual(r.status,0,`${test.name}: ${phase} failed\n${r.stdout||''}${r.stderr||''}`);
      console.log(`PASS ${phase}=${test.name} rc=0`);
    }
    if(test.args)originalProbe('baseline');
    const result = spawnSync(process.execPath, probeArgs, {
      cwd: path.dirname(root), encoding: 'utf8', timeout: 30000,
      env: { ...process.env, RENDERER_OVERRIDE: override },
    });
    const output = `${result.stdout || ''}${result.stderr || ''}`;
    assert.notStrictEqual(result.status, 0, `${test.name}: mutant unexpectedly passed\n${output}`);
    assert.ok(output.includes(test.expected), `${test.name}: wrong assertion failed\n${output}`);
    console.log(`PASS mutant=${test.name} rc=${result.status} red_at="${test.expected}"`);
    if(test.args)originalProbe('restored');
  }
} finally {
  fs.rmSync(temp, { recursive: true, force: true });
}
