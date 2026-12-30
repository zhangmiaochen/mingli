import { afterEach, describe, expect, it } from 'vitest'

import {
  buildHash,
  navigate,
  parseHash,
  postLoginRoute,
  resetRouterForTests,
  route,
  sanitizeRedirect,
} from '@/router'

afterEach(() => {
  resetRouterForTests('')
})

describe('hash router', () => {
  it('maps known paths and falls back to the overview', () => {
    expect(parseHash('')).toEqual({ name: 'overview' })
    expect(parseHash('#/')).toEqual({ name: 'overview' })
    expect(parseHash('#/overview')).toEqual({ name: 'overview' })
    expect(parseHash('#/verify')).toEqual({ name: 'verify' })
    expect(parseHash('#/verify/')).toEqual({ name: 'verify' })
    expect(parseHash('#/something-else')).toEqual({ name: 'overview' })
  })

  it('reads a safe redirect on the login page and drops everything else', () => {
    expect(parseHash('#/login')).toEqual({ name: 'login' })
    expect(parseHash('#/login?redirect=%2Fverify')).toEqual({ name: 'login', redirect: '/verify' })
    expect(parseHash('#/login?redirect=%2Foverview')).toEqual({ name: 'login', redirect: '/overview' })
    expect(parseHash('#/login?redirect=https%3A%2F%2Fevil.example')).toEqual({ name: 'login' })
    expect(parseHash('#/login?redirect=%2F%2Fevil.example')).toEqual({ name: 'login' })
    expect(sanitizeRedirect('javascript:alert(1)')).toBeUndefined()
  })

  it('builds hash URLs and encodes the redirect', () => {
    expect(buildHash({ name: 'overview' })).toBe('#/overview')
    expect(buildHash({ name: 'verify' })).toBe('#/verify')
    expect(buildHash({ name: 'login' })).toBe('#/login')
    expect(buildHash({ name: 'login', redirect: '/verify' })).toBe('#/login?redirect=%2Fverify')
  })

  it('only returns to the verify page after login', () => {
    expect(postLoginRoute('/verify')).toBe('verify')
    expect(postLoginRoute('/overview')).toBe('overview')
    expect(postLoginRoute(undefined)).toBe('overview')
  })

  it('navigates with history replacement and updates the reactive route', () => {
    resetRouterForTests('#/overview')
    navigate('login', { redirect: '/verify', replace: true })
    expect(route.value).toEqual({ name: 'login', redirect: '/verify' })
    expect(window.location.hash).toBe('#/login?redirect=%2Fverify')

    navigate('verify', { replace: true })
    expect(route.value).toEqual({ name: 'verify' })
    expect(window.location.hash).toBe('#/verify')
  })
})
