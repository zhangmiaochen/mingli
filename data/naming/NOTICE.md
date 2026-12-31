# 命名用字释义库 · 来源、许可与署名声明

本目录的数据是多个免费/开源来源的**事实字段**与项目**自著编辑内容**的组合。不同部分的许可不同；分发或上线前请按本声明与 `licenses/` 中的文本履行义务。本声明不是法律意见。

## 1. 项目自著编辑内容

以下字段/文件为项目自著（当前为 AI 辅助初稿，待领域审核）：

- `name_characters.csv` 中的 `name_meaning`、`meaning_tags`、`usage_note`
- `surnames.csv` 中的 `surname_note`
- `name_meaning_drafts.csv`、`surname_notes_drafts.csv`

版权归项目所有；当前未授予第三方再分发许可。`author` 列标注为 `DeepSeek（AI 辅助初稿）`，`status` 为 `draft` 或 `candidate`；在领域负责人审核并填写 `reviewer`/`reviewed_at` 前不得标记为 `approved`。自著内容不得被理解为已获领域权威认可。

## 2. 上游来源与许可

| 来源 | 版本/快照 | 用途 | 许可 | 文件/许可位置 |
|---|---|---|---|---|
| `wainshine/Chinese-Names-Corpus` | commit `47d4af8d816f6212787ddfc49173cac3b994b58d`（2025-11-09） | `Chinese_Names_Corpus（120W）.txt`：姓名语料与名字用字频次；`Chinese_Family_Name（1k）.xlsx`：1,074 姓氏与原始 TF；`family_frequency_tf` | **Apache License 2.0** | `licenses/Chinese-Names-Corpus-LICENSE.txt`；原始文件 SHA-256 见 §3 |
| `allenai/sinonym` | commit `6d4da00e4949e4470aa38ac16340e468be76e7bd`（2026-12-11）；包版本 0.7.5 | `givenname_orcid.csv`：名字用字 ppm；`familyname_orcid.csv`：已确认姓氏的 ppm；补入 3 个传统复姓（公玉、南荣、仲长） | **Apache License 2.0** | `licenses/sinonym-LICENSE.txt`；原始 CSV SHA-256 见 §3 |
| `shunshi-ai/kangxi-mcp` / `shunshi-kangxi-core` | npm `shunshi-kangxi-core@0.1.1` | `chars.json.gz`、`struct.json.gz` 的拼音、笔画、部首、结构、五行参考；`all_characters.csv` 的 20,794 字事实字段；姓氏/名字自动拼音参考 | **MIT License**（Copyright © 2026 Shunshi.AI） | `licenses/shunshi-kangxi-core-LICENSE.txt`；tarball SHA-256 见 §3 |
| `stevemao/chinese-surnames` | commit `01a5494c829d0257c196c8136996a642cc871d08`（2016-01-01） | 补充 31 个 2–5 字姓氏（满族哈拉、台湾双姓、古姓等）；`index.json` | **MIT License**（Copyright © Steve Mao） | `licenses/stevemao-chinese-surnames-LICENSE.txt`；原始 `index.json` SHA-256 见 §3 |
| 维基文库《百家姓》 | 公版原文（`PD-old`）；本次页面抓取 | 姓氏补充（化简后 501 个，去重；23 个不在 1k 表中） | 公版原文；维基文库页面贡献按 CC BY-SA/GFDL | 原文哈希见 §3；未复制现代注释/译文；OpenCC `t2s` 化简 |
| Unicode / OpenCC | 仅用于数据校核/转换（`opencc-python-reimplemented` 0.1.7，Apache-2.0） | 百家姓简繁转换 | Apache-2.0 | 未在本目录再分发 OpenCC 代码 |

**未使用**：台湾教育部辞典（MOE）、Wiktionary/Kaikki、CC-CEDICT、shunshi 的 `defs.json.gz`（现代释义）、`kangxi-text.json.gz` 原文、任何商业词典/起名网站/未授权姓名库。`shunshi` 仅用于事实字段；其 `kangxi-text` 未经复制入库。

## 3. 固定文件与 SHA-256

原始下载文件仅用于生成上表数据，未随仓库提交；记录哈希以便复现：

| 文件 | 字节数 | SHA-256 |
|---|---:|---|
| `Chinese_Names_Corpus（120W）.txt` | 12,053,225 | `A3893F8C1D3E9BFAA81ED81EC708F4550523E7697338A610745D90BECE1F2DE5` |
| `Chinese_Family_Name（1k）.xlsx` | 28,111 | `2493400301B0A23DFABF05F248E505E4FB6D5FA4B0ED737F869F15FA03480310` |
| `sinonym/familyname_orcid.csv` | 12,819 | `1354E986B792E7751E7A9915DE35FBACE04BB1865E75F2A63D6B1C5D36FCAA75` |
| `sinonym/givenname_orcid.csv` | 60,768 | `B27912B0E51E7E2FEC2E13EFB45BD0DF0A91C52505386A6E5C0C19339635FEC1` |
| `shunshi-kangxi-core-0.1.1.tgz` | 4,163,688 | `196E4DE9C5447E5E2B456069441582FD72624225AFEA872C7E0FCD5431CC3434` |
| `stevemao/chinese-surnames/index.json` | 7,780 | `25F51AEF1DE24944CF68020473DD42332DC9DF326837BAD7A64A63432DA7BD0D` |
| 维基文库《百家姓》raw | 2,513 | `0CEEEA4896DBD8673580FF11879E0539399BDCED08D5B7CEC01BF342DF23B15E` |

公式：`name_characters` 2,775 = 120W 语料给定名用字（2,238）∪ sinonym 名字用字（2,526）；`surnames` 1,131 = 1k 表（1,074）∪ 百家姓化简去重（501，其中 23 个新增）∪ stevemao 多字姓（31）∪ sinonym 传统复姓（3）；`all_characters` 20,794 = shunshi-kangxi-core 参考字表。1,131 按简体去重为 1,128（`於/乾/甯` 与 `于/干/宁` 同简体形，本版保留原字形）。所有多音字/异体、繁简、姓氏读音、五行与结构字段仍需领域/文献校核。

## 4. 署名与合规提示

- Chinese-Names-Corpus（Apache-2.0）：保留版权与许可声明；建议在产品“数据来源”页署名 `Chinese-Names-Corpus` 并附仓库链接；数据来自互联网/汇总，**不是官方人口统计**。
- sinonym（Apache-2.0）：保留版权/许可声明；其 ORCID 派生数据的来源为 ORCID 公共记录，**ORCID 数据的使用条款需另行确认**；样本偏科研/署名场景，ppm 仅作估算。
- shunshi-kangxi-core（MIT）：保留版权与许可声明；其“五行”约 40% 缺失且为厂商整理，**不作为平台规则结论**；`kangxi_strokes` 为包内字表口径，待领域复核。
- 百家姓：公版原文；维基文库贡献按 CC BY-SA/GFDL；如使用其页面文本的创造性部分，需遵守相应许可。
- stevemao/chinese-surnames（MIT）：保留版权与许可声明；该仓库未说明上游来源；本次只取 31 个多字姓，未取 178 个新增单姓；满族哈拉、台湾双姓、古姓等类别与读音待领域审核。
- 所有 `name_meaning`/`surname_note` 等为自著初稿；**没有 `approved` 行**；不得将本数据描述为已审核、权威、完整或官方。
- **口径限制**：2,775 是“现代已观测姓名用字核心”，不是全部姓名用字；1,131 是许可明确的保守姓氏合并结果，不是全国姓氏全量。2,775 全部落在《通用规范汉字表》8,105 字内；`all_characters.csv` 覆盖 GSC 中的 7,819 字，缺 286 个扩展区生僻字。上游 1k 表含 `殴阳`、`夏候`、`冷狐` 三个疑似错字，已保留并标注待校。
- 收费/商业使用前，请法务复核：上游许可声明与分发方式、ORCID 条款、自著/AI 辅助内容的权属与宣传口径、以及“传统源流待考”内容的表述。

## 5. 当前版本

- 当前发布版本：v0.2（2026-12-31 增补 A 档第 121–240 位 120 字初稿）。行级版本：续批新增/修改的 120 个 `name_characters` 行与 120 个 `name_meaning_drafts` 行为 `2026-12-31.v0.2`；其余未改动行/文件保持 `2026-12-31.v0.1`。
- 文件：`name_characters.csv`（2,775；240 drafts）、`name_meaning_drafts.csv`（240）、`surnames.csv`（1,131；25 drafts；简体唯一 1,128）、`surname_notes_drafts.csv`（25）、`all_characters.csv`（20,794）。
- 校验：`python scripts/naming_lexicon.py` 通过；`scripts/tests/test_naming_lexicon.py` 通过。
