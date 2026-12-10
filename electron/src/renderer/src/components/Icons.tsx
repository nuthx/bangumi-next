import React from 'react'

interface IconProps {
  size?: number
  className?: string
}

export function InfoIcon({ size = 16, className }: IconProps): React.JSX.Element {
  return (
    <svg width={size} height={size} viewBox="0 0 20 20" fill="none" className={className}>
      <circle cx="10" cy="10" r="8" stroke="currentColor" strokeWidth="1.5" />
      <path d="M10 9V14" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
      <circle cx="10" cy="6.25" r="0.9" fill="currentColor" />
    </svg>
  )
}

export function SettingIcon({ size = 16, className }: IconProps): React.JSX.Element {
  return (
    <svg width={size} height={size} viewBox="0 0 20 20" fill="none" className={className}>
      <circle cx="10" cy="10" r="2.75" stroke="currentColor" strokeWidth="1.5" />
      <path
        d="M8.5 2.75h3l.45 1.85a5.6 5.6 0 0 1 1.38.8l1.8-.55 1.5 2.6-1.35 1.3a5.8 5.8 0 0 1 0 1.6l1.35 1.3-1.5 2.6-1.8-.55a5.6 5.6 0 0 1-1.38.8l-.45 1.85h-3l-.45-1.85a5.6 5.6 0 0 1-1.38-.8l-1.8.55-1.5-2.6 1.35-1.3a5.8 5.8 0 0 1 0-1.6L3.37 7.45l1.5-2.6 1.8.55a5.6 5.6 0 0 1 1.38-.8L8.5 2.75Z"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinejoin="round"
      />
    </svg>
  )
}

export function LinkIcon({ size = 15, className }: IconProps): React.JSX.Element {
  return (
    <svg width={size} height={size} viewBox="0 0 20 20" fill="none" className={className}>
      <path
        d="M8.2 11.8a3.6 3.6 0 0 0 5.1 0l2.4-2.4a3.6 3.6 0 0 0-5.1-5.1L9.3 5.6"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
      />
      <path
        d="M11.8 8.2a3.6 3.6 0 0 0-5.1 0L4.3 10.6a3.6 3.6 0 0 0 5.1 5.1l1.3-1.3"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
      />
    </svg>
  )
}

export function EditLabelIcon({ size = 16, className }: IconProps): React.JSX.Element {
  return (
    <svg width={size} height={size} viewBox="0 0 20 20" fill="none" className={className}>
      <path
        d="M13.5 3.5h-8A2 2 0 0 0 3.5 5.5v9a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2v-6"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
      />
      <path
        d="M9 11l7.2-7.2a1.2 1.2 0 0 1 1.7 1.7L10.7 12.7 8 13.5l1-2.5Z"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinejoin="round"
      />
    </svg>
  )
}

export function FolderIcon({ size = 15, className }: IconProps): React.JSX.Element {
  return (
    <svg width={size} height={size} viewBox="0 0 20 20" fill="none" className={className}>
      <path
        d="M2.75 5.75A1.75 1.75 0 0 1 4.5 4h3.3a1.5 1.5 0 0 1 1.15.54l.95 1.16h5.6a1.75 1.75 0 0 1 1.75 1.75v7.05a1.75 1.75 0 0 1-1.75 1.75h-11A1.75 1.75 0 0 1 2.75 14.5V5.75Z"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinejoin="round"
      />
    </svg>
  )
}

export function DeleteIcon({ size = 15, className }: IconProps): React.JSX.Element {
  return (
    <svg width={size} height={size} viewBox="0 0 20 20" fill="none" className={className}>
      <path
        d="M3.5 5.5h13M8 3.25h4M5.5 5.5l.8 10.25a1.5 1.5 0 0 0 1.5 1.4h4.4a1.5 1.5 0 0 0 1.5-1.4l.8-10.25M8.25 8.5v5.5M11.75 8.5v5.5"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  )
}

export function CloseIcon({ size = 14, className }: IconProps): React.JSX.Element {
  return (
    <svg width={size} height={size} viewBox="0 0 16 16" fill="none" className={className}>
      <path d="M4 4l8 8M12 4l-8 8" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
    </svg>
  )
}

export function ChevronDownIcon({ size = 14, className }: IconProps): React.JSX.Element {
  return (
    <svg width={size} height={size} viewBox="0 0 16 16" fill="none" className={className}>
      <path
        d="M4 6l4 4 4-4"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  )
}
