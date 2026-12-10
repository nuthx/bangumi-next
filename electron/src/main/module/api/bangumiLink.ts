import type { AnimeItem, RelateAnime } from '../../../shared/types'

interface RawLinkNode {
  id: number | string
  name: string
  nameCN?: string
  date?: string
  type: number
  platform: string
}

export async function bangumiLink(
  anime: AnimeItem,
  fetchImpl: typeof fetch = fetch
): Promise<RelateAnime[] | null> {
  const bangumiId = anime.bangumi_id
  try {
    const bangumiIds = String(Math.floor(Number(bangumiId) / 1000))
    const mapIdRes = await fetchImpl(
      `https://cdn.jsdelivr.net/gh/ekibot/bangumi-link/node/${bangumiIds}/${bangumiId}`
    )
    const mapIdText = (await mapIdRes.text()).trim()
    const mapIdNum = Number(mapIdText)

    // Equivalent to Python's ValueError when node is not found in bangumi-link
    if (!mapIdRes.ok || !mapIdText || Number.isNaN(mapIdNum)) {
      return [
        {
          id: anime.bangumi_id,
          nameCN: anime.name_cn,
          date: anime.release_raw,
          type: 2,
          platform: anime.type
        }
      ]
    }

    const mapIds = String(Math.floor(mapIdNum / 1000))
    const mapRes = await fetchImpl(
      `https://cdn.jsdelivr.net/gh/ekibot/bangumi-link/map/${mapIds}/${mapIdText}.json`
    )
    const mapJson = (await mapRes.json()) as { node: RawLinkNode[] }

    const filtered: RelateAnime[] = mapJson.node
      .filter((item) => item.type === 2 && item.platform !== 'WEB')
      .map((item) => ({
        id: String(item.id),
        nameCN: item.nameCN ? item.nameCN : item.name,
        date: item.date ? item.date : '1000-01-01',
        type: item.type,
        platform: item.platform
      }))

    return filtered
  } catch (error) {
    console.error('bangumiLink:', error)
    return null
  }
}
