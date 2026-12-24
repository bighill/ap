// Minimal service worker: exists so the app is installable as a PWA.
// Deliberately caches nothing; every request goes to the network.
// On activation, drop any caches left by earlier versions of this worker.

self.addEventListener("install", function () {
  self.skipWaiting();
});

self.addEventListener("activate", function (event) {
  event.waitUntil(
    caches.keys().then(function (keys) {
      return Promise.all(
        keys.map(function (key) {
          return caches.delete(key);
        })
      );
    }).then(function () {
      return self.clients.claim();
    })
  );
});

self.addEventListener("fetch", function () {
  // No respondWith: the browser handles the request as usual.
});
