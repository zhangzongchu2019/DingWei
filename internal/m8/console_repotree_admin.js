'use strict';
(() => {
  const $ = id => document.getElementById(id);
  const endpoint = '/api/console/repo-grants';
  const validRepo = value => /^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$/.test(value);
  const validSubject = value => value.length > 0 && value.length <= 256 && value.trim() === value && !/[\x00\r\n\t]/.test(value);
  let generation = 0, pending = null, busy = false, rows = [];
  const input = () => ({repo_id: $('repo').value, subject_kind: $('subjectKind').value, subject_id: $('subjectID').value, subject_generation: $('subjectKind').value === 'principal' ? 0 : Number($('subjectGeneration').value)});
  const grantText = g => '仓库：' + g.repo_id + '\n主体：' + g.subject_kind + ' / ' + g.subject_id + '\ngeneration：' + g.subject_generation + '\n权限：read';
  const closeConfirmation = () => { pending = null; $('confirmation').hidden = true; };
  const setBusy = value => { busy = value; document.querySelectorAll('input,select,button').forEach(el => { el.disabled = value; }); $('subjectGeneration').disabled = value || $('subjectKind').value === 'principal'; };
  async function request(method, body) {
    const path = method === 'GET' ? endpoint + '?' + new URLSearchParams({repo: body.repo_id}) : endpoint;
    const options = {method, credentials: 'same-origin', cache: 'no-store'};
    if (method === 'POST') { options.headers = {'Content-Type': 'application/json'}; options.body = JSON.stringify(body); }
    const response = await fetch(path, options), data = await response.json().catch(() => null);
    if (!response.ok) throw new Error(data && typeof data.error === 'string' ? data.error : '请求失败（HTTP ' + response.status + '）');
    return data;
  }
  function renderGrants(items) {
    rows = Array.isArray(items) ? items.filter(g => g && typeof g.repo_id === 'string' && typeof g.subject_kind === 'string' && typeof g.subject_id === 'string' && Number.isSafeInteger(g.subject_generation)) : [];
    $('grants').replaceChildren();
    rows.forEach((g, index) => {
      const tr = document.createElement('tr'), target = document.createElement('td'), gen = document.createElement('td'), state = document.createElement('td'), action = document.createElement('td');
      target.textContent = g.repo_id + ' / ' + g.subject_kind + ' / ' + g.subject_id;
      gen.textContent = String(g.subject_generation); state.textContent = g.revoked_at ? '已撤销' : '有效';
      if (!g.revoked_at) { const button = document.createElement('button'); button.type = 'button'; button.textContent = '准备撤销'; button.dataset.index = String(index); button.onclick = () => prepare('revoke', rows[index]); action.append(button); }
      tr.append(target, gen, state, action); $('grants').append(tr);
    });
  }
  async function query() {
    if (busy) return; const repo = $('repo').value, turn = ++generation; closeConfirmation(); setBusy(true); $('notice').textContent = '';
    try { const data = await request('GET', {repo_id: repo}); if (turn === generation) renderGrants(data && data.grants); }
    catch (error) { if (turn === generation) $('notice').textContent = error.message; }
    finally { setBusy(false); }
  }
  function prepare(operation, current) {
    if (busy) return; const value = operation === 'grant' ? input() : current;
    if (!value || !validRepo(value.repo_id) || !validSubject(value.subject_id) || (value.subject_kind === 'principal' && value.subject_generation !== 0) || (value.subject_kind === 'group' && (!Number.isSafeInteger(value.subject_generation) || value.subject_generation <= 0))) { $('notice').textContent = '输入不符合授权闭集'; return; }
    pending = Object.freeze({operation, value: Object.freeze({...value}), request_id: crypto.randomUUID().replaceAll('-', ''), turn: generation});
    $('confirmTitle').textContent = operation === 'grant' ? '确认授予只读权限' : '确认撤销只读权限'; $('confirmTarget').textContent = grantText(value); $('confirmation').hidden = false;
  }
  async function commit() {
    if (busy || !pending) return; const operation = pending; closeConfirmation(); setBusy(true); $('notice').textContent = '';
    try {
      await request('POST', {operation: operation.operation, request_id: operation.request_id, ...operation.value});
      const data = await request('GET', operation.value); if (operation.turn === generation) { renderGrants(data && data.grants); $('notice').textContent = operation.operation === 'grant' ? '授予请求已完成，请核对当前记录。' : '撤销请求已完成，请核对当前记录。'; }
    } catch (error) { if (operation.turn === generation) $('notice').textContent = error.message; }
    finally { setBusy(false); }
  }
  $('subjectKind').onchange = () => { const principal = $('subjectKind').value === 'principal'; $('subjectGeneration').disabled = principal; $('subjectGeneration').value = principal ? '0' : ''; ++generation; closeConfirmation(); };
  $('query').onclick = query; $('grantForm').onsubmit = event => { event.preventDefault(); prepare('grant'); }; $('confirm').onclick = commit; $('cancel').onclick = closeConfirmation;
  ['repo', 'subjectID', 'subjectGeneration'].forEach(id => { $(id).oninput = () => { ++generation; closeConfirmation(); }; });
})();
