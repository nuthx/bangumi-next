import { FilePlusIcon } from '@phosphor-icons/react'
import type { ReactNode } from 'react'
import { useDropzone } from 'react-dropzone'
import { cn } from '../utils/cn'

interface DropAreaProps {
  title: string
  onFileDrop: (paths: string[]) => void
  children: ReactNode
}

export function DropArea({ title, onFileDrop, children }: DropAreaProps): React.JSX.Element {
  const { getRootProps, isDragActive } = useDropzone({
    noClick: true,
    noKeyboard: true,
    onDrop: (acceptedFiles) => {
      const paths = acceptedFiles
        .map((file) => window.api.getPathForFile(file))
        .filter(Boolean)
      if (paths.length > 0) {
        onFileDrop(paths)
      }
    }
  })

  return (
    <div {...getRootProps()} className="relative flex-1 flex rounded-lg overflow-hidden">
      <div
        className={cn(
          'absolute inset-0 z-20 flex-center flex-col gap-2 bg-accent/8 border-2 border-accent text-accent rounded-lg transition',
          isDragActive ? 'opacity-100' : 'opacity-0 pointer-events-none'
        )}
      >
        <FilePlusIcon className="size-8" />
        <p className="font-medium">{title}</p>
      </div>
      <div
        className={cn(
          'flex-1 flex min-w-0 overflow-hidden transition',
          isDragActive && 'opacity-20 blur-xs'
        )}
      >
        {children}
      </div>
    </div>
  )
}
