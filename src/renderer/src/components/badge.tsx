import type { HTMLAttributes, ReactNode } from 'react'
import { cn } from '../utils/cn'

interface BadgeProps extends HTMLAttributes<HTMLElement> {
  children: ReactNode
  variant?: 'default' | 'outline' | 'success' | 'danger'
  onClick?: () => void
}

export function Badge({
  children,
  variant = 'default',
  className,
  onClick,
  ...props
}: BadgeProps): React.JSX.Element {
  const variants = {
    default: 'bg-accent border-accent text-background dark:text-white',
    outline: 'border-muted/80 text-primary/80',
    success: 'bg-green-500/12 border-green-500/30 text-green-700 dark:text-green-400',
    danger: 'bg-error/12 border-error/30 text-error'
  }

  if (onClick) {
    return (
      <button
        type="button"
        className={cn(
          'flex-center gap-1 h-7 px-3 border text-[13px] rounded-full transition',
          'hover:bg-background-dark/50 hover:border-muted cursor-pointer',
          variants[variant],
          className
        )}
        onClick={onClick}
        {...props}
      >
        {children}
      </button>
    )
  }

  return (
    <span
      className={cn(
        'flex-center gap-1 h-7 px-3 border text-[13px] rounded-full transition',
        variants[variant],
        className
      )}
      {...props}
    >
      {children}
    </span>
  )
}
