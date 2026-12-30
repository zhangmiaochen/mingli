import { apiDownload } from './http'

/** Saves an already-fetched blob through a transient same-origin object URL. */
function saveBlob(blob: Blob, filename: string): void {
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

/**
 * Downloads the signed-in user's owned data export. The server chooses the
 * filename; only this user's profiles, snapshots, shares and sample records are
 * included.
 */
export async function exportMyData(): Promise<string> {
  const file = await apiDownload('/me/export', 'mingli-user-export.json')
  saveBlob(file.blob, file.filename)
  return file.filename
}
