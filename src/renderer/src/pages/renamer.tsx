import {
  ArrowSquareOutIcon,
  CheckIcon,
  FolderIcon,
  FolderOpenIcon,
  PencilSimpleIcon,
  TrashIcon
} from '@phosphor-icons/react'
import { useEffect, useState } from 'react'
import emptyPoster from '../assets/empty.png'
import { Button } from '../components/button'
import {
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuRoot,
  ContextMenuSeparator,
  ContextMenuTrigger
} from '../components/context-menu'
import { DropArea } from '../components/drop-area'
import { Input } from '../components/input'
import { Page, PageBlock, PageGroup } from '../components/page'
import { toast } from '../components/toast'
import { useAnimeStore } from '../store/anime'
import { cn } from '../utils/cn'

function formatShortDate(rawDate: string): string {
  const parts = rawDate.trim().split('-')
  const yy = (parts[0] ?? '1000').padStart(4, '0').slice(-2)
  const mm = (parts[1] ?? '01').padStart(2, '0')
  const dd = (parts[2] ?? '01').padStart(2, '0')
  return `${yy}-${mm}-${dd}`
}

function getPosterSrc(posterPath: string): string {
  if (!posterPath) return emptyPoster
  const normalized = posterPath.replaceAll('\\', '/')
  const fileName = normalized.split('/').pop()
  if (!fileName) return emptyPoster
  return `poster://cache/${encodeURIComponent(fileName)}`
}

function getParentDir(filePath: string): string {
  const normalized = filePath.replace(/[\\/]+$/, '')
  const lastSlash = Math.max(normalized.lastIndexOf('/'), normalized.lastIndexOf('\\'))
  return lastSlash > 0 ? normalized.slice(0, lastSlash) : normalized
}

export function Renamer(): React.JSX.Element {
  const animeList = useAnimeStore((s) => s.animeList)
  const selectedRow = useAnimeStore((s) => s.selectedRow)
  const isAnalyzing = useAnimeStore((s) => s.isAnalyzing)
  const progressValue = useAnimeStore((s) => s.progressValue)
  const progressMax = useAnimeStore((s) => s.progressMax)
  const stateText = useAnimeStore((s) => s.stateText)

  const selectRow = useAnimeStore((s) => s.selectRow)
  const addFolders = useAnimeStore((s) => s.addFolders)
  const clearList = useAnimeStore((s) => s.clearList)
  const removeAnime = useAnimeStore((s) => s.removeAnime)
  const startAnalysis = useAnimeStore((s) => s.startAnalysis)
  const analyzeById = useAnimeStore((s) => s.analyzeById)
  const startRename = useAnimeStore((s) => s.startRename)

  const selectedAnime =
    selectedRow !== null && animeList[selectedRow] && animeList[selectedRow].final_name !== ''
      ? animeList[selectedRow]
      : null

  const [idInput, setIdInput] = useState('')
  const [posterWidth, setPosterWidth] = useState(142)

  useEffect(() => {
    setIdInput(selectedAnime ? selectedAnime.bangumi_id : '')
    if (!selectedAnime) setPosterWidth(142)
  }, [selectedAnime])

  const handleOpenBangumiUrl = (bangumiId: string): void => {
    if (bangumiId) {
      window.api.openExternal(`https://bgm.tv/subject/${bangumiId}`)
    } else {
      toast.warning({ title: '链接无效', description: '请先进行动画分析' })
    }
  }

  const handleEditBangumiId = (): void => {
    if (selectedRow === null || !animeList[selectedRow]) {
      toast.warning({ title: '请选择要修改的动画' })
      return
    }
    const idCurrent = animeList[selectedRow].bangumi_id
    const idNew = idInput.trim()

    if (!idNew) {
      toast.warning({ title: '请输入新的 Bangumi ID' })
    } else if (idCurrent === idNew) {
      toast.warning({ title: '未修改', description: '新的 ID 与当前 ID 一致' })
    } else {
      analyzeById(selectedRow, idNew)
    }
  }

  const handlePosterLoad = (e: React.SyntheticEvent<HTMLImageElement>): void => {
    const { naturalWidth, naturalHeight } = e.currentTarget
    if (!naturalWidth || !naturalHeight) return
    const ratio = naturalHeight / naturalWidth
    if (ratio >= 1.25 && ratio <= 1.55) {
      setPosterWidth(142)
    } else {
      setPosterWidth(Math.min(200, Math.round((naturalWidth * 198) / naturalHeight)))
    }
  }

  const progressRatio = Math.min(1, progressMax > 0 ? progressValue / progressMax : 0)
  const ringRadius = 8
  const ringCircumference = 2 * Math.PI * ringRadius
  const ringOffset = ringCircumference * (1 - progressRatio)

  return (
    <Page>
      {/* 上区：拖拽区 + 动画列表 */}
      <PageBlock className="flex-1 min-h-0">
        <DropArea title="松开以添加动画文件夹" onFileDrop={addFolders}>
          {animeList.length === 0 ? (
            <div className="flex-1 flex-center flex-col gap-3 text-secondary">
              <FolderOpenIcon className="size-10 text-accent/80" weight="light" />
              <span>将动画文件夹拖入窗口中开始</span>
            </div>
          ) : (
            <div className="flex-1 flex flex-col min-w-0 overflow-hidden">
              <div className="grid grid-cols-[52px_44%_27%_1fr] items-center h-9 px-3 border-b bg-background-dark/40 text-xs font-medium text-secondary shrink-0">
                <div className="text-center">ID</div>
                <div className="px-2">动画文件夹</div>
                <div className="px-2">动画名</div>
                <div className="px-2">首季动画名</div>
              </div>

              <div className="flex-1 overflow-auto p-1.5 space-y-0.5">
                {animeList.map((anime, idx) => {
                  const isSelected = selectedRow === idx
                  const col2Text = anime.final_name !== '' ? anime.name_cn : (anime.status ?? '')
                  const col3Text =
                    anime.final_name !== ''
                      ? anime.fs_name_cn
                      : anime.failed
                        ? '==> 动画获取失败（逃'
                        : ''

                  return (
                    <ContextMenuRoot key={anime.file_path}>
                      <ContextMenuTrigger asChild>
                        <div
                          onClick={() => selectRow(idx)}
                          className={cn(
                            'relative grid grid-cols-[52px_44%_27%_1fr] items-center h-8.5 px-1.5 rounded-sm cursor-pointer transition-colors',
                            idx % 2 === 1 && !isSelected && 'bg-muted/15',
                            isSelected ? 'bg-accent/15' : 'hover:bg-muted/30'
                          )}
                        >
                          {isSelected && (
                            <div className="absolute left-0 w-0.75 h-4 rounded-full bg-accent" />
                          )}
                          <div className="text-center text-xs text-secondary tabular-nums">
                            {idx + 1}
                          </div>
                          <div className="px-2 truncate" title={anime.file_name}>
                            {anime.file_name}
                          </div>
                          <div
                            className={cn(
                              'px-2 truncate',
                              anime.final_name === '' && 'text-secondary'
                            )}
                            title={col2Text}
                          >
                            {col2Text}
                          </div>
                          <div
                            className={cn('px-2 truncate', anime.failed && 'text-error')}
                            title={col3Text}
                          >
                            {col3Text}
                          </div>
                        </div>
                      </ContextMenuTrigger>

                      <ContextMenuContent>
                        <ContextMenuItem
                          title="在 Bangumi 中查看"
                          icon={<ArrowSquareOutIcon className="size-4" />}
                          onSelect={() => handleOpenBangumiUrl(anime.bangumi_id)}
                        />
                        <ContextMenuSeparator />
                        <ContextMenuItem
                          title="打开此文件夹"
                          icon={<FolderOpenIcon className="size-4" />}
                          onSelect={() => window.api.openFolder(anime.file_path)}
                        />
                        <ContextMenuItem
                          title="打开上级文件夹"
                          icon={<FolderIcon className="size-4" />}
                          onSelect={() => window.api.openFolder(getParentDir(anime.file_path))}
                        />
                        <ContextMenuSeparator />
                        <ContextMenuItem
                          title="删除此动画"
                          icon={<TrashIcon className="size-4" />}
                          danger
                          onSelect={() => removeAnime(idx)}
                        />
                      </ContextMenuContent>
                    </ContextMenuRoot>
                  )
                })}
              </div>
            </div>
          )}
        </DropArea>
      </PageBlock>

      {/* 中区：选中动画详情 + 关联动画 */}
      <PageGroup className="h-58">
        <PageBlock className="flex-1 min-w-0 p-4 gap-4 items-center">
          <div
            className="h-49.5 rounded-md overflow-hidden border bg-background-dark/50 shrink-0 flex-center"
            style={{ width: posterWidth }}
          >
            <img
              src={selectedAnime ? getPosterSrc(selectedAnime.poster) : emptyPoster}
              alt={selectedAnime ? selectedAnime.name_cn : '暂无动画'}
              className="w-full h-full object-cover"
              draggable={false}
              onLoad={handlePosterLoad}
            />
          </div>

          <div className="flex-1 min-w-0 h-full flex flex-col justify-between">
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0 flex-1">
                <div className="text-base font-semibold truncate">
                  {selectedAnime ? selectedAnime.name_cn : '暂无动画'}
                </div>
                <div className="text-xs text-secondary truncate mt-0.5">
                  {selectedAnime ? selectedAnime.name_jp : '请先选中一个动画以展示详细信息'}
                </div>
              </div>

              <div className="flex items-center gap-1.5 shrink-0">
                <Input
                  value={idInput}
                  placeholder="Bangumi ID"
                  className="w-32"
                  onChange={(e) => {
                    const val = e.target.value
                    if (/^\d*$/.test(val)) setIdInput(val)
                  }}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') handleEditBangumiId()
                  }}
                />
                <Button
                  className="px-2.5"
                  title="手动指定 Bangumi ID"
                  onClick={handleEditBangumiId}
                >
                  <CheckIcon className="size-4" />
                </Button>
              </div>
            </div>

            <div className="h-px bg-border my-2" />

            <div className="flex-1 flex flex-col justify-center gap-1.5 text-[13px] min-w-0">
              <div className="flex items-center gap-6">
                <span className="text-secondary">
                  类型：<span className="text-primary">{selectedAnime?.type ?? '-'}</span>
                </span>
                <span className="text-secondary">
                  放送日期：
                  <span className="text-primary">{selectedAnime?.release_raw ?? '-'}</span>
                </span>
                <span className="text-secondary">
                  当前评分：<span className="text-primary">{selectedAnime?.score ?? '-'}</span>
                </span>
              </div>
              <div className="truncate text-secondary" title={selectedAnime?.file_name ?? ''}>
                文件名：<span className="text-primary">{selectedAnime?.file_name ?? '-'}</span>
              </div>
              <div
                className="truncate text-secondary"
                title={selectedAnime ? selectedAnime.final_name.replaceAll('/', ' / ') : ''}
              >
                重命名结果：
                <span className="text-primary font-medium">
                  {selectedAnime ? selectedAnime.final_name.replaceAll('/', ' / ') : '-'}
                </span>
              </div>
            </div>
          </div>
        </PageBlock>

        <PageBlock className="w-72 shrink-0 flex-col">
          <div className="flex items-center justify-between h-9 px-3 border-b bg-background-dark/40 text-xs font-medium text-secondary shrink-0">
            <span>关联动画</span>
            {selectedAnime && selectedAnime.relate.length > 0 && (
              <span>{selectedAnime.relate.length} 项</span>
            )}
          </div>

          {selectedAnime && selectedAnime.relate.length > 0 ? (
            <div className="flex-1 overflow-auto p-1.5 space-y-0.5">
              {selectedAnime.relate.map((item) => {
                const isCurrent = item.id === selectedAnime.bangumi_id
                const label = `[${formatShortDate(item.date)}] ${item.nameCN}`

                return (
                  <ContextMenuRoot key={item.id}>
                    <ContextMenuTrigger asChild>
                      <div
                        title={label}
                        className={cn(
                          'relative flex items-center h-7.5 px-2.5 rounded-sm text-[13px] truncate cursor-pointer transition-colors',
                          isCurrent
                            ? 'bg-accent/15 text-accent font-medium'
                            : 'hover:bg-muted/30 text-primary'
                        )}
                      >
                        {isCurrent && (
                          <div className="absolute left-0 w-0.75 h-3.5 rounded-full bg-accent" />
                        )}
                        <span className="truncate">{label}</span>
                      </div>
                    </ContextMenuTrigger>

                    <ContextMenuContent>
                      <ContextMenuItem
                        title="更正为这个动画"
                        icon={<PencilSimpleIcon className="size-4" />}
                        onSelect={() => {
                          if (selectedRow !== null) analyzeById(selectedRow, item.id)
                        }}
                      />
                      <ContextMenuSeparator />
                      <ContextMenuItem
                        title="在 Bangumi 中查看"
                        icon={<ArrowSquareOutIcon className="size-4" />}
                        onSelect={() => handleOpenBangumiUrl(item.id)}
                      />
                    </ContextMenuContent>
                  </ContextMenuRoot>
                )
              })}
            </div>
          ) : (
            <div className="flex-1 flex-center text-xs text-secondary">暂无搜索结果</div>
          )}
        </PageBlock>
      </PageGroup>

      {/* 下区：状态与操作栏 */}
      <PageBlock className="items-center justify-between gap-3 px-4 py-3" last>
        <div className="flex items-center gap-2.5 min-w-0">
          {isAnalyzing && (
            <svg className="size-5 shrink-0" viewBox="0 0 20 20">
              <circle
                cx="10"
                cy="10"
                r={ringRadius}
                fill="none"
                className="stroke-muted/40"
                strokeWidth="2.6"
              />
              <circle
                cx="10"
                cy="10"
                r={ringRadius}
                fill="none"
                className="stroke-accent transition-all duration-150"
                strokeWidth="2.6"
                strokeLinecap="round"
                strokeDasharray={ringCircumference}
                strokeDashoffset={ringOffset}
                transform="rotate(-90 10 10)"
              />
            </svg>
          )}
          <span className="text-[13px] text-secondary truncate">
            {stateText || (animeList.length > 0 ? `已添加 ${animeList.length} 个文件夹` : '')}
          </span>
        </div>

        <div className="flex items-center gap-2 shrink-0">
          <Button className="w-26" disabled={isAnalyzing} onClick={clearList}>
            清空列表
          </Button>
          <div className="w-px h-4 bg-border mx-1" />
          <Button className="w-26" disabled={isAnalyzing} onClick={startAnalysis}>
            开始分析
          </Button>
          <Button variant="primary" className="w-26" disabled={isAnalyzing} onClick={startRename}>
            重命名
          </Button>
        </div>
      </PageBlock>
    </Page>
  )
}
