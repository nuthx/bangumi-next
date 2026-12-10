import fs from 'fs'
import path from 'path'
import type { AnimeItem } from '../../shared/types'

function isSubPath(parentPath: string, targetPath: string): boolean {
  const rel = path.relative(parentPath, targetPath)
  return rel !== '' && !rel.startsWith('..') && !path.isAbsolute(rel)
}

export function checkRename(animeList: AnimeItem[]): string | null {
  if (animeList.length === 0) {
    return '请先添加动画'
  }

  const finalPathList = animeList.map((anime) => anime.final_path)
  const uniquePaths = new Set(finalPathList)

  if (finalPathList.every((p) => p === '')) {
    return '请先开始分析'
  }

  if (uniquePaths.size !== finalPathList.length) {
    return '存在重复的重命名结果'
  }

  for (const anime of animeList) {
    if (anime.final_path && isSubPath(anime.file_path, anime.final_path)) {
      return `无法将动画重命名到其子目录中：${anime.name_cn}`
    }
  }

  return null
}

export function startRename(animeList: AnimeItem[]): void {
  for (const anime of animeList) {
    if (anime.final_name !== '') {
      const currentPath = anime.file_path
      const finalPath = anime.final_path

      const targetParent = path.dirname(finalPath)
      if (!fs.existsSync(targetParent)) {
        fs.mkdirSync(targetParent, { recursive: true })
      }

      fs.renameSync(currentPath, finalPath)
    }
  }
}
