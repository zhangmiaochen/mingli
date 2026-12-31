# 命名用字释义库（自著）— 数据规格与首批内容

- 日期：2026-12-31
- 版本：v0.2（A 档第 121–240 位续批；现代已观测核心底表 + 扩展参考 + 姓氏候选清单 + 自著初稿）
- 分支：`feature/r1-data-foundation`
- 状态：**项目自著的编辑数据，尚未通过领域审核、尚未导入 R1 数据中心的发布版本。** 当前全部编辑内容为 `draft`（AI 辅助初稿，待领域负责人审核），没有 `approved` 行；本文件不改变 G1 决策或正式签署状态。
- 功能预览：`internal/modules/naming` 与用户端 `#/naming` 页面使用由本目录生成的只读 seed（仅 240 个 A 档 draft 用字 + 1,131 姓氏候选），见 [模块说明](../internal/modules/naming/README.md)；仍是 draft 预览，未导入、未发布，不等同 R2 业务验收。
- 决策依据：用户 2026-12-31 决定——收费产品采用**自著“命名用字释义库”**，不采购现代词典、不把 MOE 辞典改写/简体化为核心释义；覆盖“尽量全面”，姓氏“尽可能全”。
- 相关：[数据源落地调研与推荐组合](r1-data-source-research.md)（§0.1.1 商业使用分析）、[数据源与技术决策基线](r1-data-technology-decision-baseline.md)、[数据授权证据清单](r1-data-license-checklist.md)、[数据文件说明](../data/naming/README.md)

## 1. 交付物

| 文件 | 内容 | 当前规模 |
|---|---|---|
| `data/naming/name_characters.csv` | 现代已观测姓名用字核心（候选底表）+ 事实字段 + 自著初稿 | **2,775** 个已观测姓名用字（A 500 / B 1,000 / C 1,275）；其中 **240** 条已写 `draft` 释义（A 档第 1–240 位），**2,535** 条为 `candidate` |
| `data/naming/surnames.csv` | 姓氏候选清单（含多字姓）+ 读音/频率参考 + 自著来源说明初稿 | **1,131** 个原字形条目（单姓 1,027，多字姓 104；按简体去重 1,128）；其中 **25** 条已写 `draft` 说明 |
| `data/naming/all_characters.csv` | 扩展参考字库（事实字段；不等于都适合入名） | **20,794** 个汉字（来自 shunshi-kangxi-core 0.1.1） |
| `data/naming/name_meaning_drafts.csv` | 自著姓名释义草稿（可独立审校的编辑源） | 240 条，`review_status=draft` |
| `data/naming/surname_notes_drafts.csv` | 自著姓氏说明草稿（源流为传统说法，待考） | 25 条 |
| `data/naming/licenses/` | 上游许可证原文 | Apache-2.0 ×2、MIT ×2 |
| `data/naming/NOTICE.md` | 署名与来源声明 | — |
| `scripts/naming_lexicon.py` | 数据完整性校验器（结构/状态/字段/覆盖/草稿底稿一致性） | 通过 |
| `scripts/tests/test_naming_lexicon.py` | 词库不变量测试（供 CI 运行） | 5 个测试 |

> 说明：`name_characters.csv` / `surnames.csv` 是**候选数据文件**（当前没有 `approved` 行，不能直接作为已审核发布数据）；`name_meaning_drafts.csv` / `surname_notes_drafts.csv` 是编辑底稿。构建脚本放在 `.work/`（不提交）中，仅用于本次生成；数据来源、哈希与版本在 `data/naming/NOTICE.md` 和本文件记录。

## 2. 覆盖范围与“尽量全面”的边界

### 2.1 姓名用字：2,775 个现代已观测核心

- 语料：`wainshine/Chinese-Names-Corpus` 的 `Chinese_Names_Corpus（120W）.txt`（commit `47d4af8d…`，Apache-2.0）。解析 **1,144,226** 条姓名；用 `Chinese_Family_Name（1k）.xlsx` 的姓氏表做最长前缀匹配（匹配率 100%），取名字部分得到 **2,238** 个给定名用字。
- 补充：`allenai/sinonym`（commit `6d4da00e…`，Apache-2.0）的 `givenname_orcid.csv` 有 **2,526** 个名字用字（ppm，来自 ORCID）；与语料字集合并后共 **2,775** 个；其中 537 个只在 sinonym、249 个只在 120W 语料。
- 全部 2,775 字均被 `shunshi-kangxi-core@0.1.1` 覆盖（`chars` 20,794 字），因此可获得 pinyin、康熙/简繁笔画、部首、结构、五行参考字段。
- 分档：按 120W 人名语料出现次数降序——**A = 前 500（优先撰写）**、**B = 501–1,500**、**C = 其余**（含只在 ORCID 出现的字）。分档不是“是否适合入名”的结论，只是编辑优先级。
- 自著进度：A 档第 1–240 位已写 `draft` 释义（第一批 1–120、续批 121–240，共 **240** 字）；其中“兵、发、根、妹、虎”等偏传统或少用于现代正式名的字已在 `usage_note` 标注，“朝、乐、奇、会”等多音字补了读音提示，仍须领域审核决定是否保留/改写。
- **口径（重要）**：2,775 是“**从两部分语料中实际观测到的现代姓名用字核心**”，**不是现代姓名用字全集，也不是“适合入名”的结论**。其中既有语料噪声/姓氏污染的可能（如 `sinonym` 中部分字与姓氏重合、ppm 畸高），也有生僻或文学用字；需要领域逐字审查。对外应表述为“基于约 114 万人名语料与 ORCID 观测的 2,775 个已观测姓名用字，并以 20,794 字参考字库作后续规范审查池”，不得写“全部姓名用字”。
- **GSC 交叉核对**：2,775 个已观测字**全部落在《通用规范汉字表》8,105 字内**；`all_characters.csv` 的 20,794 字覆盖 GSC 中的 **7,819** 字，尚缺 **286** 个（多为扩展区生僻字）。这 286 字本版未补入参考字库，后续应优先补入规范审查池。
- **局限**：人名语料来自互联网/汇总、ORCID 样本偏科研/署名场景；`corpus_count` 与 `sinonym_ppm` 只能作使用倾向参考，**不是全国人口频率，也不是官方重名率**。姓名用字并非“全部汉字”；另有 `all_characters.csv` 的 20,794 字作为扩展参考（不等于都适合入名，需领域判断）。后续应以《通用规范汉字表》8,105 字（一级 3,500、二级 3,000、三级 1,605）为规范审查池，补齐 286 字并由领域筛选补充未观测字，而不是把 2,775 宣称为全集。
- **扩展评估（未并入本版候选）**：同仓库 `Ancient_Names_Corpus（25W）.txt`（Apache-2.0）经 OpenCC 化简后含 5,109 个给定名用字，其中 2,642 个不在本版 2,775 中、2,634 个可被 shunshi 覆盖。该语料为古代/历史人名，含大量历史用字、异体/通假字、古称及音译名用字（如“珪”“昙”“瓘”，也含“某”“氏”“僧”等不适合直接作现代起名推荐的字），且机械简繁转换可能误转；仅适合作为独立的“古风/古典扩展参考池”，需领域逐字筛选，故本版**不直接并入**。相关字仍可在 `all_characters.csv` 参考字库中查到。`Chinese_Names_Corpus_Gender（120W）.txt` 的姓名集合与 120W 语料完全相同，无新增用字。

### 2.2 姓氏：1,131 个候选（原字形条目；简体唯一 1,128）

- 来源 A：`Chinese-Names-Corpus` 的 `Chinese_Family_Name（1k）.xlsx`（Apache-2.0）——**1,074** 个（单姓 1,018、复姓 56），带来源提供的 `TF` 权重字段；**该字段单位在仓库 README 中未说明，按原始值保留（`family_frequency_tf`），只用于排序，不解释为概率/人口占比**。
- 来源 B：维基文库《百家姓》（公版原文，`PD-old`；本次原始文件哈希记录在 NOTICE）——解析去重后 **501** 个（单姓 442、复姓 61）；其中 **23** 个不在 1k 表中（已并入）。传统/异体/化简以 OpenCC `t2s` 转换后人工抽查；`百家姓` 的异体、通假与复姓切分仍待领域/文献校核。
- 来源 C：`stevemao/chinese-surnames`（MIT；`index.json`，commit `01a5494c`）——从清洗后的 1,055 个条目中，仅取**尚不在库中的 2 字及以上条目 31 个**（如爱新觉罗、叶赫那拉、钮祜禄、瓜尔佳、赫舍里、范姜、张廖、张简、公叔、乌孙等；未取该仓库 178 个新增单姓）；其中 `锺离`、`叶赫那兰` 与已有 `钟离`、`叶赫那拉` 近似，本版按异体/变体处理、未重复加入。该来源未说明上游出处，且多字姓包含满族哈拉、台湾双姓、古姓等，**类别与读音须领域审核**。
- 来源 D：`allenai/sinonym`（Apache-2.0）的 `familyname_orcid.csv` 601 条，含日姓/名用字等噪声，未用于扩充单姓；仅从中取 3 个明确的传统复姓——**公玉、南荣、仲长**（并补 `sinonym_ppm`）。
- 合并后 **1,131** 个原字形条目（单姓 1,027、多字姓 104），保留 `sources` 标记（family1k / baijiaxing / stevemao / sinonym）。**按简体去重为 1,128**：其中 `於`、`乾`、`甯` 三个独立姓氏分别与 `于`、`干`、`宁` 同简体形，本版保留原字形以保留不同姓氏来源与读音，后续导入需增加 `simplified` 字段做检索归并。上游 1k 表还含 **3 个疑似错字/误收**：`殴阳`（应为欧阳）、`夏候`（应为夏侯）、`冷狐`（疑为令狐），均已有正确条目；本版**原样保留并在此标注待校**，不应作为已审核数据发布。
- **读音**：`pinyin_auto` 来自 shunshi 逐字拼音，并叠加 **36 个**已知姓氏特殊读音覆盖（单 shàn、解 xiè、仇 qiú、区 ōu、查 zhā、曾 zēng、华 huà、任 rén、乐 yuè、万俟 mò qí、尉迟 yù chí、长孙 zhǎng sūn、澹台 tán tái、单于 chán yú、仲长 zhòng cháng 等），状态标 `source_auto` 或 `manual_surname_override`，**仍属未审校参考**；`pinyin_reviewed` 仅 25 个 draft 行暂填 AI 初稿（`reviewer` 为空）。其余姓氏的读音（尤其多音字、生僻姓、满族/台湾姓）必须由领域/文献审核后才可用。`长` 姓等存在多读的姓氏未强行指定。
- **姓氏全覆盖的边界**：1,131 是当前**许可明确、可商用**免费来源的保守合并结果，仍**不是户籍全量姓氏**。据公安部[《二〇二〇年全国姓名报告》](https://m.mps.gov.cn/n6935718/n6936554/c7725981/content.html)，全国在用的姓氏有 6,000 多个（报告本身无开放许可，仅作事实引用/规模参照，不批量复制其表格）；本版主要覆盖常见单姓、传统复姓、《百家姓》与部分多字姓，缺大量历史复姓、满族/台湾双姓和生僻单姓。可继续从公版《通志·氏族略》《古今姓氏书辩证》《万姓统谱》《百家姓考略》等整理候选并逐条校勘；`zhuangya/fuxing` 约 438 个复姓因仓库无许可证、可能受 Wikipedia CC BY-SA 约束，需法务确认后才可并入；`CN-RealNames`（NC）、`ccnc`（GPL + 抓取来源不明）等**不用于商业库**。

## 3. 字段字典

### 3.1 `name_characters.csv`

| 字段 | 说明 |
|---|---|
| `char` | 单字主键（1 个字符） |
| `pinyin` | 供人名参考的拼音；draft 行为自著填写，其余为 shunshi 自动值或人工补值 |
| `pinyin_status` | `draft`（初稿）/ `source_auto` / `manual_unreviewed` / `missing` |
| `kangxi_strokes` / `simplified_strokes` / `traditional_strokes` | 康熙/简体/繁体笔画（来自 shunshi；康熙口径按该包字表，待领域复核） |
| `radical` / `structure` | 部首与字形结构（来自 shunshi/`struct.json`；结构命名以源为准） |
| `five_element_ref` / `five_element_status` | 五行参考值（来自 shunshi；约 40% 缺失，且为厂商整理）；状态固定 `source_supplied_unreviewed` / `missing`，**不是平台规则结论** |
| `corpus_count` / `corpus_ppm` / `corpus_rank` | 120W 人名语料出现次数、每百万近似值、按次数排名 |
| `sinonym_ppm` / `sinonym_rank` | ORCID 派生名字用字 ppm 与排名（仅出现在该源的字） |
| `coverage_sources` | `names120w` / `sinonym`（分号分隔） |
| `tier` | `A`（前 500）、`B`（501–1,500）、`C`（其余） |
| `status` | `candidate`（只有事实/候选，无自著释义）/ `draft`（自著初稿）/ `approved`（已审核，当前 0） |
| `name_meaning` | **平台自著**的姓名释义（1 句，说明本义/引申义与人名取意）；仅 draft/approved 行填写 |
| `meaning_tags` | 自著意象标签，分号分隔（如“光明;智慧;清朗”） |
| `gender_hint` | `male` / `female` / `neutral`；仅为常见用法倾向，不是限制 |
| `usage_note` | 命名搭配/风格提示（待领域审校） |
| `author` | 编辑署名；当前 draft 为 `DeepSeek（AI 辅助初稿）` |
| `reviewer` / `reviewed_at` | 领域审核人与日期；当前为空 |
| `version` | 行级数据版本；v0.2 续批新增/修改行为 `2026-12-31.v0.2`，未改动行保留 `2026-12-31.v0.1` |
| `source_refs` | 来源版本引用（shunshi / Chinese-Names-Corpus / sinonym） |

### 3.2 `surnames.csv`

| 字段 | 说明 |
|---|---|
| `surname` | 姓氏主键（1–5 个字符；含满族哈拉、台湾双姓等多字姓） |
| `pinyin_auto` / `pinyin_auto_status` | 自动/人工覆盖的姓氏读音参考；状态 `source_auto` / `manual_surname_override` / `missing` |
| `pinyin_reviewed` / `pinyin_status` | 审校后的读音；当前仅 25 个 draft 行暂填 AI 初稿读音（`pinyin_status=draft`、`reviewer` 为空，**不等于已审校**）；取值 `draft` / `source_auto` / `manual_surname_override` / `missing` |
| `type` | `single`（单姓）/ `compound`（复姓/多字姓，2–5 字；类别待领域标注） |
| `family_frequency_tf` / `family_rank` | 1k 表的原始 `TF` 权重与排名（单位未说明，只用于排序） |
| `sinonym_ppm` / `sinonym_rank` | 仅对已确认姓氏补充的 ORCID 姓氏 ppm 参考 |
| `sources` | `family1k` / `baijiaxing` / `stevemao` / `sinonym`（分号分隔） |
| `status` | `candidate` / `draft` / `approved`（当前仅 25 个 draft） |
| `surname_note` | **平台自著**的姓氏说明（传统源流/郡望，标明“待考”）；仅 draft/approved 填写 |
| `author` / `reviewer` / `reviewed_at` | 编辑与审核署名 |
| `version` / `source_refs` | 版本与来源引用 |

### 3.3 `all_characters.csv`

shunshi-kangxi-core 的 20,794 字事实字段（字符、拼音、笔画、部首、结构、五行参考），`status=reference`，**没有自著释义**；用途是避免“词库只覆盖 2,775 字”时无法查字，并为后续扩展提供参考。参考字不等于适合入名；对 GSC 8,105 的覆盖为 7,819 字。

## 4. 自著与编辑规则（必须执行）

1. **原创表达**：`name_meaning` / `meaning_tags` / `usage_note` / `surname_note` 必须由编辑团队用原创语言撰写；**不得整段复制或改写** MOE、CC-CEDICT、Wiktionary、shunshi 的 `defs` 或任何现代版权词典/起名网站内容。可用公版《康熙字典》/古代典籍核对字义事实，但表达自行撰写；引用具体典籍须核对原文。
2. **不把参考值当结论**：`five_element_ref`、`pinyin_auto`、`kangxi_strokes` 是来源事实/厂商整理，待领域校核；`five_element` 不得直接对外称平台规则结论，五行规则仍需按流派签署。
3. **不宣称吉凶/科学事实**：姓名释义是文化解释与编辑建议，不作命运、健康、财富等保证；不写“必定”“最旺”等绝对化用语。
4. **性别倾向非限制**：`gender_hint` 只反映常见用法，须注明“非绝对限制”；不得贬低任何性别或姓名选择。
5. **姓氏源流谨慎**：多源、异说、迁徙与郡望复杂；`surname_note` 写“传统多称”“待考”，不写唯一结论；涉及具体支系/名人须有文献依据。
6. **不编造**：不虚构“某姓名人数/重名率/官方排名”，不使用未授权姓名库或起名网站数据；`corpus_count`/`sinonym_ppm` 只作估算。
7. **不涉及真实名人背书**：不写“某名人同款”“某大师推荐”；不使用未经授权的姓名实例。
8. **敏感与生僻字**：不把有负面含义、歧义、易误读的字推荐为“适合入名”；`nameUsage` 式的“适合/慎用/不适合”判断由领域审核后填写（本版未加此列，后续可在 `usage_note` 或新增字段记录）。
9. **AI 辅助初稿**：当前前两批 240 字 + 25 姓氏由 AI 辅助起草，`author` 标注、`status=draft`；**必须由领域负责人逐条复核，不能把 AI 初稿当已审核内容。** 审核通过后才可改为 `approved` 并填 reviewer/reviewed_at。
10. **版本与可追溯**：每次修改更新 `version`；不得覆盖上游原始包/哈希；编辑底稿与生成文件可重建；删除/改写已批准内容需记录变更。

## 5. 审核与发布流程

1. **编辑初稿**（本版已完成前两批 240 字 + 25 姓氏）：按 A→B→C 分档撰写，记录作者/版本。
2. **事实核对**：核对拼音、康熙笔画、部首、结构、五行参考与来源是否一致；对姓氏读音/源流做文献核对。
3. **领域审核**：命名/姓名学/古典文献领域负责人逐条复核；通过则 `status=approved`、填写 `reviewer`、`reviewed_at`；驳回则保持/回退为 `candidate` 并记录原因。
4. **双人复核（建议）**：至少一位领域审核 + 一位编辑/合规复核；收费产品上线前完成法务/合规对宣传口径的审阅。
5. **发布**：仅 `approved` 行进入产品展示；`candidate`/`draft` 不对外；产品需标注“释义为平台编辑内容，仅供参考”。
6. **导入**：本版数据尚未导入 R1 数据中心；后续建议以独立数据集（如 `naming_lexicon`、`naming_surnames`）登记来源、审核后发布，并绑定数据/规则版本；不得以本数据文件绕过 G1 来源授权与双人审核流程。

## 6. 覆盖进度与扩展目标

| 阶段 | 范围 | 状态 |
|---|---|---|
| 已观测核心底表 | 现代姓名用字 2,775 + 扩展参考 20,794 + 姓氏候选 1,131 | **已完成**（本次） |
| 规范审查池 | 以《通用规范汉字表》8,105 字（一级 3,500、二级 3,000、三级 1,605）作为后续补充审查范围 | 待启动（需领域筛选，不等于都适合入名） |
| 第一批自著 | 最常用 120 字 + 25 个常见姓氏说明 | **初稿完成，待领域审核** |
| 续批（v0.2） | A 档第 121–240 位 120 字 | **初稿完成，待领域审核** |
| 下一批 | A 档余下约 260 字（A 全 500） | 待启动 |
| 后续 B 档 | B 档 1,000 字 | 待启动 |
| 后续 C 档 | C 档 1,275 字 + 评估扩展 20,794 字中可入名字 | 待启动 |
| 姓氏完善 | 1,131 姓氏的读音/类别复核 + 说明撰写；剔除/校正上游疑似错字；视需要从公版姓氏书补充更多历史复姓、满族/台湾双姓与生僻姓 | 待启动 |
| 产品接入 | 导入数据/规则版本、页面标注、检索/推荐、审核与回滚 | 待启动 |

**“尽量全面”目前指**：① 姓名用字已建成 2,775 个现代已观测核心 + 20,794 字扩展参考；② 姓氏已合并 1,131 个许可明确的免费候选（1,027 单姓 + 104 多字姓）；③ 已写出前两批 240 字 + 25 姓的释义/说明初稿。**这不是“全集”，也不等于全部释义已写完或已审核**：姓名用字仍受语料覆盖限制，姓氏离全国在用姓氏全量仍有明显差距。编辑任务按 A→B→C 推进；在全部审核完成前，不得宣称“词库已完整/权威”。

## 7. 来源、许可与署名

| 来源 | 用途 | 许可 | 备注 |
|---|---|---|---|
| `wainshine/Chinese-Names-Corpus` @`47d4af8` | 1.14M 人名语料（名字用字/频率）；1,074 姓氏表；`family_frequency_tf` | Apache-2.0 | 仓库自述数据来自互联网/汇总；Apache-2.0 为仓库声明，数据来源偏差需标注；许可证全文见 `data/naming/licenses/` |
| `allenai/sinonym` @`6d4da00` | 名字用字 ppm、姓氏 ppm（ORCID 派生）；补入 3 个传统复姓（公玉、南荣、仲长） | Apache-2.0 | ORCID 公共数据的使用条款需法务复核；样本偏科研/署名场景；601 条姓氏含噪声；仅作非官方估算 |
| `stevemao/chinese-surnames` @`01a5494` | 补充 31 个 2 字及以上姓氏（满族哈拉、台湾双姓、古姓等） | MIT | 来源未说明；未取新增单姓；多字姓类别与读音待领域审核；许可全文见 `data/naming/licenses/` |
| `shunshi-kangxi-core@0.1.1` | 拼音、康熙/简繁笔画、部首、结构、五行参考；20,794 字参考表 | MIT | 其 `defs`（现代释义）**未复制入库**；`kangxi-text` 未复制；五行约 40% 缺失且为厂商整理；未覆盖 GSC 的 286 字 |
| 维基文库《百家姓》公版原文 | 补充罕见姓氏 | 公版（`PD-old`）；维基文库贡献按 CC BY-SA/GFDL | 本次逐字解析、OpenCC t2s 化简；异体/通假与复姓切分待校 |
| 项目自著编辑内容 | 240 字释义 + 25 姓氏说明及后续内容 | 项目所有（未授予再分发许可） | AI 辅助初稿，待领域审核；当前无 approved |
| 扩展候选（未并入） | 同仓库古名语料、`zhuangya/fuxing` 复姓表、公版姓氏书（《通志·氏族略》等） | 各异（含 CC BY-SA/公版） | 古名语料仅作古风扩展池；`zhuangya` 无仓库许可证且可能受 BY-SA 约束，需法务确认；公版书需自行整理校勘 |
| 待选（未使用） | 台湾教育部辞典、Wiktionary、CC-CEDICT 等 | — | **未用于本词库**；仅在调研中作为参考/备选；MOE 不可改作/简体化，避免污染自著版权链 |

完整署名、文件 SHA-256 与许可证位置见 [data/naming/NOTICE.md](../data/naming/NOTICE.md) 与 `data/naming/licenses/`。**若未来要上线收费，仍需法务审阅：** 上游 Apache-2.0/MIT 的声明与分发方式、ORCID 数据条款、姓氏/人名语料的来源与隐私（仅使用公开聚合频率，不使用个人可识别信息）、自著内容与 AI 辅助的著作权/合规说明。

## 8. 校验与复现

```powershell
python scripts/naming_lexicon.py
python -m unittest scripts/tests/test_naming_lexicon.py -v
```

当前结果：`name_characters=2775 drafts=240 approved=0 tiers={A:500,B:1000,C:1275}; surnames=1131 (single=1027, compound=104) drafts=25 approved=0; all_characters=20794; missing_pinyin=0`。

数据文件可直接在编辑器/表格中审校；`name_meaning_drafts.csv` 与 `surname_notes_drafts.csv` 为可独立提交审核的编辑稿。后续更新须同步更新本规格、NOTICE、版本号与校验测试。

## 9. 下一步

1. 领域负责人审阅前两批 240 字 + 25 姓氏；修订/驳回记录回写。
2. 启动 A 档余下约 260 字，随后 B/C；每批按同一模板与审核流程。
3. 复核 1,131 姓氏的读音与类别；处理 3 个疑似上游错字、3 个繁体同简体姓氏的检索归并；评估从公版姓氏书补充历史复姓/生僻姓，及古名扩展池的筛选入库。
4. 姓名用字以《通用规范汉字表》8,105 字为规范审查池，补充语料未覆盖字；每批须记录来源与审核结论。
5. 设计 `naming_lexicon` / `naming_surnames` 数据集 schema 与导入批次；在来源登记、审核与 G1 相关签署完成后再导入发布。
