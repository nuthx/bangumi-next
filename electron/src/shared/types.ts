export interface RelateAnime {
  id: string
  nameCN: string
  date: string
  type: number
  platform: string
}

export interface AnimeItem {
  id: number
  file_name: string
  file_path: string
  final_name: string
  final_dir: string
  final_path: string
  bangumi_id: string
  name_jp: string
  name_jp_anilist: string
  name_romaji: string
  name_cn: string
  poster: string
  poster_url: string
  type: string
  typecode: string
  release: string
  release_raw: string
  release_end: string
  release_end_raw: string
  release_week: string
  episodes: string
  score: string
  fs_id: string
  fs_name_cn: string
  relate: RelateAnime[]
  status?: string
  failed?: boolean
}

export interface AppConfig {
  version: string
  rename_format: string
  date_format: string
  poster_folder: string
  log_folder: string
}

export interface AnalysisProgressEvent {
  type: 'anime_state' | 'progress' | 'anime_done'
  animeId: number
  state?: string
  addedCount?: number
  anime?: AnimeItem
}

export interface PingResult {
  anilist: boolean
  bangumi: boolean
}

export interface RenameResult {
  ok: boolean
  error?: string
}

export interface SaveConfigResult {
  ok: boolean
  error?: string
  animeList?: AnimeItem[]
}
