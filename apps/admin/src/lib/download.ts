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

/**
 * Saves text generated in the browser (for example an import error report)
 * through a transient object URL. Reports built from already-fetched response
 * data need no server round-trip and therefore add no audit entry.
 */
export function triggerTextDownload(filename: string, content: string, mime = 'text/csv;charset=utf-8'): void {
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.rel = 'noopener'
  link.style.display = 'none'
  document.body.appendChild(link)
  link.click()
  link.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 0)
}
