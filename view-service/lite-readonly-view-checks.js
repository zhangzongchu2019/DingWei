// Shared business assertions, executed in actual browser contexts.
module.exports = function runReadOnlyViewChecks() {
    const out=[];function test(name,fn){if(!fn())throw Error(name);out.push(name)}
    const api=window.LiteReadOnlyView,root=document.querySelector('[data-lite-readonly]');
    test('L05B_COMPILED_SCRIPT_ACTUALLY_EXECUTES',()=>!!api&&root.dataset.terminalState==='disconnected');
    test('L05B_NO_INPUT_ENTRY',()=>!root.querySelector('input,textarea,[contenteditable]'));
    const m=api.createModel('seat-a');test('L05B_DEFAULT_DISCONNECTED',()=>m.view().state==='disconnected');
    const frame=(seq,text,kind='append',epoch='e1',seat_id='seat-a')=>({seat_id,epoch,seq,kind,text});
    test('L05B_BIND_NEW_EPOCH',()=>m.connect('e1'));
    test('L05B_INITIAL_APPEND_NEEDS_SNAPSHOT',()=>m.accept(frame(1,'untrusted partial'))&&m.view().state==='history_gap'&&m.view().text==='');
    test('L05B_COMPLETE_SNAPSHOT',()=>m.accept(frame(2,'first','snapshot'))&&m.view().text==='first');
    test('L05B_CROSS_SEAT_REJECTED',()=>!m.accept(frame(3,'foreign','append','e1','seat-b'))&&m.view().text==='first');
    test('L05B_OLD_EPOCH_REJECTED',()=>!m.accept(frame(3,'old','append','old'))&&m.view().text==='first');
    test('L05B_DUPLICATE_SEQ_NO_REPLAY',()=>!m.accept(frame(2,'repeat'))&&m.view().text==='first');
    test('L05B_INVALID_SEQ_REJECTED',()=>![0,-1,1.5,Number.MAX_SAFE_INTEGER+1].some(seq=>m.accept(frame(seq,'bad'))));
    test('L05B_UTF8_FRAME_CAP',()=>!m.accept(frame(3,'中'.repeat(10923)))&&m.view().seq===2);
    test('L05B_GAP_CLEARS_PARTIAL',()=>m.accept(frame(4,'missing predecessor'))&&m.view().text===''&&m.view().history_gap);
    const hostile='<img src=x onerror="window.__L05XSS=1"><script>window.__L05XSS=2</script>\u001b]8;;https://invalid.example\u0007link';
    test('L05B_RESNAPSHOT_AFTER_GAP',()=>m.accept(frame(5,hostile,'snapshot'))&&!m.view().history_gap);
    const other=api.createModel('seat-b');other.connect('foreign');other.accept({seat_id:'seat-b',epoch:'foreign',seq:1,kind:'snapshot',text:'FOREIGN_SCREEN'});test('L05B_RENDER_INSTANCE_SEAT_BOUND',()=>api.render(root,other)===false&&!root.textContent.includes('FOREIGN_SCREEN'));
    api.render(root,m);test('L05B_FRAME_TEXT_NEVER_HTML',()=>root.querySelector('[data-terminal-screen]').textContent===hostile&&!root.querySelector('img,script,a')&&!window.__L05XSS);
    test('L05B_DISCONNECT_CLEARS_SCREEN',()=>{m.disconnect();api.render(root,m);return m.view().text===''&&root.querySelector('[data-terminal-screen]').textContent===''});
    test('L05B_DISCONNECTED_LATE_FRAME_REJECTED',()=>!m.accept(frame(6,'late','snapshot')));
    test('L05B_RECONNECT_ROTATES_EPOCH',()=>!m.connect('e1')&&m.connect('e2')&&m.view().text===''&&m.view().state==='waiting_snapshot');
    test('L05B_RECONNECT_REJECTS_PRIOR_EPOCH',()=>!m.accept(frame(9,'old','snapshot')));
    test('L05B_EVENT_RING_BOUNDED',()=>{m.accept(frame(1,'','snapshot','e2'));for(let i=2;i<1005;i++)m.accept(frame(i,'x','append','e2'));return m.view().events<=1000&&m.view().bytes<=1048576&&m.view().history_gap});
    test('L05B_BYTE_RING_BOUNDED',()=>{const b=api.createModel('seat-a');b.connect('b1');b.accept(frame(1,'x'.repeat(32768),'snapshot','b1'));for(let i=2;i<40;i++)b.accept(frame(i,'x'.repeat(32768),'append','b1'));return b.view().bytes<=1048576&&b.view().events<=1000&&b.view().history_gap});
    test('L05B_EXPLICIT_HISTORY_GAP',()=>m.accept(frame(1005,'','history_gap','e2'))&&m.view().text===''&&m.view().state==='history_gap');
    // Restore the production default after isolated synthetic model checks.
    api.render(root,api.createModel('seat-a'));return out;
};
