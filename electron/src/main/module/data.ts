import fs from 'fs'
import path from 'path'
import type { AnimeItem } from '../../shared/types'

export function createAnimeData(
  animeId: number,
  animeList: AnimeItem[],
  filePaths: string[]
): { animeId: number; animeList: AnimeItem[] } {
  const nextList = [...animeList]
  let nextId = animeId

  for (let filePath of filePaths) {
    if (process.platform === 'win32') {
      filePath = filePath.replaceAll('/', '\\')
    }

    if (filePath.endsWith('/') || filePath.endsWith('\\')) {
      filePath = filePath.slice(0, -1)
    }

    if (!fs.existsSync(filePath) || !fs.statSync(filePath).isDirectory()) {
      continue
    }

    const exists = nextList.some((item) => item.file_path === filePath)
    if (exists) {
      continue
    }

    nextList.push({
      id: nextId,
      file_name: path.basename(filePath),
      file_path: filePath,
      final_name: '',
      final_dir: '',
      final_path: '',
      bangumi_id: '',
      name_jp: '',
      name_jp_anilist: '',
      name_romaji: '',
      name_cn: '',
      poster: '',
      poster_url: '',
      type: '',
      typecode: '',
      release: '',
      release_raw: '',
      release_end: '',
      release_end_raw: '',
      release_week: '',
      episodes: '',
      score: '',
      fs_id: '',
      fs_name_cn: '',
      relate: []
    })

    nextId += 1
  }

  return { animeId: nextId, animeList: nextList }
}
