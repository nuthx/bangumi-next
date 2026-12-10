export interface BangumiSubjectInfo {
  name_jp: string
  name_cn: string
  poster: string
  type: string
  typecode: string
  release_raw: string
  release_end_raw: string
  release_week: string
  episodes: string
  score: string
}

const BANGUMI_HEADERS = {
  accept: 'application/json',
  'User-Agent': 'nuthx/bangumi-renamer'
}

export async function bangumiIDSearch(
  nameJp: string,
  fetchImpl: typeof fetch = fetch
): Promise<string | null> {
  const cleaned = nameJp.replaceAll('!', ' ').replaceAll('-', ' ').replaceAll('/', ' ').trim()
  const url = `https://api.bgm.tv/search/subject/${encodeURIComponent(cleaned)}?type=2&responseGroup=large&max_results=25`

  try {
    const response = await fetchImpl(url, {
      method: 'POST',
      headers: BANGUMI_HEADERS
    })
    const result = (await response.json()) as { list?: Array<{ id: number }> }
    const id = result?.list?.[0]?.id
    return id !== undefined ? String(id) : null
  } catch (error) {
    console.error('bangumiIDSearch:', error)
    return null
  }
}

interface BangumiSubjectResponse {
  name: string
  name_cn?: string
  platform: string
  date?: string
  eps?: number
  images: { medium: string }
  rating: { score: number }
  infobox?: Array<{ key: string; value: string | Array<{ v: string }> }>
}

export async function bangumiSubject(
  bangumiId: string,
  fetchImpl: typeof fetch = fetch
): Promise<BangumiSubjectInfo | null> {
  const url = `https://api.bgm.tv/v0/subjects/${encodeURIComponent(bangumiId)}`

  try {
    const response = await fetchImpl(url, {
      method: 'GET',
      headers: BANGUMI_HEADERS
    })
    const result = (await response.json()) as BangumiSubjectResponse

    let typecode: string
    if (result.platform === 'TV') {
      typecode = '01'
    } else if (result.platform === '剧场版') {
      typecode = '02'
    } else if (result.platform === 'OVA' || result.platform === 'OAD') {
      typecode = '03'
    } else {
      typecode = 'XBD'
    }

    let releaseEndRaw = '1000-01-01'
    let releaseWeek = '未知星期'

    if (Array.isArray(result.infobox)) {
      const endItem = result.infobox.find((item) => item.key === '播放结束')
      if (endItem && typeof endItem.value === 'string') {
        releaseEndRaw = endItem.value
          .replaceAll('年', '-')
          .replaceAll('月', '-')
          .replaceAll('日', '')
      }
      const weekItem = result.infobox.find((item) => item.key === '放送星期')
      if (weekItem && typeof weekItem.value === 'string') {
        releaseWeek = weekItem.value
      }
    }

    return {
      name_jp: result.name,
      name_cn: result.name_cn ? result.name_cn : result.name,
      poster: result.images.medium,
      type: result.platform,
      typecode,
      release_raw: result.date ? result.date : '1000-01-01',
      release_end_raw: releaseEndRaw,
      release_week: releaseWeek,
      episodes: result.eps ? String(result.eps) : '0',
      score: Number(result.rating.score).toFixed(1)
    }
  } catch (error) {
    console.error('bangumiSubject:', error)
    return null
  }
}
