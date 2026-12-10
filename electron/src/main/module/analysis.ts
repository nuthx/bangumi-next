import fs from 'fs'
import path from 'path'
import type { AnalysisProgressEvent, AnimeItem } from '../../shared/types'
import { anilistSearch } from './api/anilist'
import { bangumiIDSearch, bangumiSubject } from './api/bangumi'
import { bangumiLink } from './api/bangumiLink'
import { getRomaji } from './anitopy'
import { getPosterFolder, readConfig } from './config'
import { formatDateArrow } from './dateFormat'
import { sanitizeName } from './utils'

const TOTAL_PROCESS = 5

export interface AnalysisOptions {
  manualId?: string
  baseDir?: string
  fetchImpl?: typeof fetch
  onProgress?: (event: AnalysisProgressEvent) => void
}

export async function downloadPoster(
  posterUrl: string,
  baseDir?: string,
  fetchImpl: typeof fetch = fetch
): Promise<string> {
  if (!posterUrl) return ''
  const fileName = path.basename(new URL(posterUrl).pathname)
  const posterPath = path.join(getPosterFolder(baseDir), fileName)

  if (!fs.existsSync(posterPath)) {
    const response = await fetchImpl(posterUrl)
    if (response.ok) {
      const arrayBuffer = await response.arrayBuffer()
      fs.writeFileSync(posterPath, Buffer.from(arrayBuffer))
    }
  }

  return posterPath
}

export function getFinal(anime: AnimeItem, baseDir?: string): AnimeItem {
  if (!anime.release_raw) return anime

  const dateFormat = readConfig('Format', 'date_format', baseDir)
  const renameFormat = readConfig('Format', 'rename_format', baseDir)

  anime.release = formatDateArrow(anime.release_raw, dateFormat)
  anime.release_end = formatDateArrow(anime.release_end_raw || '1000-01-01', dateFormat)

  const replacements: Record<string, string> = {
    name_jp: anime.name_jp,
    name_cn: anime.name_cn,
    fs_name_cn: anime.fs_name_cn,
    bangumi_id: anime.bangumi_id,
    type: anime.type,
    typecode: anime.typecode,
    episodes: anime.episodes,
    score: anime.score,
    release: anime.release,
    release_end: anime.release_end,
    release_week: anime.release_week
  }

  const finalName = renameFormat.replace(/\{(.*?)\}/g, (match, key: string) =>
    key in replacements ? replacements[key] : match
  )

  anime.final_name = finalName
  anime.final_dir = path.dirname(anime.file_path)
  anime.final_path = path.join(anime.final_dir, path.normalize(finalName))

  return anime
}

export async function analyzeAnime(
  inputAnime: AnimeItem,
  options: AnalysisOptions = {}
): Promise<AnimeItem> {
  const { manualId = '', baseDir, fetchImpl = fetch, onProgress } = options
  const anime: AnimeItem = { ...inputAnime, failed: false, status: '' }

  const emitState = (state: string): void => {
    anime.status = state
    onProgress?.({ type: 'anime_state', animeId: anime.id, state })
  }

  const emitProgress = (addedCount: number): void => {
    onProgress?.({ type: 'progress', animeId: anime.id, addedCount })
  }

  // 1. 提取罗马名
  if (!manualId) {
    emitState(`==> [1/${TOTAL_PROCESS}] 提取罗马名`)
    const nameRomaji = getRomaji(anime.file_name)
    if (nameRomaji) {
      anime.name_romaji = nameRomaji
      emitProgress(1)
    } else {
      anime.failed = true
      emitProgress(TOTAL_PROCESS - 1)
      return anime
    }
  }

  // 2. 使用 anilist 搜索日文名
  if (!manualId) {
    emitState(`==> [2/${TOTAL_PROCESS}] 搜索日文名`)
    const nameJpAnilist = await anilistSearch(anime.name_romaji, fetchImpl)
    if (nameJpAnilist) {
      anime.name_jp_anilist = nameJpAnilist
      emitProgress(1)
    } else {
      anime.failed = true
      emitProgress(TOTAL_PROCESS - 2)
      return anime
    }
  }

  // 3. 搜索 bangumi id
  let bangumiId = manualId
  if (!manualId) {
    emitState(`==> [3/${TOTAL_PROCESS}] 搜索动画条目`)
    const searchedId = await bangumiIDSearch(anime.name_jp_anilist, fetchImpl)
    if (searchedId) {
      bangumiId = searchedId
      anime.bangumi_id = bangumiId
      emitProgress(1)
    } else {
      anime.failed = true
      emitProgress(TOTAL_PROCESS - 3)
      return anime
    }
  } else {
    anime.bangumi_id = bangumiId
  }

  // 4. 搜索动画详细信息
  emitState(`==> [4/${TOTAL_PROCESS}] 搜索动画信息`)
  const subject = await bangumiSubject(bangumiId, fetchImpl)
  if (subject) {
    anime.name_jp = sanitizeName(subject.name_jp)
    anime.name_cn = sanitizeName(subject.name_cn)
    anime.poster_url = subject.poster
    anime.type = subject.type
    anime.typecode = subject.typecode
    anime.release_raw = subject.release_raw
    anime.release_end_raw = subject.release_end_raw
    anime.release_week = subject.release_week
    anime.episodes = subject.episodes
    anime.score = subject.score
    emitProgress(1)
  } else {
    anime.failed = true
    emitProgress(TOTAL_PROCESS - 4)
    return anime
  }

  // 5. 搜索关联条目
  emitState(`==> [5/${TOTAL_PROCESS}] 搜索关联条目`)
  const relateAnime = await bangumiLink(anime, fetchImpl)
  if (relateAnime && relateAnime.length > 0) {
    const fsAnime = relateAnime.find((item) => item.platform === 'TV') ?? relateAnime[0]
    anime.fs_id = fsAnime.id
    anime.fs_name_cn = sanitizeName(fsAnime.nameCN)
    anime.relate = relateAnime
    emitProgress(1)
  } else {
    anime.failed = true
    emitProgress(TOTAL_PROCESS - 5)
    return anime
  }

  // 6. 下载海报
  anime.poster = await downloadPoster(anime.poster_url, baseDir, fetchImpl)

  // 7. 写入重命名结果
  getFinal(anime, baseDir)
  anime.status = ''
  anime.failed = false

  onProgress?.({ type: 'anime_done', animeId: anime.id, anime })
  return anime
}

export async function pingEndpoint(url: string, fetchImpl: typeof fetch = fetch): Promise<boolean> {
  for (let retry = 0; retry < 3; retry++) {
    try {
      const response = await fetchImpl(url)
      if (response.status === 200) {
        return true
      }
    } catch {
      // retry
    }
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return false
}
