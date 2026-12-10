import {
  CheckCircleIcon,
  CircleNotchIcon,
  WarningCircleIcon,
  XCircleIcon,
  XIcon
} from '@phosphor-icons/react'
import { type ExternalToast, toast as sonnerToast } from 'sonner'
import { cn } from '../utils/cn'

type ToastType = 'loading' | 'success' | 'warning' | 'error'

interface ToastPayload {
  title: string
  description?: string
  type: ToastType
}

const DURATION_TIME = 1800

function showToast({ title, description, type }: ToastPayload, toastOptions?: ExternalToast) {
  const itemType: Partial<Record<ToastType, string>> = {
    success: '!bg-[#DFF7DD] text-green-900 dark:!bg-[#2F3D1C] dark:text-primary',
    warning: '!bg-[#FFF4CE] text-yellow-900 dark:!bg-[#433618] dark:text-primary',
    error: '!bg-[#FDE7E9] text-red-900 dark:!bg-[#442724] dark:text-primary'
  }

  const itemIcon: Record<ToastType, React.JSX.Element> = {
    loading: <CircleNotchIcon className="size-5 animate-spin shrink-0" />,
    success: (
      <CheckCircleIcon
        weight="fill"
        className="size-5 text-green-700 dark:text-green-400 shrink-0"
      />
    ),
    warning: (
      <WarningCircleIcon
        weight="fill"
        className="size-5 text-yellow-700 dark:text-yellow-400 shrink-0"
      />
    ),
    error: <XCircleIcon weight="fill" className="size-5 text-red-700 dark:text-red-400 shrink-0" />
  }

  return sonnerToast.custom(
    (id) => (
      <div
        className={cn(
          'flex-center gap-3 w-120 max-w-[90vw] p-3 pl-4 bg-background border rounded-md shadow-md transition',
          itemType[type]
        )}
      >
        {itemIcon[type]}

        <div className="flex-1 min-w-0">
          <p className="font-medium truncate">{title}</p>
          {description && <p className="text-[13px] text-secondary">{description}</p>}
        </div>

        <button
          type="button"
          className={cn(
            'flex-center size-7 text-secondary rounded-sm transition shrink-0',
            type === 'loading' ? 'opacity-0' : 'cursor-pointer hover:bg-muted/40'
          )}
          onClick={() => sonnerToast.dismiss(id)}
          disabled={type === 'loading'}
        >
          <XIcon className="size-4" />
        </button>
      </div>
    ),
    { duration: DURATION_TIME, ...toastOptions }
  )
}

export const toast = Object.assign(showToast, {
  success: (payload: Omit<ToastPayload, 'type'>, options?: ExternalToast) =>
    showToast({ ...payload, type: 'success' }, options),
  warning: (payload: Omit<ToastPayload, 'type'>, options?: ExternalToast) =>
    showToast({ ...payload, type: 'warning' }, options),
  error: (payload: Omit<ToastPayload, 'type'>, options?: ExternalToast) =>
    showToast({ ...payload, type: 'error' }, options)
})
