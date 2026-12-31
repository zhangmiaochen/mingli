import { afterEach, describe, expect, it } from 'vitest'

import {
  buildHash,
  navigate,
  parseHash,
  postLoginTarget,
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
    expect(parseHash('#/profiles')).toEqual({ name: 'profiles' })
    expect(parseHash('#/naming')).toEqual({ name: 'naming' })
    expect(parseHash('#/almanac')).toEqual({ name: 'almanac' })
    expect(parseHash('#/bazi')).toEqual({ name: 'bazi' })
    expect(parseHash('#/profiles/new')).toEqual({ name: 'profile-new' })
    expect(parseHash('#/profiles/p-123')).toEqual({ name: 'profile-detail', id: 'p-123' })
    expect(parseHash('#/profiles/p-123/edit')).toEqual({ name: 'profile-edit', id: 'p-123' })
    expect(parseHash('#/profiles/bad%2Fid')).toEqual({ name: 'overview' })
    expect(parseHash('#/something-else')).toEqual({ name: 'overview' })
  })

  it('reads a safe redirect on the login page and drops everything else', () => {
    expect(parseHash('#/login')).toEqual({ name: 'login' })
    expect(parseHash('#/login?redirect=%2Fverify')).toEqual({ name: 'login', redirect: '/verify' })
    expect(parseHash('#/login?redirect=%2Foverview')).toEqual({ name: 'login', redirect: '/overview' })
    expect(parseHash('#/login?redirect=%2Fprofiles%2Fp-1')).toEqual({ name: 'login', redirect: '/profiles/p-1' })
    expect(parseHash('#/login?redirect=https%3A%2F%2Fevil.example')).toEqual({ name: 'login' })
    expect(parseHash('#/login?redirect=%2F%2Fevil.example')).toEqual({ name: 'login' })
    expect(sanitizeRedirect('javascript:alert(1)')).toBeUndefined()
  })

  it('builds hash URLs and encodes the redirect', () => {
    expect(buildHash({ name: 'overview' })).toBe('#/overview')
    expect(buildHash({ name: 'verify' })).toBe('#/verify')
    expect(buildHash({ name: 'naming' })).toBe('#/naming')
    expect(buildHash({ name: 'almanac' })).toBe('#/almanac')
    expect(buildHash({ name: 'bazi' })).toBe('#/bazi')
    expect(buildHash({ name: 'profile-detail', id: 'p-1' })).toBe('#/profiles/p-1')
    expect(buildHash({ name: 'profile-new' })).toBe('#/profiles/new')
    expect(buildHash({ name: 'login' })).toBe('#/login')
    expect(buildHash({ name: 'login', redirect: '/verify' })).toBe('#/login?redirect=%2Fverify')
  })

  it('returns to the requested internal page after login', () => {
    expect(postLoginRoute('/verify')).toBe('verify')
    expect(postLoginRoute('/overview')).toBe('overview')
    expect(postLoginRoute('/profiles/new')).toBe('profile-new')
    expect(postLoginRoute('/profiles/p-1/edit')).toBe('profile-edit')
    expect(postLoginRoute(undefined)).toBe('overview')
    expect(postLoginTarget('/profiles/p-1')).toEqual({ name: 'profile-detail', id: 'p-1' })
    expect(postLoginTarget('https://evil.example/path')).toEqual({ name: 'overview' })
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
