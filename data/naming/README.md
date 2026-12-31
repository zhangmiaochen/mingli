# 命名用字释义库（自著）· 数据目录

本目录是平台自著的“命名用字释义库”的候选数据、编辑底稿与许可材料。规格、字段字典、编辑/审核规则与覆盖范围见 [docs/r1-naming-lexicon.md](../../docs/r1-naming-lexicon.md)。

- 状态：**draft/候选阶段，尚未领域审核、尚未导入 R1 数据中心**；无 approved 行。
- 版本：当前续批 v0.2（2026-12-31 A 档第 121–240 位）；行级版本见各 CSV 的 `version` 列，未改动行保留 `2026-12-31.v0.1`。
- 许可：上游事实数据按各自许可（Apache-2.0 / MIT / 公版）；自著编辑内容归项目所有，当前为 AI 辅助初稿，待领域审核。详见 [NOTICE.md](NOTICE.md) 与 `licenses/`。

## 文件

| 文件 | 行数（不含表头） | 说明 |
|---|---:|---|
| `name_characters.csv` | 2,775 | 现代已观测姓名用字核心（A 500 / B 1,000 / C 1,275）；240 条自著 `draft`（A 档第 1–240 位），其余 `candidate` |
| `surnames.csv` | 1,131 | 姓氏候选（单姓 1,027、多字姓 104；按简体去重 1,128）；25 条 `draft` 说明，其余 `candidate` |
| `all_characters.csv` | 20,794 | 扩展参考字库（事实字段；`status=reference`，不等于适合入名） |
| `name_meaning_drafts.csv` | 240 | 姓名释义自著底稿（待审；两批 A 档 1–240） |
| `surname_notes_drafts.csv` | 25 | 姓氏说明自著底稿（传统源流，待考） |
| `licenses/` | — | Chinese-Names-Corpus / sinonym 的 Apache-2.0；shunshi-kangxi-core / stevemao/chinese-surnames 的 MIT |

## 快速校验

```powershell
python scripts/naming_lexicon.py
```

预期：`name_characters=2775 drafts=240 approved=0 tiers={'A': 500, 'B': 1000, 'C': 1275}; surnames=1131 (single=1027, compound=104) drafts=25 approved=0; all_characters=20794; missing_pinyin=0`。

## 重要限制

- `name_meaning` / `meaning_tags` / `usage_note` / `surname_note` 是**项目自著初稿**，不是词典原文，也未通过领域审核；不得声称权威或完整。
- **2,775 是“现代已观测姓名用字核心”，不是全部姓名用字或“适合入名”的结论。** 语料含噪声/姓氏污染；`sinonym` 与姓氏重合较多。2,775 全部落在《通用规范汉字表》8,105 字内；`all_characters.csv` 覆盖其中 7,819 字，缺 286 个扩展区生僻字。当前只写了 A 档前 240 字，其余 2,535 字仍为候选；`兵、发、根、妹、虎` 等传统/少用字已在 usage_note 标注，仍须领域审核。
- `pinyin`（非 draft 行）、`five_element_ref`、`kangxi_strokes` 等来自 shunshi 或自动覆盖，**待领域复核**；五行约 40% 缺失，`five_element_status` 已标明。
- `pinyin_auto` 为姓氏读音参考（含 36 个特殊读音覆盖），仍可能出错；`pinyin_reviewed` 仅 25 个 draft 行暂填 AI 初稿读音，`reviewer` 为空，不等于已审校。
- `corpus_count`/`corpus_ppm`（120W 人名语料）与 `sinonym_ppm`（ORCID）是**非官方估算**；`family_frequency_tf` 的原始单位在源表中未说明，只用于排序。
- 姓氏名单由 Chinese-Names-Corpus 1k 表 + 公版《百家姓》+ stevemao（MIT，31 个多字姓）+ sinonym（3 个传统复姓）合并为 **1,131**；按简体去重 1,128。**不是户籍全量**；`於/乾/甯` 为独立姓氏但简体与 `于/干/宁` 同形；上游 1k 表含 `殴阳`、`夏候`、`冷狐` 三个疑似错字（已保留并标注待校）；满族哈拉、台湾双姓、古姓等类别待领域审核。更全需公版姓氏书/授权资料并逐条校勘。
- 多字姓现有 104 个（2–5 字）；其读音主要为逐字自动拼音，个别有手工覆盖，均仅作参考。
- 未使用 MOE/Wiktionary/CC-CEDICT/shunshi 的现代释义文本；未使用任何起名网站或未授权姓名库；未使用 NC（禁商用）姓氏/姓名数据。

## 变更要求

改动数据前先读规格 §4–§5：保持 `status` 语义；`approved` 必须填 reviewer/reviewed_at；同步更新版本、NOTICE 与测试；不要覆盖上游原始哈希记录。
