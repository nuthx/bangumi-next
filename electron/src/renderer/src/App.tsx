import React, { useCallback, useEffect, useRef, useState } from 'react'
import type { AnimeItem } from '../../shared/types'
import emptyPoster from './assets/empty.png'
import { AboutModal } from './components/AboutModal'
import { ContextMenu, type ContextMenuItem } from './components/ContextMenu'
import {
  DeleteIcon,
  EditLabelIcon,
  FolderIcon,
  InfoIcon,
  LinkIcon,
  SettingIcon
} from './components/Icons'
import { SettingModal } from './components/SettingModal'
import { ToastContainer, type ToastItem, type ToastState } from './components/Toast'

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

interface MenuState {
  x: number
  y: number
  items: ContextMenuItem[]
}

function App(): React.JSX.Element {
  const [version, setVersion] = useState('2.1.0')
  const [hasUpdate, setHasUpdate] = useState(false)

  const [animeList, setAnimeList] = useState<AnimeItem[]>([])
  const animeIdRef = useRef(0)
  const [selectedRow, setSelectedRow] = useState<number | null>(null)
  const [idInput, setIdInput] = useState('')

  const [isAnalyzing, setIsAnalyzing] = useState(false)
  const [progressValue, setProgressValue] = useState(0)
  const [progressMax, setProgressMax] = useState(1)
  const [stateText, setStateText] = useState('')

  const [isDragging, setIsDragging] = useState(false)
  const dragDepthRef = useRef(0)

  const [showAbout, setShowAbout] = useState(false)
  const [showSetting, setShowSetting] = useState(false)
  const [contextMenu, setContextMenu] = useState<MenuState | null>(null)

  const [toasts, setToasts] = useState<ToastItem[]>([])
  const toastIdRef = useRef(0)

  const [posterWidth, setPosterWidth] = useState(150)

  const showToast = useCallback((state: ToastState, title: string, content: string) => {
    const id = ++toastIdRef.current
    setToasts((prev) => [...prev, { id, state, title, content }])
    setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id))
    }, 2000)
  }, [])

  const dismissToast = useCallback((id: number) => {
    setToasts((prev) => prev.filter((t) => t.id !== id))
  }, [])

  useEffect(() => {
    window.api.getVersion().then((v) => {
      setVersion(v)
      document.title = `BangumiRenamer ${v}`
    })
    window.api.checkUpdate().then((update) => {
      if (update) setHasUpdate(true)
    })
  }, [])

  useEffect(() => {
    const unsubscribe = window.api.onAnalysisProgress((event) => {
      if (event.type === 'anime_state' && event.state !== undefined) {
        setAnimeList((prev) =>
          prev.map((item) => (item.id === event.animeId ? { ...item, status: event.state } : item))
        )
      } else if (event.type === 'progress' && event.addedCount !== undefined) {
        setProgressValue((prev) => prev + event.addedCount!)
      } else if (event.type === 'anime_done' && event.anime) {
        setAnimeList((prev) =>
          prev.map((item) => (item.id === event.animeId ? event.anime! : item))
        )
      }
    })
    return unsubscribe
  }, [])

  const selectedAnime =
    selectedRow !== null && animeList[selectedRow] && animeList[selectedRow].final_name !== ''
      ? animeList[selectedRow]
      : null

  const selectRow = useCallback((row: number | null, list: AnimeItem[]) => {
    setSelectedRow(row)
    const target = row !== null && list[row] && list[row].final_name !== '' ? list[row] : null
    setIdInput(target ? target.bangumi_id : '')
    if (!target) setPosterWidth(150)
  }, [])

  const handleDragEnter = (e: React.DragEvent): void => {
    e.preventDefault()
    dragDepthRef.current += 1
    setIsDragging(true)
  }

  const handleDragOver = (e: React.DragEvent): void => {
    e.preventDefault()
  }

  const handleDragLeave = (e: React.DragEvent): void => {
    e.preventDefault()
    dragDepthRef.current -= 1
    if (dragDepthRef.current <= 0) {
      dragDepthRef.current = 0
      setIsDragging(false)
    }
  }

  const handleDrop = async (e: React.DragEvent): Promise<void> => {
    e.preventDefault()
    dragDepthRef.current = 0
    setIsDragging(false)

    const files = Array.from(e.dataTransfer.files)
    if (files.length === 0) return

    const filePaths = files.map((file) => window.api.getPathForFile(file)).filter(Boolean)
    if (filePaths.length === 0) return

    const result = await window.api.addFolders(animeIdRef.current, animeList, filePaths)
    animeIdRef.current = result.animeId
    setAnimeList(result.animeList)
  }

  const handleCleanTable = (): void => {
    if (animeList.length === 0) {
      showToast('warning', '', '列表为空')
      return
    }
    animeIdRef.current = 0
    setAnimeList([])
    setSelectedRow(null)
    setIdInput('')
    setProgressValue(0)
    setStateText('')
    showToast('success', '', '列表已清空')
  }

  const handleStartAnalysis = async (): Promise<void> => {
    if (animeList.length === 0) {
      showToast('warning', '', '请先添加文件夹')
      return
    }

    setIsAnalyzing(true)
    setSelectedRow(null)
    setProgressValue(0)
    setProgressMax(animeList.length * 6)
    setStateText('正在分析中，请稍后')

    const startTime = Date.now()
    const results = await window.api.analyzeAll(animeList)
    const elapsed = ((Date.now() - startTime) / 1000).toFixed(1)

    setAnimeList(results)
    setIsAnalyzing(false)
    if (results.length > 0) {
      selectRow(0, results)
    }
    setStateText(`分析完成，共${results.length}个动画，耗时${elapsed}秒`)
  }

  const handleAnalyzeById = async (row: number, bangumiId: string): Promise<void> => {
    const target = animeList[row]
    if (!target) return

    setStateText('正在重新分析，请稍后')
    const updated = await window.api.analyzeById(target, bangumiId)

    const nextList = animeList.map((item, idx) => (idx === row ? updated : item))
    setAnimeList(nextList)
    if (updated.final_name) {
      setStateText(`搜索完成：${updated.name_cn}`)
      selectRow(row, nextList)
    } else {
      setStateText('搜索失败，请检查 Bangumi ID')
      showToast('warning', '', '未找到对应的动画信息')
    }
  }

  const handleEditBangumiId = (): void => {
    if (selectedRow === null || !animeList[selectedRow]) {
      showToast('warning', '', '请选择要修改的动画')
      return
    }
    const idCurrent = animeList[selectedRow].bangumi_id
    const idNew = idInput.trim()

    if (!idNew) {
      showToast('warning', '', '请输入新的Bangumi ID')
    } else if (idCurrent === idNew) {
      showToast('warning', '未修改', '新的ID与当前ID一致')
    } else {
      handleAnalyzeById(selectedRow, idNew)
    }
  }

  const handleOpenBangumiUrl = (bangumiId: string): void => {
    if (bangumiId) {
      window.api.openExternal(`https://bgm.tv/subject/${bangumiId}`)
    } else {
      showToast('warning', '链接无效', '请先进行动画分析')
    }
  }

  const handleRemoveAnime = (row: number): void => {
    setAnimeList((prev) => {
      const next = prev.filter((_, idx) => idx !== row).map((item, idx) => ({ ...item, id: idx }))
      animeIdRef.current = next.length
      return next
    })
    setSelectedRow((prev) => {
      if (prev === null) return null
      if (prev === row) return null
      return prev > row ? prev - 1 : prev
    })
  }

  const handleStartRename = async (): Promise<void> => {
    const result = await window.api.renameAll(animeList)
    if (!result.ok) {
      showToast('warning', '', result.error ?? '重命名失败')
      return
    }
    animeIdRef.current = 0
    setAnimeList([])
    setSelectedRow(null)
    setIdInput('')
    setProgressValue(0)
    setStateText('')
    showToast('success', '', '重命名完成')
  }

  const handleSaveSetting = async (
    renameFormat: string,
    dateFormat: string
  ): Promise<string | null> => {
    const result = await window.api.saveConfig(renameFormat, dateFormat, animeList)
    if (!result.ok) {
      return result.error ?? '配置保存失败'
    }
    if (result.animeList) {
      setAnimeList(result.animeList)
    }
    showToast('success', '', '配置修改成功')
    return null
  }

  const handleTableContextMenu = (e: React.MouseEvent, row: number): void => {
    e.preventDefault()
    const anime = animeList[row]
    if (!anime) return
    setContextMenu({
      x: e.clientX,
      y: e.clientY,
      items: [
        {
          label: '在 Bangumi 中查看',
          icon: <LinkIcon size={14} />,
          onClick: () => handleOpenBangumiUrl(anime.bangumi_id)
        },
        { type: 'separator' },
        {
          label: '打开此文件夹',
          icon: <FolderIcon size={14} />,
          onClick: () => window.api.openFolder(anime.file_path)
        },
        {
          label: '打开上级文件夹',
          icon: <FolderIcon size={14} />,
          onClick: () => window.api.openFolder(getParentDir(anime.file_path))
        },
        { type: 'separator' },
        {
          label: '删除此动画',
          icon: <DeleteIcon size={14} />,
          danger: true,
          onClick: () => handleRemoveAnime(row)
        }
      ]
    })
  }

  const handleRelateContextMenu = (e: React.MouseEvent, relateId: string): void => {
    e.preventDefault()
    if (selectedRow === null) return
    setContextMenu({
      x: e.clientX,
      y: e.clientY,
      items: [
        {
          label: '更正为这个动画',
          icon: <EditLabelIcon size={14} />,
          onClick: () => handleAnalyzeById(selectedRow, relateId)
        },
        { type: 'separator' },
        {
          label: '在 Bangumi 中查看',
          icon: <LinkIcon size={14} />,
          onClick: () => handleOpenBangumiUrl(relateId)
        }
      ]
    })
  }

  const handlePosterLoad = (e: React.SyntheticEvent<HTMLImageElement>): void => {
    const { naturalWidth, naturalHeight } = e.currentTarget
    if (!naturalWidth || !naturalHeight) return
    const ratio = naturalHeight / naturalWidth
    if (ratio >= 1.25 && ratio <= 1.55) {
      setPosterWidth(150)
    } else {
      setPosterWidth(Math.round((naturalWidth * 210) / naturalHeight))
    }
  }

  const progressRatio = Math.min(1, progressMax > 0 ? progressValue / progressMax : 0)
  const ringRadius = 9
  const ringCircumference = 2 * Math.PI * ringRadius
  const ringOffset = ringCircumference * (1 - progressRatio)

  return (
    <div
      className="app-shell"
      onDragEnter={handleDragEnter}
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
      onDrop={handleDrop}
    >
      <ToastContainer toasts={toasts} onDismiss={dismissToast} />

      {isDragging && (
        <div className="drop-overlay">
          <div className="drop-overlay-card">松开以添加动画文件夹</div>
        </div>
      )}

      {/* Header */}
      <header className="app-header">
        <div className="header-titles">
          <h1 className="app-title">BangumiRenamer</h1>
          <p className="app-subtitle">略微先进的动画文件夹重命名工具</p>
        </div>

        <div className="header-actions">
          {hasUpdate && (
            <button
              type="button"
              className="btn btn-primary btn-with-icon"
              onClick={() =>
                window.api.openExternal('https://github.com/nuthx/bangumi-renamer/releases/latest')
              }
            >
              <LinkIcon size={14} />
              <span>有新版本</span>
            </button>
          )}
          <button
            type="button"
            className="btn btn-icon"
            title="关于"
            onClick={() => setShowAbout(true)}
          >
            <InfoIcon size={16} />
          </button>
          <button
            type="button"
            className="btn btn-default btn-with-icon"
            onClick={() => setShowSetting(true)}
          >
            <SettingIcon size={15} />
            <span>设置</span>
          </button>
        </div>
      </header>

      {/* Main Card: Table + Info Panel */}
      <main className="main-card">
        <section className="table-frame">
          <div className="table-scroll">
            <table className="anime-table">
              <thead>
                <tr>
                  <th style={{ width: 48 }}>ID</th>
                  <th style={{ width: '44%' }}>动画文件夹</th>
                  <th style={{ width: '27%' }}>动画名</th>
                  <th style={{ width: '25%' }}>首季动画名</th>
                </tr>
              </thead>
              <tbody>
                {animeList.length === 0 ? (
                  <tr className="table-empty-row">
                    <td colSpan={4}>将动画文件夹拖入窗口中开始</td>
                  </tr>
                ) : (
                  animeList.map((anime, idx) => {
                    const isSelected = selectedRow === idx
                    const col2Text = anime.final_name !== '' ? anime.name_cn : (anime.status ?? '')
                    const col3Text =
                      anime.final_name !== ''
                        ? anime.fs_name_cn
                        : anime.failed
                          ? '==> 动画获取失败（逃'
                          : ''

                    return (
                      <tr
                        key={anime.file_path}
                        className={isSelected ? 'selected' : ''}
                        onClick={() => selectRow(idx, animeList)}
                        onContextMenu={(e) => handleTableContextMenu(e, idx)}
                      >
                        <td className="col-id">{idx + 1}</td>
                        <td className="col-ellipsis" title={anime.file_name}>
                          {anime.file_name}
                        </td>
                        <td className="col-ellipsis" title={col2Text}>
                          {col2Text}
                        </td>
                        <td className="col-ellipsis" title={col3Text}>
                          {col3Text}
                        </td>
                      </tr>
                    )
                  })
                )}
              </tbody>
            </table>
          </div>
        </section>

        <section className="info-frame">
          <div className="poster-wrapper" style={{ width: posterWidth, height: 210 }}>
            <img
              src={selectedAnime ? getPosterSrc(selectedAnime.poster) : emptyPoster}
              alt={selectedAnime ? selectedAnime.name_cn : '暂无动画'}
              className="poster-image"
              onLoad={handlePosterLoad}
            />
          </div>

          <div className="detail-panel">
            <div className="detail-header">
              <div className="detail-names">
                <div className="cn-name">{selectedAnime ? selectedAnime.name_cn : '暂无动画'}</div>
                <div className="jp-name">
                  {selectedAnime ? selectedAnime.name_jp : '请先选中一个动画以展示详细信息'}
                </div>
              </div>

              <div className="id-editor">
                <input
                  type="text"
                  className="id-input"
                  value={idInput}
                  placeholder="Bangumi ID"
                  onChange={(e) => {
                    const val = e.target.value
                    if (/^\d*$/.test(val)) setIdInput(val)
                  }}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') handleEditBangumiId()
                  }}
                />
                <button
                  type="button"
                  className="id-submit-btn"
                  title="手动指定 Bangumi ID"
                  onClick={handleEditBangumiId}
                >
                  <EditLabelIcon size={15} />
                </button>
              </div>
            </div>

            <div className="h-separator" />

            <div className="detail-meta">
              <div className="detail-line">类型：{selectedAnime ? selectedAnime.type : ''}</div>
              <div className="detail-line">
                放送日期：{selectedAnime ? selectedAnime.release_raw : ''}
              </div>
              <div className="detail-line">
                当前评分：{selectedAnime ? selectedAnime.score : ''}
              </div>
              <div className="detail-line col-ellipsis" title={selectedAnime?.file_name ?? ''}>
                文件名：{selectedAnime ? selectedAnime.file_name : ''}
              </div>
              <div
                className="detail-line col-ellipsis"
                title={selectedAnime ? selectedAnime.final_name.replaceAll('/', ' / ') : ''}
              >
                重命名结果：
                {selectedAnime ? selectedAnime.final_name.replaceAll('/', ' / ') : ''}
              </div>
            </div>
          </div>

          <div className="v-separator" />

          <div className="relate-panel">
            {selectedAnime && selectedAnime.relate.length > 0 ? (
              <ul className="relate-list">
                {selectedAnime.relate.map((item) => {
                  const isCurrent = item.id === selectedAnime.bangumi_id
                  return (
                    <li
                      key={item.id}
                      className={`relate-item${isCurrent ? ' current' : ''}`}
                      onContextMenu={(e) => handleRelateContextMenu(e, item.id)}
                      title={`[${formatShortDate(item.date)}] ${item.nameCN}`}
                    >
                      [{formatShortDate(item.date)}] {item.nameCN}
                    </li>
                  )
                })}
              </ul>
            ) : (
              <div className="relate-empty">暂无搜索结果</div>
            )}
          </div>
        </section>
      </main>

      {/* Footer Action Bar */}
      <footer className="app-footer">
        <div className="footer-status">
          {isAnalyzing && (
            <svg className="progress-ring" width="24" height="24" viewBox="0 0 24 24">
              <circle
                cx="12"
                cy="12"
                r={ringRadius}
                fill="none"
                stroke="#EAEAEA"
                strokeWidth="3.2"
              />
              <circle
                cx="12"
                cy="12"
                r={ringRadius}
                fill="none"
                stroke="#F09199"
                strokeWidth="3.2"
                strokeLinecap="round"
                strokeDasharray={ringCircumference}
                strokeDashoffset={ringOffset}
                transform="rotate(-90 12 12)"
              />
            </svg>
          )}
          <span className="state-label">{stateText}</span>
        </div>

        <div className="footer-actions">
          <button
            type="button"
            className="btn btn-default"
            style={{ width: 120 }}
            disabled={isAnalyzing}
            onClick={handleCleanTable}
          >
            清空列表
          </button>
          <div className="button-separator" />
          <button
            type="button"
            className="btn btn-default"
            style={{ width: 120 }}
            disabled={isAnalyzing}
            onClick={handleStartAnalysis}
          >
            开始分析
          </button>
          <button
            type="button"
            className="btn btn-primary"
            style={{ width: 120 }}
            disabled={isAnalyzing}
            onClick={handleStartRename}
          >
            重命名
          </button>
        </div>
      </footer>

      {contextMenu && (
        <ContextMenu
          x={contextMenu.x}
          y={contextMenu.y}
          items={contextMenu.items}
          onClose={() => setContextMenu(null)}
        />
      )}

      {showSetting && (
        <SettingModal onClose={() => setShowSetting(false)} onSave={handleSaveSetting} />
      )}

      {showAbout && <AboutModal version={version} onClose={() => setShowAbout(false)} />}
    </div>
  )
}

export default App
