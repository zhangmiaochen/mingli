import { ApiError, apiRequest } from './http'

export type NamingGender = 'male' | 'female' | 'neutral'

export interface NamingCharacter {
  char: string
  pinyin: string
  genderHint: NamingGender
  tier: string
  status: string
  meaningTags: string[]
  nameMeaning: string
  usageNote: string
  kangxiStrokes: number
  simplifiedStrokes: number
  traditionalStrokes: number
  radical: string
  structure: string
  fiveElementRef: string
  fiveElementStatus: string
  pinyinStatus: string
  sourceRefs: string
}

export interface NamingSurname {
  surname: string
  pinyin: string
  type: string
  status: string
  pinyinStatus: string
  sources: string[]
  surnameNote: string
  kangxiStrokes: number
}

export interface NamingLexicon {
  schemaVersion: string
  dataVersion: string
  generatedAt: string
  status: string
  notice: string
  counts: {
    draftCharacters: number
    candidateCharacters: number
    surnames: number
    surnameDrafts: number
  }
  characters: NamingCharacter[]
  surnames: NamingSurname[]
}

function invalidResponse(): never {
  throw new ApiError({ status: 0, code: 'invalid_response', message: '服务返回的数据格式异常，请稍后重试' })
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function requireString(value: unknown): string {
  if (typeof value !== 'string') {
    invalidResponse()
  }
  return value
}

function optionalString(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

function requireNumber(value: unknown): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    invalidResponse()
  }
  return value
}

function stringArray(value: unknown): string[] {
  if (!Array.isArray(value) || value.some((item) => typeof item !== 'string')) {
    invalidResponse()
  }
  return value as string[]
}

function parseCharacter(value: unknown): NamingCharacter {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const char = requireString(value.char)
  const pinyin = requireString(value.pinyin)
  const gender = value.genderHint
  if (gender !== 'male' && gender !== 'female' && gender !== 'neutral') {
    invalidResponse()
  }
  return {
    char,
    pinyin,
    genderHint: gender,
    tier: optionalString(value.tier),
    status: requireString(value.status),
    meaningTags: stringArray(value.meaningTags),
    nameMeaning: requireString(value.nameMeaning),
    usageNote: optionalString(value.usageNote),
    kangxiStrokes: requireNumber(value.kangxiStrokes),
    simplifiedStrokes: requireNumber(value.simplifiedStrokes),
    traditionalStrokes: requireNumber(value.traditionalStrokes),
    radical: optionalString(value.radical),
    structure: optionalString(value.structure),
    fiveElementRef: optionalString(value.fiveElementRef),
    fiveElementStatus: optionalString(value.fiveElementStatus),
    pinyinStatus: optionalString(value.pinyinStatus),
    sourceRefs: optionalString(value.sourceRefs),
  }
}

function parseSurname(value: unknown): NamingSurname {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    surname: requireString(value.surname),
    pinyin: requireString(value.pinyin),
    type: optionalString(value.type),
    status: optionalString(value.status),
    pinyinStatus: optionalString(value.pinyinStatus),
    sources: stringArray(value.sources),
    surnameNote: optionalString(value.surnameNote),
    kangxiStrokes: requireNumber(value.kangxiStrokes),
  }
}

function parseLexicon(value: unknown): NamingLexicon {
  if (!isRecord(value) || !isRecord(value.counts) || !Array.isArray(value.characters) || !Array.isArray(value.surnames)) {
    invalidResponse()
  }
  const counts = value.counts
  const lexicon: NamingLexicon = {
    schemaVersion: requireString(value.schemaVersion),
    dataVersion: requireString(value.dataVersion),
    generatedAt: optionalString(value.generatedAt),
    status: requireString(value.status),
    notice: requireString(value.notice),
    counts: {
      draftCharacters: requireNumber(counts.draftCharacters),
      candidateCharacters: requireNumber(counts.candidateCharacters),
      surnames: requireNumber(counts.surnames),
      surnameDrafts: requireNumber(counts.surnameDrafts),
    },
    characters: value.characters.map(parseCharacter),
    surnames: value.surnames.map(parseSurname),
  }
  if (
    lexicon.status !== 'draft-preview' ||
    lexicon.counts.draftCharacters !== lexicon.characters.length ||
    lexicon.counts.surnames !== lexicon.surnames.length
  ) {
    invalidResponse()
  }
  return lexicon
}

export async function fetchNamingLexicon(): Promise<NamingLexicon> {
  return parseLexicon(await apiRequest<unknown>('/naming/lexicon'))
}
