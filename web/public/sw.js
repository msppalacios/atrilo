// Keeps the app and the books saved on this device usable without a connection.
// Nothing is kept until something has been saved.
const NAME = 'atrilo'
const root = new URL('./', self.registration.scope).pathname

const wanted = (path) =>
  path === root ||
  path.startsWith(root + 'assets/') ||
  /^(api\/(state|settings|books|kept|days)|api\/books\/\d+(\/(cover(\/tiny)?|reading|img\/[^/]+|chapters\/\d+))?|manifest\.webmanifest|icon[^/]*)$/.test(path.slice(root.length))

self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', (e) => e.waitUntil(self.clients.claim()))

self.addEventListener('fetch', (e) => {
  const url = new URL(e.request.url)
  if (e.request.method !== 'GET' || url.origin !== location.origin) return
  // Every address of the app's own is the same page.
  const page = e.request.mode === 'navigate'
  if (!page && !wanted(url.pathname)) return
  const key = page ? root : e.request
  e.respondWith(
    (async () => {
      const cache = (await caches.has(NAME)) ? await caches.open(NAME) : null
      try {
        const res = await fetch(e.request)
        if (cache && res.ok && (await cache.keys()).length) await cache.put(key, res.clone())
        // Signed out elsewhere: forget what was kept.
        if (res.status === 401) await caches.delete(NAME)
        return res
      } catch (err) {
        const kept = await cache?.match(key, { ignoreVary: true, ignoreSearch: !page })
        if (kept) return kept
        throw err
      }
    })(),
  )
})
