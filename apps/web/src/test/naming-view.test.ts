import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/api/naming', () => ({ fetchNamingLexicon: vi.fn() }))

import { fetchNamingLexicon, type NamingLexicon } from '@/api/naming'
import NamingView from '@/views/NamingView.vue'

const fetchMock = vi.mocked(fetchNamingLexicon)

function fixture(): NamingLexicon {
  return {
    schemaVersion: 'mingli-naming-lexicon-v1',
    dataVersion: '2026-12-31.v0.2',
    generatedAt: '2026-12-31',
    status: 'draft-preview',
    notice: '内部功能预览：测试数据，AI 辅助初稿，待领域审核。',
    counts: { draftCharacters: 3, candidateCharacters: 2535, surnames: 2, surnameDrafts: 1 },
    characters: [
      {
        char: '文', pinyin: 'wén', genderHint: 'neutral', tier: 'A', status: 'draft',
        meaningTags: ['文雅', '才学'], nameMeaning: '测试释义：文雅有礼。', usageNote: '男女名均常用。',
        kangxiStrokes: 4, simplifiedStrokes: 4, traditionalStrokes: 4, radical: '文', structure: '上下',
        fiveElementRef: '水', fiveElementStatus: 'source_supplied_unreviewed', pinyinStatus: 'draft', sourceRefs: 'test',
      },
      {
        char: '雅', pinyin: 'yǎ', genderHint: 'female', tier: 'A', status: 'draft',
        meaningTags: ['高雅', '文雅'], nameMeaning: '测试释义：高雅端庄。', usageNote: '多用于女孩名。',
        kangxiStrokes: 12, simplifiedStrokes: 12, traditionalStrokes: 12, radical: '隹', structure: '左右',
        fiveElementRef: '木', fiveElementStatus: 'source_supplied_unreviewed', pinyinStatus: 'draft', sourceRefs: 'test',
      },
      {
        char: '旭', pinyin: 'xù', genderHint: 'male', tier: 'A', status: 'draft',
        meaningTags: ['朝阳', '朝气'], nameMeaning: '测试释义：初升太阳。', usageNote: '多用于男孩名。',
        kangxiStrokes: 6, simplifiedStrokes: 6, traditionalStrokes: 6, radical: '日', structure: '左右',
        fiveElementRef: '木', fiveElementStatus: 'source_supplied_unreviewed', pinyinStatus: 'draft', sourceRefs: 'test',
      },
    ],
    surnames: [
      {
        surname: '王', pinyin: 'wáng', type: 'single', status: 'draft', pinyinStatus: 'draft',
        sources: ['family1k'], surnameNote: '传统多称出自姬姓。', kangxiStrokes: 4,
      },
      {
        surname: '欧阳', pinyin: 'ōu yáng', type: 'compound', status: 'candidate', pinyinStatus: 'source_auto',
        sources: ['family1k'], surnameNote: '', kangxiStrokes: 24,
      },
    ],
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  fetchMock.mockReset()
})

describe('NamingView', () => {
  it('loads the draft preview, filters characters and composes a name', async () => {
    fetchMock.mockResolvedValue(fixture())
    const wrapper = mount(NamingView)
    await flushPromises()

    expect(wrapper.find('.naming-hero__title').text()).toContain('搭一个喜欢的名字')
    expect(wrapper.find('.naming-summary').text()).toContain('3')
    expect(wrapper.findAll('.naming-char')).toHaveLength(3)

    await wrapper.find('#naming-surname').setValue('王')
    expect(wrapper.find('.naming-selected-surname').text()).toContain('王')
    await wrapper.findAll('.naming-char')[0]!.trigger('click')
    await wrapper.findAll('.naming-char')[1]!.trigger('click')
    expect(wrapper.find('.naming-preview__name').text()).toBe('王文雅')
    expect(wrapper.find('.naming-preview__pinyin').text()).toBe('wáng wén yǎ')
    expect(wrapper.find('.naming-preview').text()).toContain('康熙笔画合计 20 画')
    expect(wrapper.find('.naming-preview').text()).toContain('测试释义：文雅有礼。')
    expect(wrapper.find('.naming-preview').text()).toContain('不是五格')

    await wrapper.find('#naming-gender').setValue('male')
    expect(wrapper.findAll('.naming-char')).toHaveLength(1)
    expect(wrapper.findAll('.naming-char')[0]!.text()).toContain('旭')
    expect(wrapper.find('.naming-preview__name').text()).toBe('王文雅')
  })

  it('shows a readable error and retries loading', async () => {
    fetchMock.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mount(NamingView)
    await flushPromises()
    expect(wrapper.find('.naming-state--error').text()).toContain('命名用字数据加载失败')

    fetchMock.mockResolvedValueOnce(fixture())
    await wrapper.find('.naming-state--error button').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.naming-char')).toHaveLength(3)
  })
})
