'use strict';
const CACHE_NAME = 'dw-console-public-aaa4bb5ced9c011e1f366cf8';
const CACHE_PREFIX = 'dw-console-public-';
const OFFLINE_URL = '/console/pwa/assets/offline-60daa357a4ae65c6.html';
const ASSETS = [
  {url:'/console/pwa/assets/icon-192-bb34012aa73c5a11.png', sha256:'bb34012aa73c5a11bade600f33939d9d3d2186fad6033d15d867e9750555a3c6', mime:'image/png'},
  {url:'/console/pwa/assets/icon-512-any-52facc9d108f6d34.png', sha256:'52facc9d108f6d34099b439dd0e655da725800468a120e3ae74b9664b2d9678d', mime:'image/png'},
  {url:'/console/pwa/assets/icon-512-maskable-0c237876150528a4.png', sha256:'0c237876150528a43a6d62b2ae5ab5c1989c260cfd6093de5e508bc9da4b0d0d', mime:'image/png'},
  {url:'/console/pwa/assets/apple-touch-icon-832a6359cc127e8e.png', sha256:'832a6359cc127e8eceb2db7c34b8901ba81abdc6d71bd84319834b1a860489a5', mime:'image/png'},
  {url:OFFLINE_URL, sha256:'60daa357a4ae65c633fb3c0b9ca41a408b55b0194afc5b27e20699de547ee7e5', mime:'text/html'}
];
const ASSET_URLS = new Set(ASSETS.map(x => x.url));

async function verifiedAsset(asset) {
  const url = new URL(asset.url, self.location.origin);
  if (url.origin !== self.location.origin || url.search || url.hash) throw new Error('asset_url_invalid');
  const response = await fetch(new Request(url.href, {
    method: 'GET', credentials: 'omit', redirect: 'error', cache: 'no-store'
  }));
  if (response.status !== 200 || response.type !== 'basic' || response.redirected ||
      response.url !== url.href || !response.headers.get('content-type')?.toLowerCase().startsWith(asset.mime) ||
      /(^|,)\s*cookie\s*(,|$)/i.test(response.headers.get('vary') || '')) {
    throw new Error('asset_response_invalid');
  }
  const bytes = await response.clone().arrayBuffer();
  const digest = await crypto.subtle.digest('SHA-256', bytes);
  const actual = Array.from(new Uint8Array(digest), b => b.toString(16).padStart(2, '0')).join('');
  if (actual !== asset.sha256) throw new Error('asset_digest_invalid');
  return response;
}

self.addEventListener('install', event => {
  event.waitUntil((async () => {
    await caches.delete(CACHE_NAME);
    const cache = await caches.open(CACHE_NAME);
    try {
      for (const asset of ASSETS) {
        const response = await verifiedAsset(asset);
        await cache.put(asset.url, response);
      }
    } catch (error) {
      await caches.delete(CACHE_NAME);
      throw error;
    }
  })());
});

self.addEventListener('activate', event => {
  event.waitUntil((async () => {
    for (const name of await caches.keys()) {
      if (name.startsWith(CACHE_PREFIX) && name !== CACHE_NAME) await caches.delete(name);
    }
  })());
});

async function askClientIfSafe(client) {
  return new Promise(resolve => {
    const channel = new MessageChannel();
    const timer = setTimeout(() => { channel.port1.close(); resolve(false); }, 2000);
    channel.port1.onmessage = event => {
      clearTimeout(timer);
      channel.port1.close();
      resolve(event.data?.type === 'PWA_UPDATE_SAFETY' && event.data.safe === true);
    };
    client.postMessage({type:'PWA_UPDATE_SAFETY_CHECK'}, [channel.port2]);
  });
}

self.addEventListener('message', event => {
  const sourceURL = event.source?.url ? new URL(event.source.url) : null;
  // Keep messages same-origin and inside the Console entry family. The exact
  // legacy alias is accepted because login returns to /console before the
  // existing redirect canonicalizes it to /console/; do not widen SW scope.
  if (!sourceURL || sourceURL.origin !== self.location.origin ||
      !(sourceURL.pathname === '/console' || sourceURL.pathname.startsWith('/console/'))) return;
  if (event.data?.type === 'PWA_GET_VERSION') {
    event.ports?.[0]?.postMessage({type:'PWA_VERSION', version:CACHE_NAME});
  }
  if (event.data?.type === 'PWA_ACTIVATE_AFTER_CONFIRM') {
    event.waitUntil((async () => {
      const allWindows = await self.clients.matchAll({type:'window', includeUncontrolled:true});
      // The Console top-level client recursively inspects every child frame.
      // Asking nested WindowClients again would make renderer frames without
      // this client script time out and prevent activation forever.
      const clients = allWindows.filter(client => client.frameType !== 'nested');
      const checks = await Promise.all(clients.map(askClientIfSafe));
      const safe = checks.length > 0 && checks.every(Boolean);
      if (safe) await self.skipWaiting();
      event.ports?.[0]?.postMessage({type:'PWA_ACTIVATION_RESULT', activated:safe});
    })());
  }
  if (event.data?.type === 'PWA_PURGE_PRIVATE') {
    event.waitUntil((async () => {
      for (const name of await caches.keys()) {
        if (!name.startsWith(CACHE_PREFIX)) continue;
        const cache = await caches.open(name);
        for (const request of await cache.keys()) {
          const url = new URL(request.url);
          if (request.method !== 'GET' || url.origin !== self.location.origin || url.search || !ASSET_URLS.has(url.pathname)) {
            await cache.delete(request);
          }
        }
      }
      event.ports?.[0]?.postMessage({type:'PWA_PURGE_COMPLETE'});
    })());
  }
});

self.addEventListener('fetch', event => {
  const request = event.request;
  const url = new URL(request.url);
  if (url.origin !== self.location.origin) return;
  if (request.method === 'GET' && !url.search && !url.hash && ASSET_URLS.has(url.pathname)) {
    event.respondWith((async () => {
      const cache = await caches.open(CACHE_NAME);
      return (await cache.match(request.url)) || fetch(request);
    })());
    return;
  }
  if (request.mode === 'navigate' && url.pathname.startsWith('/console/')) {
    event.respondWith(fetch(request).catch(async () => {
      const cache = await caches.open(CACHE_NAME);
      return (await cache.match(OFFLINE_URL)) || Response.error();
    }));
  }
});
