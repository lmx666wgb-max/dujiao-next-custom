// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest'
import { applySiteIcon, resolveSiteIconHref } from './favicon'

describe('site favicon', () => {
  beforeEach(() => {
    document.head.innerHTML = ''
    localStorage.clear()
  })

  it('falls back to /favicon.ico when site icon is empty', () => {
    applySiteIcon('')
    const link = document.getElementById('site-favicon') as HTMLLinkElement
    expect(link.getAttribute('href')).toBe('/favicon.ico')
    expect(localStorage.getItem('dujiao_site_icon')).toBeNull()
  })

  it('caches a custom icon and clears it when removed', () => {
    applySiteIcon('/uploads/site/cat.png')
    const link = document.getElementById('site-favicon') as HTMLLinkElement
    expect(link.getAttribute('href')).toBe('/uploads/site/cat.png')
    expect(localStorage.getItem('dujiao_site_icon')).toBe('/uploads/site/cat.png')

    applySiteIcon(null)
    expect(link.getAttribute('href')).toBe('/favicon.ico')
    expect(localStorage.getItem('dujiao_site_icon')).toBeNull()
  })

  it('reuses the single link created by the boot script', () => {
    const bootLink = document.createElement('link')
    bootLink.id = 'site-favicon'
    bootLink.rel = 'icon'
    bootLink.href = '/favicon.ico'
    document.head.appendChild(bootLink)

    applySiteIcon('/uploads/site/cat.ico')
    expect(document.querySelectorAll('link#site-favicon')).toHaveLength(1)
    expect(bootLink.getAttribute('href')).toBe('/uploads/site/cat.ico')
    expect(resolveSiteIconHref('')).toBe('/favicon.ico')
  })
})