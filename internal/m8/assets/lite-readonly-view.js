/* Passive L05b renderer. No transport, credentials or input implementation. */
(function () {
  'use strict';
  const MAX_BYTES = 1024 * 1024, MAX_EVENTS = 1000, MAX_FRAME = 32768;
  const size = text => new TextEncoder().encode(text).length;
  const label = value => typeof value === 'string' && /^[A-Za-z0-9_.:-]{1,128}$/.test(value);
  function createModel(seatID) {
    if (!label(seatID)) throw new Error('invalid seat');
    let epoch = '', seq = 0, bound = false, synced = false;
    let events = [], bytes = 0, state = 'disconnected', gap = false;
    const usedEpochs = new Set();
    function clear() { events = []; bytes = 0; synced = false; }
    function view() {
      return Object.freeze({seat_id: seatID, epoch, seq, state, history_gap: gap,
        text: events.map(event => event.text).join(''), bytes, events: events.length});
    }
    function connect(nextEpoch) {
      if (!label(nextEpoch) || usedEpochs.has(nextEpoch) || usedEpochs.size >= 64) return false;
      clear(); epoch = nextEpoch; seq = 0; bound = true; gap = false;
      state = 'waiting_snapshot'; usedEpochs.add(epoch); return true;
    }
    function disconnect() { clear(); bound = false; gap = false; state = 'disconnected'; }
    function accept(frame) {
      if (!frame || typeof frame !== 'object' || Array.isArray(frame) ||
          Object.keys(frame).sort().join(',') !== 'epoch,kind,seat_id,seq,text') return false;
      const {seat_id, epoch: incomingEpoch, seq: incomingSeq, kind, text} = frame;
      if (!bound || seat_id !== seatID || incomingEpoch !== epoch ||
          !Number.isSafeInteger(incomingSeq) || incomingSeq <= seq ||
          !['snapshot', 'append', 'history_gap'].includes(kind) ||
          typeof text !== 'string' || size(text) > MAX_FRAME || (kind === 'history_gap' && text !== '')) return false;
      if (kind === 'history_gap' || (kind === 'append' && (!synced || incomingSeq !== seq + 1))) {
        clear(); seq = incomingSeq; gap = true; state = 'history_gap'; return true;
      }
      if (kind === 'snapshot') { clear(); synced = true; gap = false; }
      seq = incomingSeq;
      events.push({text, bytes: size(text)}); bytes += size(text);
      while (bytes > MAX_BYTES || events.length > MAX_EVENTS) {
        bytes -= events.shift().bytes; gap = true;
      }
      state = gap ? 'history_gap' : 'connected'; return true;
    }
    return Object.freeze({connect, disconnect, accept, view});
  }
  function render(root, model) {
    const value = model.view();
    if (root.dataset.seatId !== value.seat_id) return false;
    const screen = root.querySelector('[data-terminal-screen]');
    const status = root.querySelector('[data-terminal-status]');
    screen.textContent = value.text;
    status.textContent = value.state === 'disconnected'
      ? '终端暂未连接。只读框架，真实帧源尚未接通。'
      : value.state === 'waiting_snapshot' ? '等待完整画面。'
      : value.history_gap ? '历史画面不完整，请等待完整画面。' : '只读画面';
    root.dataset.terminalState = value.state;
    return true;
  }
  const api = Object.freeze({createModel, render});
  Object.defineProperty(window, 'LiteReadOnlyView', {value: api});
  const root = document.querySelector('[data-lite-readonly]');
  if (root) render(root, createModel(root.dataset.seatId));
}());
