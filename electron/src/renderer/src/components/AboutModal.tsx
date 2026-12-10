import React, { useEffect, useState } from 'react'
import appIcon from '../assets/icon.png'

interface AboutModalProps {
  version: string
  onClose: () => void
}

type PingStatus = 'testing' | 'online' | 'offline'

export function AboutModal({ version, onClose }: AboutModalProps): React.JSX.Element {
  const [anilistStatus, setAnilistStatus] = useState<PingStatus>('testing')
  const [bangumiStatus, setBangumiStatus] = useState<PingStatus>('testing')

  useEffect(() => {
    let active = true
    window.api.pingServices().then((res) => {
      if (!active) return
      setAnilistStatus(res.anilist ? 'online' : 'offline')
      setBangumiStatus(res.bangumi ? 'online' : 'offline')
    })
    return () => {
      active = false
    }
  }, [])

  useEffect(() => {
    const handleKey = (e: KeyboardEvent): void => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [onClose])

  const renderStatus = (status: PingStatus): React.JSX.Element => {
    if (status === 'testing') return <span className="ping-text">Testing...</span>
    if (status === 'online') return <span className="ping-text">Online</span>
    return <span className="ping-text offline">Offline</span>
  }

  return (
    <div className="modal-backdrop" onMouseDown={onClose}>
      <div className="modal about-modal" onMouseDown={(e) => e.stopPropagation()}>
        <div className="about-header">
          <img src={appIcon} alt="BangumiRenamer" className="about-logo" />
          <div className="about-title">BangumiRenamer</div>
        </div>

        <div className="ping-grid">
          <div className="ping-card">
            <span className="ping-label">AniList API</span>
            {renderStatus(anilistStatus)}
          </div>
          <div className="ping-card">
            <span className="ping-label">Bangumi API</span>
            {renderStatus(bangumiStatus)}
          </div>
        </div>

        <div className="about-footer">
          <span className="about-version">Version {version}</span>
          <a
            href="#github"
            className="accent-link"
            onClick={(e) => {
              e.preventDefault()
              window.api.openExternal('https://github.com/nuthx/bangumi-renamer')
            }}
          >
            https://github.com/nuthx/bangumi-renamer
          </a>
        </div>
      </div>
    </div>
  )
}
