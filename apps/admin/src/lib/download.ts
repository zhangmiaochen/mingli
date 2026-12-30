/**
 * Triggers a same-origin GET download (the admin session rides on the HttpOnly
 * cookie, so no CSRF header or fetch is needed). Kept separate for tests.
 */
export function triggerBrowserDownload(url: string): void {
  const link = document.createElement('a')
  link.href = url
  link.rel = 'noopener'
  link.style.display = 'none'
  document.body.appendChild(link)
  link.click()
  link.remove()
}
