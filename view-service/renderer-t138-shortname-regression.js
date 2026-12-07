// T-138 回归:左栏短名取法。跑法: node renderer-t138-shortname-regression.js
// 🔴 从 internal/m8/console_auth.go 的【真实页面源码】抽出 dwShortName 求值,不复制粘贴 ——
//    复制一份来测,测的就是副本,原件改了测试还会绿。
const fs = require('fs'), assert = require('assert');
const src = fs.readFileSync('../internal/m8/console_auth.go', 'utf8');

const FN = 'function dwShortName(';
const f = src.indexOf(FN); assert.ok(f > 0, '抽取失败:dwShortName 未出现在页面源码里');
let depth = 0, end = -1;
for (let k = src.indexOf('{', f); k < src.length; k++) {
  if (src[k] === '{') depth++;
  else if (src[k] === '}') { depth--; if (depth === 0) { end = k + 1; break; } }
}
assert.ok(end > f, '抽取失败:未找到函数闭合括号');
const block = src.slice(f, end);
assert.ok(!/document|fetch|window/.test(block), '🔴 抽取越界:片段内不该出现 DOM/网络调用');
const dwShortName = new Function(`${block} return dwShortName;`)();

let pass = 0, fail = 0;
const t = (n, f_) => { try { f_(); console.log('  ✅', n); pass++; } catch (e) { console.log('  🔴', n, '->', e.message.split('\n')[0]); fail++; } };

console.log('T-138 短名取法（源自 internal/m8/console_auth.go 实际文本）');

t('① 三段式 ⇒ 取中间段', () => {
  assert.strictEqual(dwShortName('zzc-public45-2642'), 'agentalpha167');
  assert.strictEqual(dwShortName('zzc-public53-2642'), 'prodagent');
});
t('② 🔴 业主名下 20 条全部可缩且互不相同（真实名单）', () => {
  const names = ['zzc-public9-2642','zzc-public10-2642','zzc-public11-2642',
    'zzc-public17-2642','zzc-public18-2642','zzc-public28-2642','zzc-public31-2642',
    'zzc-public39-2642','zzc-public40-2642','zzc-public42-2642',
    'zzc-public45-2642','zzc-public53-2642','zzc-public54-2642',
    'zzc-public56-2642','zzc-public72-2642','zzc-public73-2642',
    'zzc-public74-2642','zzc-public75-2642','zzc-public76-2642','zzc-public77-2642'];
  const shorts = names.map(dwShortName);
  assert.strictEqual(new Set(shorts).size, 20, '20 条短名应互不相同');
  shorts.forEach((s, i) => assert.ok(s.length < names[i].length, names[i] + ' 未被缩短'));
});
t('③ 🔴 近似名不得被缩成同一个（最易出事的五对）', () => {
  [['zzc-public9-2642','zzc-public10-2642'],
   ['zzc-public17-2642','zzc-public18-2642'],
   ['zzc-public42-2642','zzc-public45-2642'],
   ['zzc-public72-2642','zzc-public73-2642'],
   ['zzc-public74-2642','zzc-public75-2642']].forEach(([a, b]) =>
     assert.notStrictEqual(dwShortName(a), dwShortName(b), a + ' 与 ' + b + ' 被缩成同一个'));
});
t('④ 🔴 非三段式 ⇒ 原样返回（外来格式不猜）', () => {
  assert.strictEqual(dwShortName('systemtaskintl-secops71-7094'), 'secops71'); // 恰为三段,仍取中间
  assert.strictEqual(dwShortName('twoparts-only'), 'twoparts-only');
  assert.strictEqual(dwShortName('a-b-c-d'), 'a-b-c-d');
  assert.strictEqual(dwShortName('nodash'), 'nodash');
});
t('⑤ 空串与异常输入不抛', () => {
  assert.strictEqual(dwShortName(''), '');
  assert.doesNotThrow(() => dwShortName(null));
});

console.log(`\n通过 ${pass} / 失败 ${fail}`);
process.exit(fail ? 1 : 0);
