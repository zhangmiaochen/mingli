import { describe, expect, it } from 'vitest'

import type { NamingCharacter, NamingSurname } from '@/api/naming'
import { composeNamingPreview, filterNameCharacters, filterSurnames, resolveSurname } from '@/lib/naming'

function character(overrides: Partial<NamingCharacter> & Pick<NamingCharacter, 'char' | 'pinyin'>): NamingCharacter {
  return {
    genderHint: 'neutral',
    tier: 'A',
    status: 'draft',
    meaningTags: ['美好'],
    nameMeaning: '测试释义',
    usageNote: '测试用法',
    kangxiStrokes: 8,
    simplifiedStrokes: 8,
    traditionalStrokes: 8,
    radical: '木',
    structure: '左右',
    fiveElementRef: '木',
    fiveElementStatus: 'source_supplied_unreviewed',
    pinyinStatus: 'draft',
    sourceRefs: 'test',
    ...overrides,
  }
}

function surname(overrides: Partial<NamingSurname> & Pick<NamingSurname, 'surname' | 'pinyin'>): NamingSurname {
  return {
    type: 'single',
    status: 'candidate',
    pinyinStatus: 'source_auto',
    sources: ['family1k'],
    surnameNote: '',
    kangxiStrokes: 4,
    ...overrides,
  }
}

const characters = [
  character({ char: '文', pinyin: 'wén', genderHint: 'neutral', meaningTags: ['文雅', '才学'], kangxiStrokes: 4 }),
  character({ char: '雅', pinyin: 'yǎ', genderHint: 'female', meaningTags: ['高雅', '文雅'], kangxiStrokes: 12 }),
  character({ char: '旭', pinyin: 'xù', genderHint: 'male', meaningTags: ['朝阳', '朝气'], kangxiStrokes: 6 }),
]
const surnames = [
  surname({ surname: '王', pinyin: 'wáng', status: 'draft', kangxiStrokes: 4 }),
  surname({ surname: '欧阳', pinyin: 'ōu yáng', type: 'compound', kangxiStrokes: 24 }),
]

describe('naming utilities', () => {
  it('filters characters by gender and searches chars, pinyin, tags and meanings', () => {
    expect(filterNameCharacters(characters, '', 'all').map((item) => item.char)).toEqual(['文', '雅', '旭'])
    expect(filterNameCharacters(characters, '', 'female').map((item) => item.char)).toEqual(['雅'])
    expect(filterNameCharacters(characters, 'wen', 'all').map((item) => item.char)).toEqual(['文'])
    expect(filterNameCharacters(characters, '文雅', 'all').map((item) => item.char)).toEqual(['文', '雅'])
    expect(filterNameCharacters(characters, '朝阳', 'all').map((item) => item.char)).toEqual(['旭'])
    expect(filterNameCharacters(characters, 'none', 'all')).toEqual([])
  })

  it('filters and resolves surnames without treating a non-exact query as a surname', () => {
    expect(filterSurnames(surnames, '欧').map((item) => item.surname)).toEqual(['欧阳'])
    expect(filterSurnames(surnames, 'wang').map((item) => item.surname)).toEqual(['王'])
    expect(filterSurnames(surnames, '')).toEqual([])
    expect(resolveSurname(surnames, '王')?.pinyin).toBe('wáng')
    expect(resolveSurname(surnames, '王 ')).toEqual(surnames[0])
    expect(resolveSurname(surnames, '欧')).toBeNull()
  })

  it('composes one or two characters with pinyin, strokes and unique tags', () => {
    expect(composeNamingPreview(null, [characters[0]!])).toBeNull()
    expect(composeNamingPreview(surnames[0]!, [])).toBeNull()
    expect(composeNamingPreview(surnames[0]!, [characters[0]!, characters[1]!, characters[2]!])).toBeNull()

    const preview = composeNamingPreview(surnames[0]!, [characters[0]!, characters[1]!])
    expect(preview).toMatchObject({
      name: '王文雅',
      pinyin: 'wáng wén yǎ',
      kangxiStrokes: 20,
      tags: ['文雅', '才学', '高雅'],
    })
    expect(preview?.characters).toHaveLength(2)

    const compound = composeNamingPreview(surnames[1]!, [characters[2]!])
    expect(compound).toMatchObject({ name: '欧阳旭', pinyin: 'ōu yáng xù', kangxiStrokes: 30 })
  })
})
