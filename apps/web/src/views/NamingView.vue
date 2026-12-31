<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Check,
  CircleAlert,
  Eraser,
  Info,
  LoaderCircle,
  RefreshCw,
  Search,
  Sparkles,
  UsersRound,
} from 'lucide-vue-next'

import { fetchNamingLexicon, type NamingCharacter, type NamingLexicon, type NamingSurname } from '@/api/naming'
import { getErrorMessage } from '@/lib/errors'
import {
  composeNamingPreview,
  filterNameCharacters,
  filterSurnames,
  resolveSurname,
  type GenderFilter,
} from '@/lib/naming'

const lexicon = ref<NamingLexicon | null>(null)
const loading = ref(true)
const error = ref('')
const surnameQuery = ref('')
const characterQuery = ref('')
const gender = ref<GenderFilter>('all')
const selectedChars = ref<string[]>([])
const pickedRandom = ref(false)

const characters = computed(() => lexicon.value?.characters ?? [])
const surnames = computed(() => lexicon.value?.surnames ?? [])
const selectedSurname = computed(() => resolveSurname(surnames.value, surnameQuery.value))
const surnameSuggestions = computed(() => filterSurnames(surnames.value, surnameQuery.value).slice(0, 8))
const filteredCharacters = computed(() => filterNameCharacters(characters.value, characterQuery.value, gender.value))
const selectedCharacters = computed(() =>
  selectedChars.value
    .map((char) => characters.value.find((item) => item.char === char))
    .filter((item): item is NamingCharacter => item !== undefined),
)
const preview = computed(() => composeNamingPreview(selectedSurname.value, selectedCharacters.value))
const canPickMore = computed(() => selectedChars.value.length < 2)

async function loadLexicon(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    lexicon.value = await fetchNamingLexicon()
  } catch (cause) {
    error.value = getErrorMessage(cause, '命名用字数据加载失败，请稍后重试。')
  } finally {
    loading.value = false
  }
}

function chooseSurname(surname: NamingSurname): void {
  surnameQuery.value = surname.surname
}

function toggleCharacter(character: NamingCharacter): void {
  const selected = selectedChars.value.includes(character.char)
  if (selected) {
    selectedChars.value = selectedChars.value.filter((char) => char !== character.char)
    pickedRandom.value = false
    return
  }
  if (!canPickMore.value) {
    return
  }
  selectedChars.value = [...selectedChars.value, character.char]
  pickedRandom.value = false
}

function pickRandom(): void {
  const pool = [...filteredCharacters.value]
  if (pool.length === 0) {
    return
  }
  for (let index = pool.length - 1; index > 0; index -= 1) {
    const swap = Math.floor(Math.random() * (index + 1))
    ;[pool[index], pool[swap]] = [pool[swap] as NamingCharacter, pool[index] as NamingCharacter]
  }
  selectedChars.value = pool.slice(0, Math.min(2, pool.length)).map((character) => character.char)
  pickedRandom.value = true
}

function clearAll(): void {
  surnameQuery.value = ''
  characterQuery.value = ''
  gender.value = 'all'
  selectedChars.value = []
  pickedRandom.value = false
}

function genderLabel(value: NamingCharacter['genderHint']): string {
  if (value === 'male') {
    return '偏男名'
  }
  if (value === 'female') {
    return '偏女名'
  }
  return '中性'
}

onMounted(() => {
  void loadLexicon()
})
</script>

<template>
  <div class="naming">
    <section class="naming-hero" aria-labelledby="naming-title">
      <div class="naming-hero__glow" aria-hidden="true"></div>
      <div class="naming-hero__body">
        <p class="naming-hero__kicker">
          <Sparkles :size="14" :stroke-width="1.8" aria-hidden="true" />
          功能预览 · 命名用字
        </p>
        <h1 id="naming-title" class="naming-hero__title">从用字开始，搭一个喜欢的名字</h1>
        <p class="naming-hero__lede">
          选择一个姓氏，再从已写释义的姓名用字中挑选 1–2 个字，查看全名、拼音、康熙笔画与释义。
          当前只展示 A 档 240 个初稿用字，释义均为 AI 辅助初稿、待领域审核。
        </p>
        <div class="naming-hero__badges">
          <span class="naming-badge">AI 辅助初稿</span>
          <span class="naming-badge">待领域审核</span>
          <span class="naming-badge naming-badge--quiet">不判断吉凶</span>
        </div>
      </div>
    </section>

    <div v-if="loading" class="naming-state" role="status" aria-live="polite">
      <LoaderCircle :size="22" class="spin" aria-hidden="true" />
      <p>正在加载命名用字数据…</p>
    </div>

    <div v-else-if="error" class="naming-state naming-state--error" role="alert">
      <CircleAlert :size="22" aria-hidden="true" />
      <div>
        <p>{{ error }}</p>
        <button type="button" class="btn btn--secondary btn--sm" @click="loadLexicon">
          <RefreshCw :size="14" :stroke-width="1.8" aria-hidden="true" />重试
        </button>
      </div>
    </div>

    <template v-else-if="lexicon">
      <div class="naming-summary" aria-label="数据范围">
        <span class="naming-summary__item"><strong>{{ lexicon.counts.draftCharacters }}</strong> 个已写释义用字</span>
        <span class="naming-summary__item"><strong>{{ lexicon.counts.candidateCharacters }}</strong> 个待撰写候选</span>
        <span class="naming-summary__item"><strong>{{ lexicon.counts.surnames }}</strong> 个姓氏候选</span>
        <span class="naming-summary__item naming-summary__item--quiet">数据版本 {{ lexicon.dataVersion }}</span>
      </div>

      <div class="naming-layout">
        <div class="naming-controls">
          <section class="naming-panel" aria-labelledby="naming-surname-title">
            <header class="naming-panel__head">
              <div>
                <p class="eyebrow">第一步</p>
                <h2 id="naming-surname-title" class="naming-panel__title">选择姓氏</h2>
              </div>
              <UsersRound :size="20" :stroke-width="1.7" class="naming-panel__icon" aria-hidden="true" />
            </header>
            <label class="naming-label" for="naming-surname">姓氏（可输入或从候选列表选择）</label>
            <input
              id="naming-surname"
              v-model="surnameQuery"
              class="input naming-input"
              list="naming-surname-options"
              type="text"
              autocomplete="off"
              placeholder="例如：王、欧阳、爱新觉罗"
              aria-describedby="naming-surname-help"
            />
            <datalist id="naming-surname-options">
              <option v-for="surname in surnames" :key="surname.surname" :value="surname.surname">
                {{ surname.surname }} · {{ surname.pinyin }}
              </option>
            </datalist>
            <p id="naming-surname-help" class="naming-help">
              库内共 {{ lexicon.counts.surnames }} 个姓氏；仅使用候选名单，不在名单内的姓氏不会生成结果。读音为参考，未全部审校。
            </p>

            <div v-if="selectedSurname" class="naming-selected-surname">
              <span class="naming-selected-surname__glyph">{{ selectedSurname.surname }}</span>
              <div>
                <p class="naming-selected-surname__pinyin">{{ selectedSurname.pinyin }}</p>
                <p class="naming-selected-surname__meta">
                  {{ selectedSurname.type === 'compound' ? '多字姓' : '单姓' }}
                  <template v-if="selectedSurname.kangxiStrokes > 0"> · 康熙笔画合计 {{ selectedSurname.kangxiStrokes }}</template>
                </p>
                <p v-if="selectedSurname.surnameNote" class="naming-selected-surname__note">{{ selectedSurname.surnameNote }}</p>
              </div>
            </div>

            <div v-if="surnameQuery.trim() !== '' && !selectedSurname && surnameSuggestions.length > 0" class="naming-suggestions">
              <p class="naming-help">没有完全匹配；可点击候选：</p>
              <button
                v-for="surname in surnameSuggestions"
                :key="surname.surname"
                type="button"
                class="naming-suggestion"
                @click="chooseSurname(surname)"
              >
                {{ surname.surname }} <small>{{ surname.pinyin }}</small>
              </button>
            </div>
            <p v-else-if="surnameQuery.trim() !== '' && !selectedSurname" class="naming-inline-warning">
              未在候选名单中找到该姓氏，请检查文字或从上方候选选择。
            </p>
          </section>

          <section class="naming-panel" aria-labelledby="naming-char-title">
            <header class="naming-panel__head">
              <div>
                <p class="eyebrow">第二步</p>
                <h2 id="naming-char-title" class="naming-panel__title">选择名字用字</h2>
              </div>
              <span class="naming-panel__counter">{{ selectedChars.length }} / 2 已选</span>
            </header>

            <div class="naming-filters">
              <label class="naming-search" for="naming-char-search">
                <Search :size="16" :stroke-width="1.8" aria-hidden="true" />
                <span class="sr-only">搜索用字</span>
                <input
                  id="naming-char-search"
                  v-model="characterQuery"
                  class="input naming-search__input"
                  type="search"
                  autocomplete="off"
                  placeholder="搜字、拼音、意象或释义"
                />
              </label>
              <label class="naming-filter" for="naming-gender">
                <span class="sr-only">性别倾向</span>
                <select id="naming-gender" v-model="gender" class="naming-select">
                  <option value="all">全部倾向</option>
                  <option value="male">偏男名</option>
                  <option value="female">偏女名</option>
                  <option value="neutral">中性</option>
                </select>
              </label>
              <button type="button" class="btn btn--ghost btn--sm" :disabled="filteredCharacters.length === 0" @click="pickRandom">
                <Sparkles :size="14" :stroke-width="1.8" aria-hidden="true" />随机选字
              </button>
              <button type="button" class="btn btn--ghost btn--sm" :disabled="selectedChars.length === 0 && surnameQuery === ''" @click="clearAll">
                <Eraser :size="14" :stroke-width="1.8" aria-hidden="true" />清空
              </button>
            </div>

            <p class="naming-help">
              显示 {{ filteredCharacters.length }} / {{ lexicon.counts.draftCharacters }} 个已写释义用字；最多选 2 个字。
              <span v-if="pickedRandom">已从当前筛选结果随机选取，可继续调整。</span>
            </p>

            <div v-if="filteredCharacters.length === 0" class="naming-empty">
              没有符合条件的用字，换一个关键词或倾向试试。
            </div>
            <div v-else class="naming-char-grid" role="group" aria-label="候选姓名用字">
              <button
                v-for="character in filteredCharacters"
                :key="character.char"
                type="button"
                class="naming-char"
                :class="{ 'is-selected': selectedChars.includes(character.char) }"
                :aria-pressed="selectedChars.includes(character.char)"
                :disabled="!selectedChars.includes(character.char) && !canPickMore"
                :title="`${character.char} · ${character.pinyin} · ${genderLabel(character.genderHint)}`"
                @click="toggleCharacter(character)"
              >
                <span class="naming-char__glyph">{{ character.char }}</span>
                <span class="naming-char__pinyin">{{ character.pinyin }}</span>
                <span class="naming-char__meta">{{ character.kangxiStrokes }} 画 · {{ genderLabel(character.genderHint) }}</span>
                <span v-if="character.meaningTags[0]" class="naming-char__tag">{{ character.meaningTags[0] }}</span>
                <span v-if="selectedChars.includes(character.char)" class="naming-char__check" aria-hidden="true">
                  <Check :size="12" :stroke-width="2.4" />
                </span>
              </button>
            </div>
          </section>
        </div>

        <aside class="naming-preview-column" aria-label="姓名预览">
          <section class="naming-panel naming-preview" aria-labelledby="naming-preview-title">
            <header class="naming-panel__head">
              <div>
                <p class="eyebrow">第三步</p>
                <h2 id="naming-preview-title" class="naming-panel__title">姓名称呼预览</h2>
              </div>
              <span class="naming-preview__status">{{ preview ? '待审初稿' : '等待选择' }}</span>
            </header>

            <div aria-live="polite">
              <template v-if="preview">
                <p class="naming-preview__name">{{ preview.name }}</p>
                <p class="naming-preview__pinyin">{{ preview.pinyin }}</p>
                <div class="naming-preview__meta">
                  <span>康熙笔画合计 {{ preview.kangxiStrokes }} 画</span>
                  <span v-for="tag in preview.tags" :key="tag" class="naming-preview__tag">{{ tag }}</span>
                </div>
                <p class="naming-preview__footnote">
                  笔画为所选字康熙笔画直接相加，仅作展示；不是五格、三才或音律评分。五行参考来自上游数据，未审核。
                </p>

                <ul class="naming-preview__characters">
                  <li v-for="character in preview.characters" :key="character.char" class="naming-preview__character">
                    <span class="naming-preview__char-glyph">{{ character.char }}</span>
                    <div>
                      <p class="naming-preview__char-head">
                        {{ character.pinyin }} · {{ character.kangxiStrokes }} 画
                        <span class="naming-preview__char-gender">{{ genderLabel(character.genderHint) }}</span>
                      </p>
                      <p class="naming-preview__meaning">{{ character.nameMeaning }}</p>
                      <p class="naming-preview__usage">{{ character.usageNote }}</p>
                      <p class="naming-preview__source">
                        部首 {{ character.radical || '—' }} · 结构 {{ character.structure || '—' }}
                        <template v-if="character.fiveElementRef"> · 五行参考 {{ character.fiveElementRef }}（未审）</template>
                      </p>
                    </div>
                  </li>
                </ul>
              </template>
              <div v-else class="naming-preview__placeholder">
                <span class="naming-preview__placeholder-glyph" aria-hidden="true">名</span>
                <p v-if="!selectedSurname">先选择一个姓氏，再挑选名字用字。</p>
                <p v-else>已选姓氏“{{ selectedSurname.surname }}”，再从左侧选择 1–2 个名字用字。</p>
              </div>
            </div>
          </section>

          <section class="naming-note" aria-labelledby="naming-note-title">
            <div class="naming-note__head">
              <Info :size="16" :stroke-width="1.8" aria-hidden="true" />
              <h2 id="naming-note-title">数据口径与限制</h2>
            </div>
            <p>{{ lexicon.notice }}</p>
            <p>
              当前仅展示 A 档 {{ lexicon.counts.draftCharacters }} 个已写释义用字；其余
              {{ lexicon.counts.candidateCharacters }} 个候选字待撰写，因此这里不是完整取名结果。
            </p>
          </section>
        </aside>
      </div>
    </template>
  </div>
</template>

<style scoped>
.naming {
  display: flex;
  flex-direction: column;
  gap: 18px;
  width: 100%;
  max-width: 1280px;
  margin: 0 auto;
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

.naming-hero {
  position: relative;
  overflow: hidden;
  border-radius: 22px;
  padding: 30px 32px 28px;
  color: var(--on-dark);
  background:
    radial-gradient(circle at 86% 18%, rgba(197, 160, 104, 0.3), transparent 28%),
    linear-gradient(135deg, var(--ink-950), var(--ink-800) 62%, #213e4f);
  box-shadow: 0 24px 54px -34px rgba(15, 28, 42, 0.7);
}

.naming-hero__glow {
  position: absolute;
  top: -120px;
  right: 8%;
  width: 300px;
  height: 300px;
  border: 1px solid rgba(223, 195, 147, 0.28);
  border-radius: 50%;
  box-shadow: 0 0 0 38px rgba(223, 195, 147, 0.05), 0 0 0 80px rgba(223, 195, 147, 0.025);
  pointer-events: none;
}

.naming-hero__body {
  position: relative;
  z-index: 1;
  max-width: 760px;
}

.naming-hero__kicker {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  margin: 0;
  font-family: var(--font-mono);
  font-size: 11px;
  letter-spacing: 0.12em;
  color: var(--brass-300);
}

.naming-hero__title {
  margin: 16px 0 0;
  font-family: var(--font-serif);
  font-size: clamp(28px, 4vw, 42px);
  font-weight: 600;
  line-height: 1.3;
  letter-spacing: 0.045em;
}

.naming-hero__lede {
  margin: 14px 0 0;
  max-width: 720px;
  font-size: 14px;
  line-height: 1.9;
  color: var(--on-dark-muted);
}

.naming-hero__badges {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 18px;
}

.naming-badge {
  display: inline-flex;
  align-items: center;
  padding: 4px 10px;
  border: 1px solid rgba(223, 195, 147, 0.32);
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: var(--brass-200);
  background: rgba(15, 28, 42, 0.28);
}

.naming-badge--quiet {
  color: var(--on-dark-muted);
  border-color: rgba(245, 239, 226, 0.2);
}

.naming-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 10px;
}

.naming-summary__item {
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
  padding: 7px 12px;
  border: 1px solid var(--line);
  border-radius: 999px;
  font-size: 12px;
  color: var(--text-muted);
  background: var(--surface-elevated);
}

.naming-summary__item strong {
  font-family: var(--font-serif);
  font-size: 16px;
  color: var(--text-strong);
}

.naming-summary__item--quiet {
  border-style: dashed;
  background: transparent;
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.naming-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(310px, 0.9fr);
  gap: 18px;
  align-items: start;
}

.naming-controls {
  display: flex;
  flex-direction: column;
  gap: 18px;
  min-width: 0;
}

.naming-panel,
.naming-note {
  border: 1px solid var(--line);
  border-radius: 18px;
  padding: 22px;
  background: var(--surface-elevated);
  box-shadow: 0 18px 40px -34px rgba(15, 28, 42, 0.45);
}

.naming-panel__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.naming-panel__title {
  margin: 2px 0 0;
  font-family: var(--font-serif);
  font-size: 21px;
  font-weight: 600;
  color: var(--text-strong);
}

.naming-panel__icon {
  flex: none;
  color: var(--brass-500);
}

.naming-panel__counter,
.naming-preview__status {
  flex: none;
  padding: 4px 9px;
  border-radius: 999px;
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.04em;
  color: var(--cinnabar-700);
  background: var(--cinnabar-50);
  border: 1px solid var(--cinnabar-100);
}

.naming-label {
  display: block;
  margin-bottom: 7px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
}

.naming-input {
  width: 100%;
  min-height: 44px;
}

.naming-help {
  margin: 9px 0 0;
  font-size: 12px;
  line-height: 1.7;
  color: var(--text-muted);
}

.naming-inline-warning {
  margin: 10px 0 0;
  font-size: 12px;
  color: var(--cinnabar-700);
}

.naming-selected-surname {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  margin-top: 14px;
  padding: 13px 14px;
  border: 1px solid var(--brass-200);
  border-radius: 14px;
  background: var(--surface-tint);
}

.naming-selected-surname__glyph {
  flex: none;
  font-family: var(--font-serif);
  font-size: 32px;
  font-weight: 600;
  line-height: 1.15;
  color: var(--text-strong);
}

.naming-selected-surname__pinyin {
  margin: 1px 0 0;
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--cinnabar-700);
}

.naming-selected-surname__meta {
  margin: 3px 0 0;
  font-size: 11.5px;
  color: var(--text-muted);
}

.naming-selected-surname__note {
  margin: 7px 0 0;
  font-size: 12px;
  line-height: 1.75;
  color: var(--text-muted);
}

.naming-suggestions {
  margin-top: 10px;
}

.naming-suggestion {
  display: inline-flex;
  align-items: baseline;
  gap: 5px;
  margin: 7px 6px 0 0;
  padding: 5px 9px;
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  font-family: inherit;
  font-size: 12px;
  color: var(--text-strong);
  background: var(--surface);
  cursor: pointer;
}

.naming-suggestion small {
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--text-muted);
}

.naming-suggestion:hover {
  border-color: var(--cinnabar-400);
  color: var(--cinnabar-700);
}

.naming-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.naming-search {
  display: flex;
  flex: 1 1 220px;
  align-items: center;
  gap: 8px;
  min-width: 0;
  padding: 0 11px;
  border: 1px solid var(--line-strong);
  border-radius: 10px;
  background: var(--surface);
  color: var(--text-muted);
}

.naming-search:focus-within {
  border-color: var(--focus);
  box-shadow: 0 0 0 3px rgba(162, 55, 39, 0.1);
}

.naming-search__input {
  flex: 1;
  min-width: 0;
  min-height: 38px;
  padding: 0;
  border: 0;
  background: transparent;
  box-shadow: none;
}

.naming-search__input:focus {
  outline: none;
  box-shadow: none;
}

.naming-filter {
  flex: 0 1 auto;
}

.naming-select {
  min-height: 40px;
  padding: 0 28px 0 11px;
  border: 1px solid var(--line-strong);
  border-radius: 10px;
  font-family: inherit;
  font-size: 12.5px;
  color: var(--text);
  background: var(--surface);
}

.naming-char-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(84px, 1fr));
  gap: 9px;
  max-height: 545px;
  margin-top: 12px;
  padding: 2px 4px 4px 2px;
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--paper-400) transparent;
}

.naming-char {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;
  min-height: 102px;
  padding: 10px 5px 8px;
  border: 1px solid var(--line);
  border-radius: 13px;
  font-family: inherit;
  text-align: center;
  color: var(--text);
  background: var(--surface);
  cursor: pointer;
  transition: border-color 160ms ease, background 160ms ease, transform 160ms ease;
}

.naming-char:hover:not(:disabled) {
  border-color: var(--brass-400);
  background: var(--surface-tint);
  transform: translateY(-1px);
}

.naming-char:focus-visible {
  outline: 2px solid var(--focus);
  outline-offset: 2px;
}

.naming-char.is-selected {
  border-color: var(--cinnabar-500);
  background: var(--cinnabar-50);
  box-shadow: 0 0 0 2px rgba(162, 55, 39, 0.12);
}

.naming-char:disabled {
  opacity: 0.48;
  cursor: not-allowed;
}

.naming-char__glyph {
  font-family: var(--font-serif);
  font-size: 27px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--text-strong);
}

.naming-char__pinyin {
  font-family: var(--font-mono);
  font-size: 10.5px;
  color: var(--cinnabar-700);
}

.naming-char__meta {
  font-size: 10px;
  color: var(--text-muted);
}

.naming-char__tag {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 1px 6px;
  border-radius: 999px;
  font-size: 9.5px;
  color: var(--text-muted);
  background: var(--paper-100);
}

.naming-char__check {
  position: absolute;
  top: 6px;
  right: 6px;
  display: grid;
  place-items: center;
  width: 17px;
  height: 17px;
  border-radius: 50%;
  color: #fff;
  background: var(--cinnabar-600);
}

.naming-empty {
  margin-top: 14px;
  padding: 22px;
  border: 1px dashed var(--line-strong);
  border-radius: 12px;
  font-size: 12.5px;
  text-align: center;
  color: var(--text-muted);
}

.naming-preview-column {
  position: sticky;
  top: 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.naming-preview {
  background: linear-gradient(180deg, var(--paper-50), var(--surface-elevated));
}

.naming-preview__name {
  margin: 2px 0 0;
  font-family: var(--font-serif);
  font-size: clamp(34px, 5vw, 48px);
  font-weight: 600;
  line-height: 1.25;
  letter-spacing: 0.08em;
  color: var(--text-strong);
  word-break: break-all;
}

.naming-preview__pinyin {
  margin: 5px 0 0;
  font-family: var(--font-mono);
  font-size: 12px;
  letter-spacing: 0.06em;
  color: var(--cinnabar-700);
}

.naming-preview__meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 13px;
  font-size: 11px;
  color: var(--text-muted);
}

.naming-preview__meta > span:first-child {
  padding: 4px 8px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--surface);
}

.naming-preview__tag {
  padding: 4px 8px;
  border-radius: 999px;
  color: var(--moss-600);
  background: var(--moss-100);
}

.naming-preview__footnote {
  margin: 12px 0 0;
  padding: 9px 11px;
  border-left: 2px solid var(--brass-400);
  font-size: 11px;
  line-height: 1.75;
  color: var(--text-muted);
  background: var(--surface-tint);
}

.naming-preview__characters {
  margin: 17px 0 0;
  padding: 0;
  list-style: none;
  border-top: 1px solid var(--line);
}

.naming-preview__character {
  display: flex;
  gap: 12px;
  padding: 14px 0;
  border-bottom: 1px solid var(--line);
}

.naming-preview__character:last-child {
  border-bottom: 0;
  padding-bottom: 0;
}

.naming-preview__char-glyph {
  flex: none;
  display: grid;
  place-items: center;
  width: 42px;
  height: 42px;
  border: 1px solid var(--brass-200);
  border-radius: 12px;
  font-family: var(--font-serif);
  font-size: 25px;
  font-weight: 600;
  color: var(--text-strong);
  background: var(--surface);
}

.naming-preview__char-head {
  margin: 1px 0 0;
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--cinnabar-700);
}

.naming-preview__char-gender {
  margin-left: 5px;
  padding: 1px 6px;
  border-radius: 999px;
  font-family: var(--font-sans);
  font-size: 9.5px;
  color: var(--text-muted);
  background: var(--paper-100);
}

.naming-preview__meaning {
  margin: 7px 0 0;
  font-size: 12.5px;
  line-height: 1.8;
  color: var(--text);
}

.naming-preview__usage,
.naming-preview__source {
  margin: 6px 0 0;
  font-size: 11.5px;
  line-height: 1.7;
  color: var(--text-muted);
}

.naming-preview__placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  min-height: 280px;
  padding: 20px 8px;
  text-align: center;
  color: var(--text-muted);
}

.naming-preview__placeholder-glyph {
  display: grid;
  place-items: center;
  width: 88px;
  height: 88px;
  border: 1px dashed var(--brass-300);
  border-radius: 50%;
  font-family: var(--font-serif);
  font-size: 44px;
  color: var(--brass-500);
  background: var(--surface-tint);
}

.naming-preview__placeholder p {
  margin: 0;
  max-width: 230px;
  font-size: 12.5px;
  line-height: 1.8;
}

.naming-note {
  padding: 16px 18px;
  background: var(--surface-tint);
  box-shadow: none;
}

.naming-note__head {
  display: flex;
  align-items: center;
  gap: 7px;
  color: var(--text-strong);
}

.naming-note__head h2 {
  margin: 0;
  font-family: var(--font-serif);
  font-size: 15px;
  font-weight: 600;
}

.naming-note p {
  margin: 8px 0 0;
  font-size: 11.5px;
  line-height: 1.8;
  color: var(--text-muted);
}

.naming-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 160px;
  padding: 24px;
  border: 1px solid var(--line);
  border-radius: 18px;
  font-size: 13px;
  color: var(--text-muted);
  background: var(--surface-elevated);
}

.naming-state--error {
  justify-content: flex-start;
  color: var(--cinnabar-700);
}

.naming-state--error div {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

@media (max-width: 980px) {
  .naming-layout {
    grid-template-columns: 1fr;
  }

  .naming-preview-column {
    position: static;
  }
}

@media (max-width: 640px) {
  .naming-hero {
    padding: 24px 20px;
  }

  .naming-panel,
  .naming-note {
    padding: 17px;
  }

  .naming-char-grid {
    grid-template-columns: repeat(auto-fill, minmax(76px, 1fr));
    max-height: 500px;
  }

  .naming-filters {
    align-items: stretch;
  }

  .naming-search {
    flex-basis: 100%;
  }
}

@media (prefers-reduced-motion: reduce) {
  .naming-char {
    transition: none;
  }

  .naming-char:hover:not(:disabled) {
    transform: none;
  }
}
</style>
