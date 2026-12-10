export async function anilistSearch(
  romajiName: string,
  fetchImpl: typeof fetch = fetch
): Promise<string | null> {
  const query = 'query ($id: String) {Media (search: $id, type: ANIME) {title {native}}}'
  const body = JSON.stringify({ query, variables: { id: romajiName } })

  try {
    const response = await fetchImpl('https://graphql.anilist.co', {
      method: 'POST',
      headers: {
        accept: 'application/json',
        'content-type': 'application/json'
      },
      body
    })

    const result = (await response.json()) as {
      data?: { Media?: { title?: { native?: string } } }
    }
    const nativeTitle = result?.data?.Media?.title?.native
    if (!nativeTitle) return null

    // 移除括号内容，例 22/7 （ナナブンノニジュウニ）
    return nativeTitle.replace(/（[^）]*）/g, '').trim()
  } catch (error) {
    console.error('anilistSearch:', error)
    return null
  }
}
