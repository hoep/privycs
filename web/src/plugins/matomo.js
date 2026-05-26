// Matomo analytics plugin — Privycs marketing site (www.privycs.com).
//
// Self-hosted Matomo at 10.100.11.11 is exposed to public visitors via
// the nginx reverse-proxy `/matomo/` location-block on www.privycs.com.
// The browser fetches `https://www.privycs.com/matomo/matomo.js`, nginx
// forwards to the internal IP. RFC1918 stays internal, no public-DNS or
// public-IP needed for the Matomo box itself.
//
// Cookieless + IP-anonymized configuration: no DSGVO cookie banner
// required (matches CNIL "Configuration recommandée" — analytics is
// exempt from consent when self-hosted + anonymized + no third-party
// sharing). Country/region/city geolocation still available via Matomo's
// pipeline-order (geo-lookup runs BEFORE the IP gets masked server-side).
//
// SPA-aware: `trackPageView` is called once at boot for SSG-rendered
// initial route, then on every `router.afterEach` for client-side
// navigation. Without this hook the Vue-router-based site/blog/docs
// pages would never increment past the landing view.

const MATOMO_TRACKER_URL = '/matomo/'
const MATOMO_SITE_ID = 1 // www.privycs.com

/**
 * Install Matomo on the given Vue app + router. Idempotent — safe to
 * call once per client mount; subsequent calls short-circuit if the
 * tracker is already loaded (defensive, in case ViteSSG hydration
 * re-runs the setup).
 *
 * @param {{ router: import('vue-router').Router, isClient: boolean }} ctx
 */
export function installMatomo({ router, isClient }) {
    // SSR / static-render pass must skip — there is no `window`, no
    // `document`, and no point in tracking a build-time pageview.
    if (!isClient || typeof window === 'undefined') return
    if (window.__privycs_matomo_installed) return
    window.__privycs_matomo_installed = true

    const _paq = (window._paq = window._paq || [])

    // Config — order matters: per Matomo docs, tracker-method calls
    // like setCustomDimension / setCookieDomain / disableCookies MUST
    // happen before the first `trackPageView`.
    _paq.push(['setDocumentTitle', document.domain + '/' + document.title])
    _paq.push(['setCookieDomain', '*.privycs.com'])
    _paq.push(['setDomains', ['*.privycs.com']])
    // Cookieless mode — no first-party tracking cookie set. Avoids the
    // DSGVO/ePrivacy cookie-consent requirement entirely.
    _paq.push(['disableCookies'])
    // NOTE: setDoNotTrack intentionally NOT enabled. Privycs' analytics
    // stack is already privacy-strict (self-hosted, cookieless, server-
    // side IP-anonymized via Matomo's 2-byte mask, no third-party data
    // sharing). CNIL's analytics-exemption guidance explicitly accepts
    // this configuration without DNT honor. Setting DNT=true here would
    // silently drop ~30-40% of visits (every Firefox Private window,
    // Brave default, Safari ITP) without any additional privacy benefit
    // because the data we collect can no longer identify the visitor.
    _paq.push(['enableLinkTracking'])

    // Initial page-view for the SSG-rendered landing route. The router
    // hook below picks up every subsequent client-side navigation.
    _paq.push(['trackPageView'])

    // Async script-tag injection. Done last so the queued config above
    // is consumed in order when matomo.js eventually finishes loading.
    ; (function () {
        const u = MATOMO_TRACKER_URL
        _paq.push(['setTrackerUrl', u + 'matomo.php'])
        _paq.push(['setSiteId', MATOMO_SITE_ID])
        const d = document
        const g = d.createElement('script')
        const s = d.getElementsByTagName('script')[0]
        g.async = true
        g.src = u + 'matomo.js'
        if (s && s.parentNode) {
            s.parentNode.insertBefore(g, s)
        } else {
            d.head.appendChild(g)
        }
    })()

    // SPA-aware: emit a new pageview on every successful client-side
    // navigation. `afterEach` fires AFTER the DOM has updated, so
    // document.title reflects the new route's `<title>` (if the page
    // sets one via vue-meta or useHead).
    if (router && typeof router.afterEach === 'function') {
        router.afterEach((to) => {
            // Slight defer so any per-route title-mutation in a
            // mounted-hook lands before Matomo snapshots the title.
            window.setTimeout(() => {
                _paq.push(['setCustomUrl', window.location.pathname + window.location.search])
                _paq.push(['setDocumentTitle', document.domain + '/' + document.title])
                _paq.push(['deleteCustomVariables', 'page'])
                _paq.push(['trackPageView'])
                _paq.push(['enableLinkTracking'])
            }, 50)
            // Touch `to` so eslint doesn't flag it; the timeout
            // closure already captured `window.location` which the
            // router has updated by this point.
            void to
        })
    }
}
