import React from 'react'
import { CloseIcon } from './Icons'

export type ToastState = 'info' | 'success' | 'warning' | 'error'

export interface ToastItem {
  id: number
  state: ToastState
  title: string
  content: string
}

interface ToastContainerProps {
  toasts: ToastItem[]
  onDismiss: (id: number) => void
}

export function ToastContainer({ toasts, onDismiss }: ToastContainerProps): React.JSX.Element {
  return (
    <div className="toast-container">
      {toasts.map((toast) => (
        <div key={toast.id} className={`toast toast-${toast.state}`}>
          <span className="toast-dot" />
          <div className="toast-body">
            {toast.title && <strong className="toast-title">{toast.title}</strong>}
            <span className="toast-content">{toast.content}</span>
          </div>
          <button
            type="button"
            className="toast-close"
            onClick={() => onDismiss(toast.id)}
            aria-label="关闭"
          >
            <CloseIcon size={12} />
          </button>
        </div>
      ))}
    </div>
  )
}
