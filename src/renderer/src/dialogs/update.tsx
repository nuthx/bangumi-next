import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import type { UpdateInfo } from '@/preload'
import { Button } from '../components/button'
import { Dialog, DialogContent, DialogFooter } from '../components/dialog'

interface UpdateDialogProps {
  open: boolean
  onClose: () => void
  info: UpdateInfo
}

export function UpdateDialog({ open, onClose, info }: UpdateDialogProps): React.JSX.Element {
  return (
    <Dialog open={open} onClose={onClose}>
      <DialogContent
        title="发现新版本"
        subtitle={`版本 v${info.version} ｜ 更新时间 ${info.publishDate}`}
        className="border rounded-md overflow-hidden"
      >
        <div className="space-y-2 max-h-80 px-5 py-4 bg-background-dark/50 overflow-auto markdown-content">
          <ReactMarkdown remarkPlugins={[remarkGfm]}>
            {info.releaseNotes || '暂无更新说明'}
          </ReactMarkdown>
        </div>
      </DialogContent>

      <DialogFooter>
        <Button className="flex-1" onClick={onClose}>
          关闭
        </Button>
        <Button
          variant="primary"
          className="flex-1"
          onClick={() =>
            window.api.openExternal('https://github.com/nuthx/bangumi-renamer/releases/latest')
          }
        >
          前往下载
        </Button>
      </DialogFooter>
    </Dialog>
  )
}
