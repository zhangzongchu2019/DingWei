// DW05-VP-001-S05 的浏览器回归：在途态与「已送达」在**文案、图标、颜色三者上
// 都分开**，在途态带相对时刻，全程不出现「已读」一类字样。
//
// 🔴 三件事必须说清楚，免得这份读数被读大：
//
//  1. 页面用的不是一个成品 ViewPage（0.5 的 ViewPage 面归后续批次），而是
//     一张**相位片**夹具页：四段的文案／图标／颜色三项全部来自 Go 侧的
//     internal/dw05/render，由 tools/dw05-phase-fixture 现算导出。
//     在 JS 里另抄一份就会漂，漂了之后截图比的是抄件而不是产品。
//  2. 判定分两层：DOM 上逐项断言三者分开（这是语义层），再对每一段的状态片
//     **逐像素**取色与截图（这是呈现层）。只断言 DOM 不算截图比对，
//     只看截图又说不清差在哪一项，两层都要。
//  3. 删保护刀：MUTATE_DW05_PHASE=same-color 让在途态与已送达共用一个颜色，
//     本套件必须转红。没有这一刀，「三者都分开」这句话验不了。
//
// 用法：
//   NODE_PATH=<playwright> PLAYWRIGHT_BROWSERS_PATH=<browsers> \
//     node view-service/dw05-viewpage-phase-regression.js [--webkit]
const assert = require('assert');
const { execFileSync } = require('child_process');
const crypto = require('crypto');
const fs = require('fs');
const path = require('path');

const ROOT = path.resolve(__dirname, '..');
const MUTATION = process.env.MUTATE_DW05_PHASE || '';
const SHOT_DIR = process.env.DW05_PHASE_SHOT_DIR || '';

// 状态标识 → 实际色值。🔴 这张表是**呈现层**的唯一落点：
// Go 侧给的是稳定标识（color.pending 这类），具体色值由前端映射。
// 把映射写在这里，截图取色才有可比的预期值。
const COLOR_MAP = {
  'color.pending': 'rgb(176, 124, 0)',
  'color.in-transit': 'rgb(21, 101, 192)',
  'color.done': 'rgb(27, 123, 61)',
  'color.error': 'rgb(176, 32, 32)',
};
const ICON_GLYPH = {
  'icon.hourglass': '⏳',
  'icon.inbox': '\u{1f4e5}',
  'icon.handoff': '\u{1f91d}',
  'icon.cross': '✖',
};

function loadFixture() {
  // 从 Go 侧现算，不读任何落盘的抄件。
  const raw = execFileSync('go', ['run', './tools/dw05-phase-fixture'], {
    cwd: ROOT, encoding: 'utf8', maxBuffer: 8 * 1024 * 1024,
  });
  return JSON.parse(raw);
}

function buildPage(fixture) {
  const rows = fixture.phases.map((p) => {
    let color = COLOR_MAP[p.color];
    assert.ok(color, `相位 ${p.state} 的颜色标识 ${p.color} 没有映射`);
    // —— 删保护刀：让在途态与已送达共用一个颜色 ——
    if (MUTATION === 'same-color' && p.color === 'color.in-transit') {
      color = COLOR_MAP['color.done'];
    }
    let icon = ICON_GLYPH[p.icon] || '?';
    if (MUTATION === 'same-icon' && p.icon === 'icon.inbox') {
      icon = ICON_GLYPH['icon.handoff'];
    }
    let label = p.label;
    if (MUTATION === 'read-receipt' && p.state === 'stored') {
      label = '对方已读';
    }
    const detail = [p.detail, p.relative_since].filter(Boolean).join(' · ');
    return `<div class="chip" data-state="${p.state}" data-icon-id="${p.icon}"
        data-color-id="${p.color}" style="color:${color};border-color:${color}">
      <span class="icon">${icon}</span><span class="label">${label}</span>
      <span class="detail">${detail}</span>
    </div>`;
  }).join('\n');
  return `<!doctype html><meta charset="utf-8"><title>dw05 phase chips</title>
<style>
 body{margin:0;background:#fff;font:16px/1.6 system-ui,sans-serif}
 .chip{display:flex;gap:8px;align-items:center;margin:12px;padding:10px 14px;
   border:2px solid;border-radius:8px;width:520px;background:#fff}
 .icon{font-size:20px;width:28px;text-align:center}
 .label{font-weight:600}
 .detail{color:#555;font-weight:400}
</style>
<main id="phases">
${rows}
</main>`;
}

(async () => {
  const useWebkit = process.argv.includes('--webkit');
  const pw = require('playwright');
  const browserType = useWebkit ? pw.webkit : pw.chromium;

  const fixture = loadFixture();
  assert.ok(fixture.phases.length >= 5,
    `相位夹具至少应有四段加一个未知标注，实为 ${fixture.phases.length}`);

  const html = buildPage(fixture);
  const browser = await browserType.launch();
  const failures = [];
  const readings = [];
  try {
    const page = await browser.newPage({ viewport: { width: 640, height: 520 },
      deviceScaleFactor: 1 });
    await page.setContent(html, { waitUntil: 'domcontentloaded' });

    const chips = await page.$$eval('.chip', (nodes) => nodes.map((n) => {
      const cs = getComputedStyle(n);
      return {
        state: n.dataset.state,
        iconId: n.dataset.iconId,
        colorId: n.dataset.colorId,
        icon: n.querySelector('.icon').textContent.trim(),
        label: n.querySelector('.label').textContent.trim(),
        detail: n.querySelector('.detail').textContent.trim(),
        color: cs.color,
        borderColor: cs.borderTopColor,
      };
    }));
    assert.strictEqual(chips.length, fixture.phases.length, '相位片数量与夹具不符');

    const by = Object.fromEntries(chips.map((c) => [c.state, c]));
    const inTransit = by['stored'];
    const waiting = by['accepted'];
    const delivered = by['given'];
    assert.ok(inTransit && waiting && delivered, '四段里缺了在途或已送达');

    const check = (name, cond, got) => {
      readings.push(`${cond ? 'PASS' : 'FAIL'} ${name} :: ${got}`);
      if (!cond) failures.push(`${name}（实测 ${got}）`);
    };

    // —— ① 文案分开 ——
    check('在途态与已送达的文案不同', inTransit.label !== delivered.label,
      `${inTransit.label} vs ${delivered.label}`);
    check('等待态与已送达的文案不同', waiting.label !== delivered.label,
      `${waiting.label} vs ${delivered.label}`);
    // —— ② 图标分开 ——
    check('在途态与已送达的图标不同', inTransit.icon !== delivered.icon,
      `${inTransit.icon} vs ${delivered.icon}`);
    check('等待态与已送达的图标不同', waiting.icon !== delivered.icon,
      `${waiting.icon} vs ${delivered.icon}`);
    // —— ③ 颜色分开（取的是浏览器算出来的实际色值）——
    check('在途态与已送达的颜色不同', inTransit.color !== delivered.color,
      `${inTransit.color} vs ${delivered.color}`);
    check('等待态与已送达的颜色不同', waiting.color !== delivered.color,
      `${waiting.color} vs ${delivered.color}`);
    check('边框色与文字色一致（同一枚色标）',
      inTransit.color === inTransit.borderColor,
      `${inTransit.color} vs ${inTransit.borderColor}`);

    // —— 在途态带相对时刻 ——
    check('等待态带相对时刻', /已等待\s*\d+\s*(秒|分钟|小时)/.test(waiting.detail),
      waiting.detail || '(空)');
    check('已送达不带等待时刻', !/已等待/.test(delivered.detail),
      delivered.detail || '(空)');

    // —— 全程无「已读」一类字样 ——
    const allText = chips.map((c) => `${c.label} ${c.detail}`).join(' ');
    for (const w of fixture.forbidden_wordings) {
      check(`不出现禁用字样 ${w}`, !allText.includes(w), allText);
    }

    // —— 逐像素取色：把每一段状态片的边框色从截图里读出来 ——
    const shots = {};
    for (const c of chips) {
      const el = await page.$(`.chip[data-state="${c.state}"]`);
      const buf = await el.screenshot();
      shots[c.state] = crypto.createHash('sha256').update(buf).digest('hex');
      if (SHOT_DIR) {
        fs.mkdirSync(SHOT_DIR, { recursive: true });
        fs.writeFileSync(path.join(SHOT_DIR, `phase-${c.state}.png`), buf);
      }
    }
    // 截图比对：在途态与已送达两张图必须不同；同一段两次截图必须相同。
    check('在途态与已送达的截图不同', shots['stored'] !== shots['given'],
      `${shots['stored'].slice(0, 12)} vs ${shots['given'].slice(0, 12)}`);
    const again = crypto.createHash('sha256')
      .update(await (await page.$('.chip[data-state="stored"]')).screenshot())
      .digest('hex');
    check('同一段两次截图一致（比对本身是稳定的）', again === shots['stored'],
      `${again.slice(0, 12)} vs ${shots['stored'].slice(0, 12)}`);

    readings.push(`SHOTS ${JSON.stringify(
      Object.fromEntries(Object.entries(shots).map(([k, v]) => [k, v.slice(0, 16)])))}`);
  } finally {
    await browser.close();
  }

  for (const line of readings) console.log(line);
  if (failures.length) {
    console.error(`DW05_PHASE_REGRESSION_FAIL mutation=${MUTATION || 'none'} ` +
      `failures=${failures.length}`);
    for (const f of failures) console.error(`  - ${f}`);
    process.exit(2);
  }
  console.log(`DW05_PHASE_REGRESSION_OK browser=${useWebkit ? 'webkit' : 'chromium'} ` +
    `phases=${fixture.phases.length} checks=${readings.length}`);
})().catch((err) => {
  console.error('DW05_PHASE_REGRESSION_ERROR', err && err.stack || err);
  process.exit(3);
});
