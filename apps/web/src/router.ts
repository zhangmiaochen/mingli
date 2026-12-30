import { shallowRef } from 'vue'

/**
 * A deliberately tiny hash router. R0 has three views; not adding vue-router
 * keeps the dependency surface (and the production bundle) at its minimum.
 * Hash URLs also mean the static Nginx config needs no SPA fallback rules for
 * deep links, although it does provide one.
 */
export type RouteName = 'overview' | 'verify' | 'login'
export type ProtectedPath = '/overview' | '/verify'

export interface AppRoute {
  name: RouteName
  /** Only ever an internal, allow-listed protected path. */
  redirect?: ProtectedPath
}

/** Block open redirects: only the two real in-app pages may be returned to after login. */
export function sanitizeRedirect(raw: string | null | undefined): ProtectedPath | undefined {
  return raw === '/overview' || raw === '/verify' ? raw : undefined
}

export function parseHash(hash: string): AppRoute {
  const raw = hash.startsWith('#') ? hash.slice(1) : hash
  const separator = raw.indexOf('?')
  const pathPart = separator === -1 ? raw : raw.slice(0, separator)
  const queryPart = separator === -1 ? '' : raw.slice(separator + 1)
  const path = pathPart.replace(/\/+$/, '')

  if (path === '/login') {
    const redirect = sanitizeRedirect(new URLSearchParams(queryPart).get('redirect'))
    return redirect ? { name: 'login', redirect } : { name: 'login' }
  }
  if (path === '/verify') {
    return { name: 'verify' }
  }
  return { name: 'overview' }
}

export function buildHash(route: AppRoute): string {
  if (route.name === 'login') {
    const redirect = sanitizeRedirect(route.redirect)
    return redirect ? `#/login?redirect=${encodeURIComponent(redirect)}` : '#/login'
  }
  return `#/${route.name}`
}

/** After login, only the verify page is worth returning to; everything else lands on the overview. */
export function postLoginRoute(redirect: ProtectedPath | undefined): 'overview' | 'verify' {
  return redirect === '/verify' ? 'verify' : 'overview'
}

function readCurrentHash(): string {
  return typeof window === 'undefined' ? '' : window.location.hash
}

export const route = shallowRef<AppRoute>(parseHash(readCurrentHash()))

export interface NavigateOptions {
  redirect?: ProtectedPath
  replace?: boolean
}

export function navigate(name: RouteName, options: NavigateOptions = {}): void {
  let next: AppRoute
  if (name === 'login') {
    const redirect = sanitizeRedirect(options.redirect)
    next = redirect ? { name: 'login', redirect } : { name: 'login' }
  } else {
    next = { name }
  }

  route.value = next

  if (typeof window === 'undefined') {
    return
  }
  const hash = buildHash(next)
  if (window.location.hash === hash) {
    return
  }
  if (options.replace) {
    window.history.replaceState(null, '', hash)
  } else {
    window.location.hash = hash
  }
}

/** Listen to manual hash edits / back-forward. Returns a disposer. */
export function startRouter(): () => void {
  if (typeof window === 'undefined') {
    return () => undefined
  }
  const sync = (): void => {
    const next = parseHash(window.location.hash)
    if (next.name !== route.value.name || next.redirect !== route.value.redirect) {
      route.value = next
    }
  }
  window.addEventListener('hashchange', sync)
  sync()
  return () => window.removeEventListener('hashchange', sync)
}

/** Test helper: point both the URL and the reactive route at a known place. */
export function resetRouterForTests(hash = ''): void {
  if (typeof window !== 'undefined') {
    window.history.replaceState(null, '', hash === '' ? '/' : hash)
  }
  route.value = parseHash(hash)
}
