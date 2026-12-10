export const CURRENT_VERSION = '2.1.0'

export async function fetchLatestVersion(fetchImpl: typeof fetch = fetch): Promise<string | null> {
  const url = 'https://raw.githubusercontent.com/nuthx/bangumi-renamer/main/build-mac.spec'
  try {
    const response = await fetchImpl(url)
    if (!response.ok) return null
    const text = await response.text()
    const match = text.match(/version\s*=\s*'(\d+\.\d+\.\d+)'/)
    return match ? match[1] : null
  } catch {
    return null
  }
}

export async function checkHasUpdate(fetchImpl: typeof fetch = fetch): Promise<boolean> {
  const latest = await fetchLatestVersion(fetchImpl)
  if (!latest) return false
  return latest !== CURRENT_VERSION
}
