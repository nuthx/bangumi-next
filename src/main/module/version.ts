import type { UpdateInfo } from '@/preload'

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

export async function fetchLatestRelease(
  fetchImpl: typeof fetch = fetch
): Promise<UpdateInfo | null> {
  try {
    const response = await fetchImpl(
      'https://api.github.com/repos/nuthx/bangumi-renamer/releases/latest',
      { headers: { 'User-Agent': 'bangumi-renamer' } }
    )
    if (!response.ok) return null
    const data = (await response.json()) as {
      tag_name?: string
      published_at?: string
      body?: string
    }
    const rawTag = data.tag_name?.replace(/^v/i, '') ?? ''
    if (!rawTag || rawTag === CURRENT_VERSION) return null
    return {
      version: rawTag,
      publishDate: (data.published_at ?? '').split('T')[0],
      releaseNotes: data.body ?? ''
    }
  } catch {
    return null
  }
}
