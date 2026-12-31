import type { NamingCharacter, NamingGender, NamingSurname } from '@/api/naming'

export type GenderFilter = 'all' | NamingGender

export interface NamingPreview {
  name: string
  pinyin: string
  kangxiStrokes: number
  surname: NamingSurname
  characters: NamingCharacter[]
  tags: string[]
}

function normalized(value: string): string {
  return value.trim().toLocaleLowerCase()
}

function folded(value: string): string {
  return normalized(value)
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
}

export function filterNameCharacters(
  characters: NamingCharacter[],
  query: string,
  gender: GenderFilter,
): NamingCharacter[] {
  const needle = normalized(query)
  const foldedNeedle = folded(query)
  return characters.filter((character) => {
    if (gender !== 'all' && character.genderHint !== gender) {
      return false
    }
    if (needle === '') {
      return true
    }
    const textMatches = [character.char, character.nameMeaning, character.usageNote, ...character.meaningTags].some((value) =>
      normalized(value).includes(needle),
    )
    const pinyinMatches = [character.pinyin, character.pinyin.replace(/\s+/g, '')].some((value) =>
      folded(value).includes(foldedNeedle),
    )
    return textMatches || pinyinMatches
  })
}

export function filterSurnames(surnames: NamingSurname[], query: string): NamingSurname[] {
  const needle = normalized(query)
  const foldedNeedle = folded(query)
  if (needle === '') {
    return []
  }
  return surnames.filter(
    (surname) => normalized(surname.surname).includes(needle) || folded(surname.pinyin).includes(foldedNeedle),
  )
}

export function resolveSurname(surnames: NamingSurname[], query: string): NamingSurname | null {
  const target = query.trim()
  if (target === '') {
    return null
  }
  return surnames.find((surname) => surname.surname === target) ?? null
}

export function composeNamingPreview(
  surname: NamingSurname | null,
  characters: NamingCharacter[],
): NamingPreview | null {
  if (surname === null || characters.length === 0 || characters.length > 2) {
    return null
  }
  const tags = Array.from(new Set(characters.flatMap((character) => character.meaningTags)))
  return {
    name: `${surname.surname}${characters.map((character) => character.char).join('')}`,
    pinyin: [surname.pinyin, ...characters.map((character) => character.pinyin)].join(' '),
    kangxiStrokes: surname.kangxiStrokes + characters.reduce((total, character) => total + character.kangxiStrokes, 0),
    surname,
    characters,
    tags,
  }
}
