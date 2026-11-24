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
  if (help && !matchMedia('(display-mode: standalone)').matches) {
    if (/iPhone|iPad|iPod/.test(navigator.userAgent)) help.hidden = false;
    else setTimeout(() => { if (!installEvent) help.hidden = false; }, 1500);
  }
  if (!('serviceWorker' in navigator) || location.protocol !== 'https:' && location.hostname !== 'localhost') return;
  navigator.serviceWorker.register(SW, {scope:'/console/', updateViaCache:'none'}).then(registration => {
    let lastUpdateCheck = Date.now();
    const check = () => { if (Date.now() - lastUpdateCheck < 15 * 60 * 1000) return; lastUpdateCheck = Date.now(); registration.update().catch(() => {}); };
    const update = document.getElementById('pwaUpdate');
    const showUpdate = () => { if (registration.waiting && update) update.hidden = false; };
    registration.addEventListener('updatefound', () => registration.installing?.addEventListener('statechange', showUpdate));
    showUpdate();
    setInterval(check, 15 * 60 * 1000);
    document.addEventListener('visibilitychange', () => { if (!document.hidden) check(); });
    if (update) update.addEventListener('click', async () => {
      if (!registration.waiting || !window.confirm('更新前请先保存未提交内容；仅当所有窗口都安全时才会刷新，继续吗？')) return;
      update.disabled = true;
      const waiting = registration.waiting;
      const versionReply = await ask(waiting, {type:'PWA_GET_VERSION'});
      if (versionReply?.type !== 'PWA_VERSION' || typeof versionReply.version !== 'string') { update.disabled = false; return; }
      let controllerChangeHandler;
      const controllerChanged = new Promise(resolve => {
        controllerChangeHandler = resolve;
        navigator.serviceWorker.addEventListener('controllerchange', controllerChangeHandler, {once:true});
      });
      const result = await ask(waiting, {type:'PWA_ACTIVATE_AFTER_CONFIRM'});
      update.disabled = false;
      if (result?.activated) {
        const key = 'dw-pwa-reloaded-' + versionReply.version;
        if (sessionStorage.getItem(key) !== '1') {
          sessionStorage.setItem(key, '1');
          await Promise.race([controllerChanged, new Promise(resolve => setTimeout(resolve, 5000))]);
          location.reload();
        }
      } else {
        navigator.serviceWorker.removeEventListener('controllerchange', controllerChangeHandler);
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
