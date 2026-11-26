'use strict';
(() => {
  const SW = '/console/pwa/sw.js';
  let installEvent = null;
  const frameSafety = new WeakMap();
  const frameStateKey = Symbol.for('dw.pwa.frameSafety');
  const installDocumentMonitor = target => {
    try {
      const current = target[frameStateKey];
      if (current?.document === target.document && current.monitorReady === true) return current;
      const state = {document:target.document, pendingWrites:0, monitorReady:false};
      Object.defineProperty(target,frameStateKey,{value:state,configurable:true});
      const nativeFetch = target.fetch.bind(target);
      target.fetch = (input,init) => {
        const method = String(init?.method || (input instanceof target.Request ? input.method : 'GET')).toUpperCase();
        if (method === 'GET' || method === 'HEAD') return nativeFetch(input,init);
        state.pendingWrites++;
        return nativeFetch(input,init).finally(() => { state.pendingWrites = Math.max(0,state.pendingWrites-1); });
      };
      const XHR = target.XMLHttpRequest;
      const originalOpen = XHR.prototype.open;
      const originalSend = XHR.prototype.send;
      XHR.prototype.open = function(method,...args) { this.__dwPwaMethod = method; return originalOpen.call(this,method,...args); };
      XHR.prototype.send = function(...args) {
        const method = String(this.__dwPwaMethod || 'GET').toUpperCase();
        if (method === 'GET' || method === 'HEAD') return originalSend.apply(this,args);
        state.pendingWrites++;
        this.addEventListener('loadend',() => { state.pendingWrites = Math.max(0,state.pendingWrites-1); },{once:true});
        try { return originalSend.apply(this,args); }
        catch (error) { state.pendingWrites = Math.max(0,state.pendingWrites-1); throw error; }
      };
      const originalBeacon = target.navigator.sendBeacon?.bind(target.navigator);
      if (originalBeacon) Object.defineProperty(target.navigator,'sendBeacon',{configurable:true,value:(...args)=>{
        state.pendingWrites++;
        try {
          const accepted = originalBeacon(...args);
          if (!accepted) state.pendingWrites = Math.max(0,state.pendingWrites-1);
          // sendBeacon exposes queue acceptance only, never server completion.
          // Keep accepted beacons pending until this document is replaced/closed.
          return accepted;
        } catch (error) { state.pendingWrites = Math.max(0,state.pendingWrites-1); throw error; }
      }});
      for (const editable of target.document.querySelectorAll('[contenteditable]:not([contenteditable="false"])')) {
        if (!('pwaInitialText' in editable.dataset)) editable.dataset.pwaInitialText = editable.textContent;
      }
      target.document.addEventListener('focusin',event => {
        const el = event.target;
        if (el?.isContentEditable && !('pwaInitialText' in el.dataset)) el.dataset.pwaInitialText = el.textContent;
      },true);
      state.monitorReady = true;
      return state;
    } catch (_) { return null; }
  };
  const ownSafety = installDocumentMonitor(window);
  const ask = (worker, data, timeout = 5000) => new Promise(resolve => {
    const channel = new MessageChannel();
    const timer = setTimeout(() => { channel.port1.close(); resolve(null); }, timeout);
    channel.port1.onmessage = event => { clearTimeout(timer); channel.port1.close(); resolve(event.data); };
    worker.postMessage(data, [channel.port2]);
  });
  const hasUnsaved = doc => {
    try {
      return Array.from(doc.querySelectorAll('input,textarea,select,[contenteditable]:not([contenteditable="false"])')).some(el => {
        if (el.disabled) return false;
        if (el.matches('input[type="checkbox"],input[type="radio"]')) return el.checked !== el.defaultChecked;
        if (el instanceof doc.defaultView.HTMLSelectElement) return Array.from(el.options).some(option => option.selected !== option.defaultSelected);
        if (el.isContentEditable) return el.dataset.pwaInitialText !== el.textContent;
        return el.value !== (el.defaultValue || '');
      });
    } catch (_) { return true; }
  };
  const monitorFrameWindow = child => {
    try {
      if (!child || child.location.origin !== location.origin || !child.document || child.document.readyState !== 'loading') return false;
      const state = installDocumentMonitor(child);
      if (!state) return false;
      frameSafety.set(child,state);
      Object.defineProperty(child,'__dwPwaMonitorFrame',{value:monitorFrameWindow,configurable:true});
      return true;
    } catch (_) { return false; }
  };
  window.__dwPwaMonitorFrame = monitorFrameWindow;
  const monitorFrame = frame => {
    try {
      const child = frame.contentWindow;
      if (!child || child.location.origin !== location.origin || !child.document) return false;
      const state = child[frameStateKey];
      // Do not retrofit a late monitor and pretend that earlier writes were absent.
      if (!state || state.document !== child.document || state.monitorReady !== true) return false;
      frameSafety.set(child,state);
      Object.defineProperty(child,'__dwPwaMonitorFrame',{value:monitorFrameWindow,configurable:true});
      return true;
    } catch (_) { return false; }
  };
  const allFramesSafe = (doc, seen = new Set()) => {
    try {
      for (const frame of doc.querySelectorAll('iframe')) {
        const child = frame.contentWindow;
        if (!frame.isConnected || !child || seen.has(child) || !monitorFrame(frame)) return false;
        seen.add(child);
        const state = frameSafety.get(child);
        const frameDirty = hasUnsaved(child.document);
        const nestedSafe = allFramesSafe(child.document,seen);
        if (!state || state.document !== child.document || state.monitorReady !== true || state.pendingWrites !== 0 || frameDirty || !nestedSafe) return false;
      }
      return true;
    } catch (_) { return false; }
  };
  const watchFrames = doc => {
    const attach = frame => {
      if (frame.tagName !== 'IFRAME') return;
      frame.addEventListener('load',() => monitorFrame(frame));
      monitorFrame(frame);
    };
    doc.querySelectorAll('iframe').forEach(attach);
    new MutationObserver(records => records.forEach(record => {
      record.addedNodes.forEach(node => {
        if (node.nodeType !== 1) return;
        if (node.tagName === 'IFRAME') attach(node);
        node.querySelectorAll?.('iframe').forEach(attach);
      });
    })).observe(doc.documentElement,{childList:true,subtree:true});
  };
  watchFrames(document);
  window.dwPwaPurgePrivateCache = async () => {
    const registration = await navigator.serviceWorker?.getRegistration('/console/');
    const worker = registration?.active || registration?.waiting || registration?.installing;
    if (!worker) return false;
    const result = await ask(worker, {type:'PWA_PURGE_PRIVATE'});
    return result?.type === 'PWA_PURGE_COMPLETE';
  };
  const help = document.getElementById('pwaInstallHelp');
  const helpDismissedKey = 'dw-pwa-install-help-dismissed';
  let helpDismissed = false;
  try { helpDismissed = localStorage.getItem(helpDismissedKey) === '1'; } catch (_) { /* Private storage may be unavailable. */ }
  const standalone = matchMedia('(display-mode: standalone)').matches || navigator.standalone === true;
  // Desktop browsers do not need a permanent mobile installation banner.
  const mobileSafari = /iPhone|iPad|iPod/.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1);
  if (help && !standalone && mobileSafari && !helpDismissed) help.hidden = false;
  document.getElementById('pwaInstallHelpClose')?.addEventListener('click', () => {
    if (help) help.hidden = true;
    helpDismissed = true;
    try { localStorage.setItem(helpDismissedKey, '1'); } catch (_) { /* Dismiss for this page even when storage is denied. */ }
  });
  const updateNotice = text => {
    let notice = document.getElementById('pwaUpdateStatus');
    if (!notice) {
      notice = document.createElement('div'); notice.id = 'pwaUpdateStatus'; notice.setAttribute('role', 'status');
      (document.getElementById('pwaControls') || document.body).append(notice);
    }
    notice.textContent = text; notice.hidden = !text;
  };
  if (!('serviceWorker' in navigator) || location.protocol !== 'https:' && location.hostname !== 'localhost') return;
  navigator.serviceWorker.register(SW, {scope:'/console/', updateViaCache:'none'}).then(registration => {
    let lastUpdateCheck = Date.now();
    const check = () => { if (Date.now() - lastUpdateCheck < 15 * 60 * 1000) return; lastUpdateCheck = Date.now(); registration.update().catch(() => {}); };
    const update = document.getElementById('pwaUpdate');
    const watchedWorkers = new WeakSet();
    const showUpdate = () => {
      const waiting = registration.waiting;
      if (update) update.hidden = !waiting || waiting.state === 'activated' || waiting.state === 'redundant';
      for (const worker of [registration.installing, waiting]) {
        if (!worker || watchedWorkers.has(worker)) continue;
        watchedWorkers.add(worker);
        worker.addEventListener('statechange', showUpdate);
      }
    };
    registration.addEventListener('updatefound', showUpdate);
    navigator.serviceWorker.addEventListener('controllerchange', () => { if (update) update.hidden = true; });
    showUpdate();
    setInterval(check, 15 * 60 * 1000);
    document.addEventListener('visibilitychange', () => { if (!document.hidden) check(); });
    if (update) update.addEventListener('click', async () => {
      const waiting = registration.waiting;
      if (!waiting || waiting.state === 'activated' || waiting.state === 'redundant') {
        update.hidden = true;
        updateNotice('当前没有等待中的更新；可能已在其他窗口更新。');
        if (window.confirm('当前没有等待中的更新。请先保存未提交内容，刷新页面检查当前版本？')) location.reload();
        return;
      }
      if (!window.confirm('更新前请先保存未提交内容；仅当所有窗口都安全时才会刷新，继续吗？')) return;
      update.disabled = true;
      updateNotice('正在检查所有窗口是否可以安全更新…');
      let controllerChangeHandler;
      try {
        const versionReply = await ask(waiting, {type:'PWA_GET_VERSION'});
        if (versionReply?.type !== 'PWA_VERSION' || typeof versionReply.version !== 'string') {
          updateNotice('更新版本信息未响应，请稍后重试；尚未刷新。'); return;
        }
        const controllerChanged = new Promise(resolve => {
          controllerChangeHandler = resolve;
          navigator.serviceWorker.addEventListener('controllerchange', controllerChangeHandler, {once:true});
        });
        const result = await ask(waiting, {type:'PWA_ACTIVATE_AFTER_CONFIRM'});
        if (result?.activated) {
          const key = 'dw-pwa-reloaded-' + versionReply.version;
          if (sessionStorage.getItem(key) !== '1') {
            sessionStorage.setItem(key, '1');
            await Promise.race([controllerChanged, new Promise(resolve => setTimeout(resolve, 5000))]);
            location.reload();
          } else updateNotice('该更新已处理；请保存内容后手动刷新页面。');
        } else {
          updateNotice(result ? '暂不能更新：有窗口存在未保存内容、进行中的写入或未能确认安全的页面。请保存内容、等待发送结束或关闭其他窗口后重试。'
            : '更新安全检查未响应，请稍后重试；尚未刷新。');
        }
      } catch (_) {
        updateNotice('更新检查失败，请稍后重试；尚未刷新。');
      } finally {
        if (controllerChangeHandler) navigator.serviceWorker.removeEventListener('controllerchange', controllerChangeHandler);
        update.disabled = false;
        showUpdate();
      }
    });
  }).catch(() => {});
  navigator.serviceWorker.addEventListener('message', event => {
    if (event.data?.type !== 'PWA_UPDATE_SAFETY_CHECK') return;
    const pageClean = !hasUnsaved(document), framesClean = allFramesSafe(document);
    const safe = pageClean && ownSafety?.monitorReady === true && ownSafety.pendingWrites === 0 && framesClean;
    event.ports?.[0]?.postMessage({type:'PWA_UPDATE_SAFETY', safe});
  });
  window.addEventListener('beforeinstallprompt', event => {
    event.preventDefault(); installEvent = event;
    const button = document.getElementById('pwaInstall'); if (button) button.hidden = false;
    if (help) help.hidden = true;
  });
  document.addEventListener('click', async event => {
    if (event.target?.id !== 'pwaInstall' || !installEvent) return;
    installEvent.prompt(); await installEvent.userChoice; installEvent = null; event.target.hidden = true;
  });
  window.addEventListener('appinstalled', () => { const button = document.getElementById('pwaInstall'); if (button) button.hidden = true; });
})();
