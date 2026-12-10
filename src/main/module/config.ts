import fs from 'fs'
import os from 'os'
import path from 'path'

export const CONFIG_VERSION = '2.1'

export const DEFAULT_RENAME_FORMAT = '{fs_name_cn}/[{typecode}] [{release}] {name_jp}'
export const DEFAULT_DATE_FORMAT = 'YYMMDD'
export const DEFAULT_THEME = 'system'

export const AVAILABLE_FORMAT_VARS = [
  'name_jp',
  'name_cn',
  'fs_name_cn',
  'bangumi_id',
  'type',
  'typecode',
  'episodes',
  'score',
  'release',
  'release_end',
  'release_week'
] as const

export function getConfigPath(baseDir?: string): string {
  let sysPath: string
  if (baseDir) {
    sysPath = baseDir
  } else if (process.platform === 'win32') {
    sysPath = process.env.APPDATA || os.homedir()
  } else if (process.platform === 'darwin') {
    sysPath = path.join(os.homedir(), 'Library', 'Application Support')
  } else if (process.platform === 'linux') {
    sysPath = path.join(os.homedir(), '.config')
  } else {
    sysPath = '/'
  }

  const configDir = path.join(sysPath, 'BangumiRenamer')
  if (!fs.existsSync(configDir)) {
    fs.mkdirSync(configDir, { recursive: true })
  }
  return configDir
}

export function getConfigFile(baseDir?: string): string {
  const filePath = path.join(getConfigPath(baseDir), 'config.ini')
  if (!fs.existsSync(filePath)) {
    initConfig(filePath)
  }
  return filePath
}

export function getPosterFolder(baseDir?: string): string {
  const folder = path.join(getConfigPath(baseDir), 'poster')
  if (!fs.existsSync(folder)) {
    fs.mkdirSync(folder, { recursive: true })
  }
  return folder
}

export function getLogFolder(baseDir?: string): string {
  const folder = path.join(getConfigPath(baseDir), 'logs')
  if (!fs.existsSync(folder)) {
    fs.mkdirSync(folder, { recursive: true })
  }
  return folder
}

type IniData = Record<string, Record<string, string>>

export function parseIni(content: string): IniData {
  const data: IniData = {}
  let currentSection = ''
  for (const rawLine of content.split(/\r?\n/)) {
    const line = rawLine.trim()
    if (!line || line.startsWith(';') || line.startsWith('#')) continue
    const sectionMatch = line.match(/^\[(.+)\]$/)
    if (sectionMatch) {
      currentSection = sectionMatch[1].trim()
      if (!data[currentSection]) data[currentSection] = {}
      continue
    }
    const eqIndex = line.indexOf('=')
    if (eqIndex !== -1 && currentSection) {
      const key = line.slice(0, eqIndex).trim()
      const value = line.slice(eqIndex + 1).trim()
      data[currentSection][key] = value
    }
  }
  return data
}

export function stringifyIni(data: IniData): string {
  const sections: string[] = []
  for (const [section, entries] of Object.entries(data)) {
    const lines = [`[${section}]`]
    for (const [key, value] of Object.entries(entries)) {
      lines.push(`${key} = ${value}`)
    }
    sections.push(lines.join('\n'))
  }
  return sections.join('\n\n') + '\n'
}

export function initConfig(configFilePath: string): void {
  const initial: IniData = {
    Application: {
      version: CONFIG_VERSION,
      theme: DEFAULT_THEME
    },
    Format: {
      rename_format: DEFAULT_RENAME_FORMAT,
      date_format: DEFAULT_DATE_FORMAT
    }
  }
  fs.writeFileSync(configFilePath, stringifyIni(initial), 'utf-8')
}

export function readConfig(category: string, item: string, baseDir?: string): string {
  const filePath = getConfigFile(baseDir)
  const parsed = parseIni(fs.readFileSync(filePath, 'utf-8'))
  return parsed[category]?.[item] ?? ''
}

export function writeConfig(category: string, item: string, value: string, baseDir?: string): void {
  const filePath = getConfigFile(baseDir)
  const parsed = parseIni(fs.readFileSync(filePath, 'utf-8'))
  if (!parsed[category]) parsed[category] = {}
  parsed[category][item] = value
  fs.writeFileSync(filePath, stringifyIni(parsed), 'utf-8')
}

export function checkNameFormat(nameFormat: string): string | null {
  const pattern = /\{(.*?)\}/g
  const validSet = new Set<string>(AVAILABLE_FORMAT_VARS)
  let match: RegExpExecArray | null
  while ((match = pattern.exec(nameFormat)) !== null) {
    if (!validSet.has(match[1])) {
      return '检查花括号内的变量拼写'
    }
  }
  return null
}

export function checkConfigVersion(baseDir?: string): void {
  if (readConfig('Application', 'version', baseDir) !== CONFIG_VERSION) {
    const filePath = getConfigFile(baseDir)
    fs.unlinkSync(filePath)
    initConfig(filePath)
  }
}
