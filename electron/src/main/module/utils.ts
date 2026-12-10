import fs from 'fs'
import path from 'path'
import { getLogFolder } from './config'

export function sanitizeName(filename: string): string {
  return filename
    .replaceAll('<', ' ')
    .replaceAll('>', ' ')
    .replaceAll(':', ' ')
    .replaceAll('"', '')
    .replaceAll('/', ' ')
    .replaceAll('\\', ' ')
    .replaceAll('|', ' ')
    .replaceAll('*', ' ')
    .replaceAll('?', '')
}

export function log(content: string, baseDir?: string): void {
  const now = new Date()
  const yyyy = now.getFullYear()
  const mm = String(now.getMonth() + 1).padStart(2, '0')
  const dd = String(now.getDate()).padStart(2, '0')
  const hh = String(now.getHours()).padStart(2, '0')
  const mi = String(now.getMinutes()).padStart(2, '0')
  const ss = String(now.getSeconds()).padStart(2, '0')

  const date = `${yyyy}-${mm}-${dd}`
  const time = `${date} ${hh}:${mi}:${ss}`
  const line = `[${time}] ${content}`

  const logFile = path.join(getLogFolder(baseDir), `${date}.log`)
  fs.appendFileSync(logFile, `${line}\n`, 'utf-8')
  console.log(line)
}
