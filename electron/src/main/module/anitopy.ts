/**
 * Lightweight TypeScript port of anitopy's anime_title extraction
 * tailored for BangumiRenamer's folder name parsing.
 */

const BRACKET_PAIRS: Record<string, string> = {
  '[': ']',
  '(': ')',
  '【': '】',
  '（': '）',
  '「': '」',
  '『': '』'
}

const KNOWN_STOP_TOKENS = new Set([
  // Video / codec / quality
  '1080P',
  '720P',
  '480P',
  '2160P',
  '4K',
  'X264',
  'X265',
  'H264',
  'H265',
  'HEVC',
  'AVC',
  '10BIT',
  '8BIT',
  'MA10P',
  'HI10P',
  'FLAC',
  'AAC',
  'AC3',
  'DTS',
  'OPUS',
  'MP3',
  'BDRIP',
  'DVDRIP',
  'WEBRIP',
  'WEB-DL',
  'WEBDL',
  'HDTV',
  'TVRIP',
  'REMUX',
  'RAW',
  'RAWS',
  // Release / type keywords
  'SPECIAL',
  'SPECIALS',
  'OVA',
  'OAD',
  'SP',
  'NCOP',
  'NCED',
  'PV',
  'CM',
  'MENU',
  'BONUS',
  'COMPLETE',
  'BATCH',
  'FIN',
  'END',
  'VER',
  'VERSION',
  'DUAL',
  'MULTI',
  'SUB',
  'SUBS',
  'CHS',
  'CHT',
  'BIG5',
  'GB',
  'JPSC',
  'JPTC',
  'JPN',
  'ENG'
])

const IGNORED_PATTERN = /BD-BOX|BD|DVD|- TV \+ OAD|- TV/g

interface Token {
  text: string
  enclosed: boolean
}

function tokenizeBrackets(input: string): Token[] {
  const tokens: Token[] = []
  let i = 0
  let buffer = ''

  while (i < input.length) {
    const ch = input[i]
    const closeCh = BRACKET_PAIRS[ch]
    if (closeCh) {
      if (buffer.trim()) {
        tokens.push({ text: buffer.trim(), enclosed: false })
        buffer = ''
      }
      const closeIdx = input.indexOf(closeCh, i + 1)
      if (closeIdx !== -1) {
        const inner = input.slice(i + 1, closeIdx).trim()
        if (inner) {
          tokens.push({ text: inner, enclosed: true })
        }
        i = closeIdx + 1
        continue
      }
    }
    buffer += ch
    i++
  }

  if (buffer.trim()) {
    tokens.push({ text: buffer.trim(), enclosed: false })
  }

  return tokens
}

function isYearToken(word: string): boolean {
  const n = Number(word)
  return /^\d{4}$/.test(word) && n >= 1950 && n <= 2099
}

function isSeasonCode(word: string): boolean {
  return /^S\d{1,2}$/i.test(word)
}

function isEpisodeRange(word: string): boolean {
  return /^(EP?\d{1,3}|\d{1,3}-\d{1,3}|Vol\.?\d+)$/i.test(word)
}

function isStopWord(word: string): boolean {
  const upper = word.toUpperCase()
  if (KNOWN_STOP_TOKENS.has(upper)) return true
  if (isYearToken(word)) return true
  if (isEpisodeRange(word)) return true
  if (/^\d{3,4}x\d{3,4}$/i.test(word)) return true
  if (/^x26[45]/i.test(word)) return true
  return false
}

export function getRomaji(fileName: string): string | null {
  const cleaned = fileName.replace(IGNORED_PATTERN, '').trim()
  if (!cleaned) return null

  const segments = tokenizeBrackets(cleaned)
  const unenclosed = segments.filter((s) => !s.enclosed)
  if (unenclosed.length === 0) return null

  // Take the first unenclosed segment (matching anitopy's title extraction before bracketed tech tags)
  const rawTitleSegment = unenclosed[0].text

  // Split by spaces or dots when dots are used as word separators (e.g. Pandora.Hearts.S01.Specials.2009...)
  const usesDotSeparator = !rawTitleSegment.includes(' ') && rawTitleSegment.includes('.')
  const words = usesDotSeparator
    ? rawTitleSegment.split('.').filter(Boolean)
    : rawTitleSegment.split(/\s+/).filter(Boolean)

  const titleWords: string[] = []
  for (let i = 0; i < words.length; i++) {
    const word = words[i]

    // Stop at standalone dash or plus followed by metadata (e.g. "- TV + SP", "+ SP")
    if ((word === '-' || word === '+') && titleWords.length > 0) {
      const next = words[i + 1]
      if (!next || isStopWord(next) || next.toUpperCase() === 'TV') {
        break
      }
    }

    // Stop at S01 / S02 if followed by stop words (e.g. Pandora.Hearts.S01.Specials),
    // but keep S2 if it's at the end of the title (e.g. Kyokou Suiri S2)
    if (isSeasonCode(word)) {
      const next = words[i + 1]
      if (next && isStopWord(next)) {
        break
      }
      titleWords.push(word)
      continue
    }

    if (titleWords.length > 0 && isStopWord(word)) {
      break
    }

    titleWords.push(word)
  }

  const title = titleWords
    .join(' ')
    .replace(/[\s\-_+]+$/, '')
    .trim()

  return title || null
}
