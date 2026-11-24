'use strict';
(() => {
  const SW = '/console/pwa/sw.js';
  let installEvent = null;
  let pendingWrites = 0;
  const nativeFetch = window.fetch.bind(window);
  window.fetch = (input, init) => {
    const method = String(init?.method || (input instanceof Request ? input.method : 'GET')).toUpperCase();
    if (method === 'GET' || method === 'HEAD') return nativeFetch(input, init);
    pendingWrites++;
    return nativeFetch(input, init).finally(() => { pendingWrites = Math.max(0, pendingWrites - 1); });
  };
  const ask = (worker, data, timeout = 5000) => new Promise(resolve => {
    const channel = new MessageChannel();
    const timer = setTimeout(() => { channel.port1.close(); resolve(null); }, timeout);
    channel.port1.onmessage = event => { clearTimeout(timer); channel.port1.close(); resolve(event.data); };
    worker.postMessage(data, [channel.port2]);
  });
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
    const hasUnsaved = Array.from(document.querySelectorAll('input,textarea,select')).some(el => !el.disabled && el.value !== (el.defaultValue || ''));
    event.ports?.[0]?.postMessage({type:'PWA_UPDATE_SAFETY', safe:!hasUnsaved && pendingWrites === 0});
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
