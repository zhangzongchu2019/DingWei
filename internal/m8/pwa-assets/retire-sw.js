'use strict';
// Emergency rollback payload. A deployment maps these bytes to the stable /console/pwa/sw.js URL.
const OWN_CACHE_PREFIX = 'dw-console-public-';
self.addEventListener('install', event => {
  event.waitUntil(self.skipWaiting());
});
self.addEventListener('activate', event => {
  event.waitUntil((async () => {
    for (const name of await caches.keys()) {
      if (name.startsWith(OWN_CACHE_PREFIX)) await caches.delete(name);
    }
    await self.registration.unregister();
  })());
});
// No fetch handler: controlled documents return to normal network behavior without reload or replay.
