import React, { useEffect, useState } from 'react'
import type { AppConfig } from '../../../shared/types'
import { ChevronDownIcon, FolderIcon } from './Icons'

const RENAME_PRESETS = [
  '{fs_name_cn}/[{typecode}] [{release}] {name_jp}',
  '{fs_name_cn}/[{score}] [{typecode}] [{release}] {name_jp}',
  '{type}/{name_cn} ({name_jp})',
  '[{release}] {name_cn} ({release_week})'
]

const DATE_PRESETS = ['YYMMDD', 'YYYY-MM', 'MMM YYYY']

const FORMAT_VARIABLES: Array<{ token: string; explain: string }> = [
  { token: 'name_jp', explain: '日文名' },
  { token: 'name_cn', explain: '中文名' },
  { token: 'fs_name_cn', explain: '首季中文名' },
  { token: 'bangumi_id', explain: 'Bangumi ID' },
  { token: 'type', explain: '动画类型' },
  { token: 'typecode', explain: '类型编号' },
  { token: 'episodes', explain: '章节数量' },
  { token: 'score', explain: '当前评分' },
  { token: 'release', explain: '放送开始日期' },
  { token: 'release_end', explain: '放送结束日期' },
  { token: 'release_week', explain: '放送星期' }
]

interface EditableComboProps {
  value: string
  options: string[]
  onChange: (value: string) => void
  width: number
}

function EditableCombo({ value, options, onChange, width }: EditableComboProps): React.JSX.Element {
  const [open, setOpen] = useState(false)

  return (
    <div className="combo-box" style={{ width }}>
      <input
        type="text"
        className="combo-input"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
      <button
        type="button"
        className="combo-toggle"
        onClick={() => setOpen((prev) => !prev)}
        aria-label="展开预设"
      >
        <ChevronDownIcon size={13} />
      </button>
      {open && (
        <div className="combo-dropdown">
          {options.map((opt) => (
            <button
              key={opt}
              type="button"
              className={`combo-option${opt === value ? ' active' : ''}`}
              onClick={() => {
                onChange(opt)
                setOpen(false)
              }}
            >
              {opt}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

interface SettingModalProps {
  onClose: () => void
  onSave: (renameFormat: string, dateFormat: string) => Promise<string | null>
}

export function SettingModal({ onClose, onSave }: SettingModalProps): React.JSX.Element {
  const [config, setConfig] = useState<AppConfig | null>(null)
  const [renameFormat, setRenameFormat] = useState('')
  const [dateFormat, setDateFormat] = useState('')
  const [errorMsg, setErrorMsg] = useState<string | null>(null)

  useEffect(() => {
    window.api.getConfig().then((cfg) => {
      setConfig(cfg)
      setRenameFormat(cfg.rename_format)
      setDateFormat(cfg.date_format)
    })
  }, [])

  useEffect(() => {
    const handleKey = (e: KeyboardEvent): void => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [onClose])

  const handleSave = async (): Promise<void> => {
    const error = await onSave(renameFormat, dateFormat)
    if (error) {
      setErrorMsg(error)
    } else {
      setErrorMsg(null)
      onClose()
    }
  }

  return (
    <div className="modal-backdrop" onMouseDown={onClose}>
      <div className="modal setting-modal" onMouseDown={(e) => e.stopPropagation()}>
        <div className="setting-card-group">
          <div className="setting-card card-half-top">
            <div className="setting-card-info">
              <div className="card-title">命名格式</div>
              <div className="card-desc">变量必须包含花括号；单斜杠用于文件夹嵌套</div>
            </div>
            <div className="setting-card-control">
              {errorMsg && <div className="flyout-error">{errorMsg}</div>}
              <EditableCombo
                value={renameFormat}
                options={RENAME_PRESETS}
                onChange={(val) => {
                  setRenameFormat(val)
                  if (errorMsg) setErrorMsg(null)
                }}
                width={420}
              />
            </div>
          </div>

          <div className="setting-card card-half-bottom">
            <div className="tutorial-grid">
              {FORMAT_VARIABLES.map((v) => (
                <div
                  key={v.token}
                  className="tutorial-chip"
                  onClick={() => setRenameFormat((prev) => `${prev}{${v.token}}`)}
                  title={`点击插入 {${v.token}}`}
                >
                  <span>{v.token}</span>
                  <span>{v.explain}</span>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className="setting-card card-full">
          <div className="setting-card-info">
            <div className="card-title">日期格式</div>
            <div className="card-desc">
              指定 release_date 的显示格式，
              <a
                href="#arrow-docs"
                className="accent-link"
                onClick={(e) => {
                  e.preventDefault()
                  window.api.openExternal(
                    'https://arrow.readthedocs.io/en/latest/guide.html#supported-tokens'
                  )
                }}
              >
                查看在线文档
              </a>
            </div>
          </div>
          <EditableCombo
            value={dateFormat}
            options={DATE_PRESETS}
            onChange={setDateFormat}
            width={200}
          />
        </div>

        <div className="setting-card card-full">
          <div className="setting-card-info">
            <div className="card-title">动画海报</div>
            <div className="card-desc">{config?.poster_folder ?? ''}</div>
          </div>
          <button
            type="button"
            className="btn btn-default btn-with-icon"
            style={{ width: 100 }}
            onClick={() => config && window.api.openFolder(config.poster_folder)}
          >
            <FolderIcon size={14} />
            <span>打开</span>
          </button>
        </div>

        <div className="setting-card card-full">
          <div className="setting-card-info">
            <div className="card-title">日志</div>
            <div className="card-desc">{config?.log_folder ?? ''}</div>
          </div>
          <button
            type="button"
            className="btn btn-default btn-with-icon"
            style={{ width: 100 }}
            onClick={() => config && window.api.openFolder(config.log_folder)}
          >
            <FolderIcon size={14} />
            <span>打开</span>
          </button>
        </div>

        <div className="modal-actions">
          <button
            type="button"
            className="btn btn-primary"
            style={{ width: 120 }}
            onClick={handleSave}
          >
            保存
          </button>
          <button
            type="button"
            className="btn btn-default"
            style={{ width: 120 }}
            onClick={onClose}
          >
            取消
          </button>
        </div>
      </div>
    </div>
  )
}
