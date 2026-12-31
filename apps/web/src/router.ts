import { shallowRef } from 'vue'

/**
 * A deliberately tiny hash router. R1 adds profile list / create / detail / edit
 * routes; not adding vue-router keeps the dependency surface minimal. Hash URLs
 * keep refresh and deep links working with the static Nginx config as-is.
 */
export type RouteName =
  | 'overview'
  | 'profiles'
  | 'profile-new'
  | 'profile-detail'
  | 'profile-edit'
  | 'naming'
  | 'almanac'
  | 'bazi'
  | 'verify'
  | 'login'

export interface AppRoute {
  name: RouteName
  /** Present only on profile-detail / profile-edit. */
  id?: string
  /** Internal path to return to after login; unknown / external targets are dropped. */
  redirect?: string
}

const PROFILE_ID_PATTERN = /^[A-Za-z0-9_-]{1,128}$/

function safeDecode(value: string): string | null {
  try {
    return decodeURIComponent(value)
  } catch {
    return null
  }
}

function parseProfileId(segment: string | undefined): string | null {
  if (segment === undefined || segment === '') {
    return null
  }
  const decoded = safeDecode(segment)
  return decoded !== null && PROFILE_ID_PATTERN.test(decoded) ? decoded : null
}

/**
 * Pure parser for internal paths (no query/hash). Returns null for anything
 * unknown so redirect validation can reject arbitrary targets.
 */
export function routeFromPath(rawPath: string): AppRoute | null {
  const withoutQuery = rawPath.split('?')[0] ?? ''
  const withoutHash = withoutQuery.split('#')[0] ?? ''
  const path = withoutHash.replace(/\/+$/, '') || '/'

  if (path === '/' || path === '/overview') {
    return { name: 'overview' }
  }
  if (path === '/verify') {
    return { name: 'verify' }
  }
  if (path === '/naming') {
    return { name: 'naming' }
  }
  if (path === '/almanac') {
    return { name: 'almanac' }
  }
  if (path === '/bazi') {
    return { name: 'bazi' }
  }
  if (path === '/profiles') {
    return { name: 'profiles' }
  }
  if (path === '/profiles/new') {
    return { name: 'profile-new' }
  }

  const editMatch = /^\/profiles\/([^/]+)\/edit$/.exec(path)
  if (editMatch !== null) {
    const id = parseProfileId(editMatch[1])
    return id === null ? null : { name: 'profile-edit', id }
  }

  const detailMatch = /^\/profiles\/([^/]+)$/.exec(path)
  if (detailMatch !== null) {
    const id = parseProfileId(detailMatch[1])
    return id === null ? null : { name: 'profile-detail', id }
  }
  return null
}

/** Canonical internal path for an in-app route. Missing profile ids fall back to the list. */
export function pathForRoute(route: AppRoute): string {
  switch (route.name) {
    case 'overview':
      return '/overview'
    case 'verify':
      return '/verify'
    case 'naming':
      return '/naming'
    case 'almanac':
      return '/almanac'
    case 'bazi':
      return '/bazi'
    case 'profiles':
      return '/profiles'
    case 'profile-new':
      return '/profiles/new'
    case 'profile-detail':
      return route.id ? `/profiles/${encodeURIComponent(route.id)}` : '/profiles'
    case 'profile-edit':
      return route.id ? `/profiles/${encodeURIComponent(route.id)}/edit` : '/profiles'
    case 'login':
      return '/login'
  }
}

/** Block open redirects: only real internal routes are returned; external / unknown targets become undefined. */
export function sanitizeRedirect(raw: string | null | undefined): string | undefined {
  if (!raw || !raw.startsWith('/') || raw.startsWith('//')) {
    return undefined
  }
  const target = routeFromPath(raw)
  if (target === null || target.name === 'login') {
    return undefined
  }
  return pathForRoute(target)
}

export function parseHash(hash: string): AppRoute {
  const raw = hash.startsWith('#') ? hash.slice(1) : hash
  const separator = raw.indexOf('?')
  const pathPart = separator === -1 ? raw : raw.slice(0, separator)
  const queryPart = separator === -1 ? '' : raw.slice(separator + 1)
  const path = pathPart.replace(/\/+$/, '') || '/'

  if (path === '/login') {
    const redirect = sanitizeRedirect(new URLSearchParams(queryPart).get('redirect'))
    return redirect ? { name: 'login', redirect } : { name: 'login' }
  }
  return routeFromPath(path) ?? { name: 'overview' }
}

export function postLoginTarget(redirect?: string): AppRoute {
  const target = sanitizeRedirect(redirect)
  if (target !== undefined) {
    const parsed = routeFromPath(target)
    if (parsed !== null && parsed.name !== 'login') {
      return parsed
    }
  }
  return { name: 'overview' }
}

export function postLoginRoute(redirect?: string): RouteName {
  return postLoginTarget(redirect).name
}

export function buildHash(route: AppRoute): string {
  if (route.name === 'login') {
    const redirect = sanitizeRedirect(route.redirect)
    return redirect ? `#/login?redirect=${encodeURIComponent(redirect)}` : '#/login'
  }
  return `#${pathForRoute(route)}`
}

function readCurrentHash(): string {
  return typeof window === 'undefined' ? '' : window.location.hash
}

export const route = shallowRef<AppRoute>(parseHash(readCurrentHash()))

export interface NavigateOptions {
  /** Profile id for profile-detail / profile-edit. */
  id?: string
  /** Internal path to return to after login (only used for the login route). */
  redirect?: string
  replace?: boolean
}

function routeFor(name: RouteName, id?: string): AppRoute {
  if (name === 'profile-detail' || name === 'profile-edit') {
    return id ? { name, id } : { name: 'profiles' }
  }
  return { name }
}

function applyRoute(next: AppRoute, replace: boolean): void {
  route.value = next
  if (typeof window === 'undefined') {
    return
  }
  const hash = buildHash(next)
  if (window.location.hash === hash) {
    return
  }
  if (replace) {
    window.history.replaceState(null, '', hash)
  } else {
    window.location.hash = hash
  }
}

export function navigate(name: RouteName, options: NavigateOptions = {}): void {
  let next: AppRoute
  if (name === 'login') {
    const redirect = sanitizeRedirect(options.redirect)
    next = redirect ? { name: 'login', redirect } : { name: 'login' }
  } else {
    next = routeFor(name, options.id)
  }
  applyRoute(next, options.replace === true)
}

/** Navigate to a pre-built route (used for post-login redirects and link-like targets). */
export function navigateTo(target: AppRoute, options: { replace?: boolean } = {}): void {
  let next: AppRoute
  if (target.name === 'login') {
    const redirect = sanitizeRedirect(target.redirect)
    next = redirect ? { name: 'login', redirect } : { name: 'login' }
  } else if ((target.name === 'profile-detail' || target.name === 'profile-edit') && !target.id) {
    next = { name: 'profiles' }
  } else {
    next = target
  }
  applyRoute(next, options.replace === true)
}

/** Listen to manual hash edits / back-forward. Returns a disposer. */
export function startRouter(): () => void {
  if (typeof window === 'undefined') {
    return () => undefined
  }
  const sync = (): void => {
    const next = parseHash(window.location.hash)
    if (next.name !== route.value.name || next.id !== route.value.id || next.redirect !== route.value.redirect) {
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
