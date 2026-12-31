# 数据源落地调研与推荐组合（R1-G1 待签建议稿）

- 日期：2026-12-31
- 分支：`feature/r1-data-foundation`
- 状态：**调研与待签建议，不是批准文件、采购决定、授权证明或法律意见。** 未导入任何真实数据（仅下载调研样本/README）；未取得新授权；R1/G1 未通过、R2 未启动、目标仍 blocked 的状态不变。
- 目的：回答“数据源具体用什么”。在 [数据源与技术决策基线](r1-data-technology-decision-baseline.md) 的高层来源建议之上，给出经本次网络检索与许可核验的具体候选、推荐组合、使用限制和仍需采购/领域签署的事项。
- 用户约束（2026-12-31）：**只使用开源或免费数据源**。本调研中原本以付费/采购为首选的选项（Swiss Ephemeris Professional、授权康熙/现代词典、HKO 年历/节气书面授权等）不纳入本轮选型；免费/开源替代见 §0.1。若未来改变该约束，需另行批准。
- 方法：2026-12-31 实际检索官方页面、GitHub README/LICENSE/元数据、发布页与公开政策；数据“来源明确、许可可核验、版本可固定、可复现”优先；许可证以原文/仓库声明为准。**部分站点本次不可达或条款未读取，已明确标“未核验/待确认”；公开页面与 MIT 声明不等于已完成商业授权审查，最终由法务/数据/领域责任人签署。**

## 0. 推荐结论（许可全景；免费/开源约束下以 §0.1 为准）

> 下表是含付费候选的许可全景。**按用户 2026-12-31 只使用开源/免费的要求，实际选型以 §0.1 为准；本表中的付费首选（授权康熙/词典、Swiss Professional、HKO 年历授权等）不采用。**

| 领域 / 字段 | 首选（待签） | 备选 / 交叉校验 | 许可与关键义务 | 建议动作 |
|---|---|---|---|---|
| 字符基础、编码、英文释义、读音、部首/部外笔画、繁体/异体关系 | **Unicode 18.0.0 UCD / Unihan** | CNS11643（OGDL）补充 | Unicode License v3：可商用，须保留版权/许可声明；`kTotalStrokes` 是 IRG 口径，不是康熙笔画；无五行/姓名吉凶 | 导入原始包，固定版本/文件哈希；保留许可证与 NOTICE |
| 康熙笔画（起名/五格） | **Unihan `kRSUnicode` + 214 部首标准笔画表派生**，并经领域负责人按选定底本校核 | `w2xg2022/kangxizidian`（MIT，修正版）、`breezyreeds/kangxi-strokecount`（MIT）做逐字对照/初始化；`shunshi-ai/kangxi-mcp`（MIT）仅作尽调后试点；权威版本可采购授权字典 | Unicode/MIT 或采购合同；需处理繁体归一、姓名例外、简化字、异体字；不能把现代笔画或 `kTotalStrokes` 标成康熙笔画 | 先做派生/对照数据集与抽检；对外承诺某版《康熙字典》时采购或专家逐字校核 |
| 笔顺/书写图形（仅当 R2 纳入笔顺动画） | **Make Me a Hanzi `graphics.txt`** 或 **hanzi-writer-data 2.0.1** | CNS11643 笔顺（台湾标准）；Hanzi Writer 代码 MIT 但数据同为 APL | **Arphic Public License（APL）**：可商用/再分发，须保留许可与署名，修改须注明并以 APL 相同方式公开；`dictionary.txt` 另为 LGPL-3.0-or-later | 仅在需要时引入；法务审阅 APL/LGPL 对数据库、离线包、SaaS 的适用；与字典数据分层 |
| 简繁/异体转换 | **OpenCC 1.4.2（Apache-2.0）** + Unihan variants | 姓名/姓氏专用例外表 + 专家校核 | Apache-2.0：保留许可/NOTICE、注明修改；转换不是一对一的异体字典 | 固定版本；姓氏与姓名用字单独建表校核 |
| 读音（拼音/多音） | Unihan `kMandarin`/`kHanyuPinyin` | `mozillazg/pinyin-data`（MIT）、`hotoo/pinyin`（MIT）补充 | Unicode/MIT；数据来源/覆盖需固定版本 | 多音字、姓氏读音需领域规则；不能只用最常用读音 |
| 字义/释义、起名寓意 | **自建编辑内容 + 采购可修改的现代词典/辞书** | 台湾教育部辞典（**CC BY-ND 3.0 TW**，仅原样繁体、不得改作）；CC-CEDICT（CC BY-SA 4.0，英文）；Wiktionary/Kaikki（CC BY-SA 4.0 + GFDL，社区质量） | ND/SA/署名义务；没有发现可自由改写的简化中文商用开放字典；`chinese-xinhua` 自述抓取、“无商业目的”，不推荐 | 起名字义全部自著并单独确权；词典释义按许可隔离；不抓取新华/汉典/起名网站 |
| 五行、五格/三才、姓名吉凶寓意 | **自建规则 + 领域负责人签署**（method+school+ruleVersion） | `shunshi-ai/kangxi-mcp`（MIT）五行标注可作种子/对照：约 60% 覆盖、各派分歧、来源为厂商整理；不能当权威 | 自有；如采用 MIT 数据须保留声明并标注来源/覆盖限制 | 建立规则版本与样例；不把任何开源标注当唯一正确 |
| 姓名用字频率、重名率 | **无开放商用权威源**；采购/合作或自有业务数据（合规去标识） | `Chinese-Names-Corpus`（Apache-2.0，语料汇总，仅可作估算参考）；`ChineseNames`（CC BY-NC-SA + GPL-3，明确非商业，不能商用） | 官方查询无批量开放许可；不要抓取官方查询或起名站；估算必须显著标注非官方 | 不将其用于“官方重名率”宣称；如需该能力，单列数据采购/合规 |
| 典籍原文（诗经/楚辞/唐诗/宋词） | **`chinese-poetry/chinese-poetry`（MIT）** | 中文维基文库（CC BY-SA 4.0 + GFDL，溯源较强、共享义务重）；CText 走机构订阅；Kanripo 许可待澄清 | MIT：保留版权/许可声明；**README 自述“数据来源于互联网、采集无记录”，核心子集有 OCR/形近讹字**；现代注释/译文需另授权 | 先作为原文候选底库，自建校勘/出处/版权状态；释义自著；不采用现代版权注释 |
| 农历日期（官方基准/校验） | **香港天文台（HKO）公历农历对照表/API（1901–2100）** | lunar-go v1.4.9（MIT）作计算引擎；sxtwl_cpp（BSD-3）作第二实现 | HKO 适用 DATA.GOV.HK 条款：可商用、署名、承认政府 IP、弥偿、as-is；年表 1901–2100，API 仅 2023-01-01 至当前年+2；远期临界日期可能差一日 | 固定 HKO 版本/年份；全量对账；临界日期提示；HKO 官网年历/节气材料不属该开放数据集 |
| 节气 / 黄历宜忌 | 节气：lunar-go 计算 + 官方/独立核对；**宜忌/冲煞/神煞：自建规则 + 领域签署**（可依公版《钦定协纪辨方书》等规则来源） | HKO 年历/24 节气页面**商用须事先取得 HKO 书面授权**，未授权仅内部参考；JPL Horizons 仅内部抽检、许可未明；`lunar-go` 宜忌数据作者自述来自 2345 网页且再授权不确定；sxtwl 不含宜忌 | GB/T 33661-2017 仅规范农历编算，不规定宜忌；无开放权威宜忌库；`cnlunar` 自定义 MITNC/README GPL 冲突、待法务 | 不把 lunar-go/任何开源库的宜忌直接上架；领域逐条签规则/出处/样例，或采购授权 |
| 占星星历 | **Swiss Ephemeris 3.02.00 Professional（CHF 700 / 6 年 / 无限项目）** + 官方 C 库或官方 `pyswisseph3` sidecar | 零许可费备选：JPL DE440/DE441 + Astropy/Skyfield + 自建宫位/相位；Ephemera（MIT，新项目）仅 PoC；Kerykeion 商业授权需询价；Astronomy Engine（MIT，±1′）仅校验/低精度兜底 | 双许可：AGPL 或 Professional；必须在分发/公开服务前选定；闭源需 Professional；**不要用 `astrorigin/pyswisseph`（AGPL-only）或已弃用的 flatlib** | 商业闭源首选 Professional；先用官方封装验证；领域签署默认配置；与 JPL 独立交叉验证 |
| 地理 / 时区 | **R2 先手工地点/坐标 + IANA tzdb 2026f**；GeoNames 可选搜索层（CC BY 4.0） | OSM 首期不用；中国非官方行政区划数据许可不干净（modood 无坐标停更；AreaCity 上游许可不清；国家地名信息库限制商业原版转载） | IANA 公有领域（个别 BSD 文件）；GeoNames 署名/字段级上游许可；历史时区靠人工覆盖；新疆时间须显式选择 | R2 做手工表单 + tz 校验；历史时区人工覆盖并记录来源；GeoNames 后置 |
| AI | 不在本调研范围；R3 按 D-11 另定 | — | — | 不参与基础计算；不纳入本轮决定 |

## 0.1 免费/开源优先方案（用户 2026-12-31 指示；待签）

> 全部为开源/免费候选，但“免费”不等于“无义务”：仍需遵守各自许可（署名、相同方式共享、禁止改作、保留声明等），并由数据/法务/领域负责人签署后导入。**本轮未导入。**

| 需求 | 免费/开源选择（待签） | 许可与义务 | 覆盖与关键限制 |
|---|---|---|---|
| **康熙字典** | **`shunshi-kangxi-core` 0.1.1（npm，MIT）**：20,794 字；康熙笔画、简体/繁体笔画、部首、五行、拼音、注音、字形结构、现代释义、**17,034 条康熙原文**；`shunshi-ai/kangxi-mcp` 同数据；对照：`breezyreeds/kangxi-strokecount`、`w2xg2022/kangxizidian`（均 MIT）；**维基文库《康熙字典（同文书局本）》**（公版原文，未校对，贡献按 CC BY-SA）可补全原文 | MIT（须保留版权/许可声明）；维基文库公版原文 + CC BY-SA/GFDL | 现有 MIT 康熙数据覆盖常用 2 万余字、康熙原文 1.7 万条，不等于完整 4.7 万条目；`shunshi` 为新项目 v0.1，未列具体底本/校勘，五行约 60% 覆盖；维基文库本“尚未校对”；**需领域按选定底本抽检并签署，不能直接称“授权康熙版本”** |
| **现代词典** | **台湾教育部《重編國語辭典修訂本》/萌典**（通过 `g0v/moedict-data` 等格式）；**Wiktionary / Kaikki**（中文释义）；**CC-CEDICT**（英文释义）；`shunshi-kangxi-core` 的现代释义仅作常用字补充 | 教育部辞典：**CC BY-ND 3.0 TW**（可商用，**不得改作**；依教育部解释，格式转换/后续应用不属改作；须署名）；Wiktionary/Kaikki：**CC BY-SA 4.0 + GFDL**（可改但须相同方式共享）；CC-CEDICT：**CC BY-SA 4.0**；`shunshi`：MIT | **没有免费的、可自由改写的简体中文现代汉语词典**。如需免费：MOE 为繁体、不可改作；Wiktionary 可改写但须按 BY-SA 共享且质量参差；CC-CEDICT 为英文；CNMan《现代汉语词典》第 7 版全文无合法开放授权，**不得使用**。起名字义/寓意仍应自著 |
| **黄历** | **`donma/LunarData`（MIT）**：1970–2100 共约 47,847 天，含农历、干支、节气、冲煞、宜忌、吉时、建除、二十八宿、九宫飞星、彭祖百忌、五行、吉神/凶神、方位等；计算引擎 `lunar-go`（MIT）；规则对照 `cnlunar`（《钦定协纪辨方书》口径，自定义许可/GPL 表述冲突，仅参考）；农历日期以 HKO 开放表校对 | MIT（LunarData/lunar-go）；`cnlunar` 自定义许可未采纳；HKO 开放数据按 DATA.GOV.HK 条款 | LunarData 为 2026 年新项目，README 自述由 AI 协助开发、**未给出逐条规则底本/校勘**；1970 前无数据；宜忌/神煞不是国家标准，流派差异大；**必须领域负责人按选定体系逐条审核并签署**；不把 lunar-go/cnlunar/LunarData 的宜忌直接当权威 |
| **姓名频率** | **`sinonym`（Apache-2.0）数据文件**：`familyname_orcid.csv`（601 个姓氏，ppm）、`givenname_orcid.csv`（2,526 个名字用字，ppm），由 ORCID 公开记录统计；**`wainshine/Chinese-Names-Corpus`（Apache-2.0）**：约 120 万中文常见人名，可统计字频/名频；两者可作语料/ORCID 估算 | Apache-2.0；ORCID 公共数据的使用条款需复核；Chinese-Names-Corpus 数据来源为语料/词典汇总；`familyname_orcid.csv` 含非姓氏噪声，不能直接当姓氏名单 | **没有免费、权威、可商用的官方姓名频率/重名率数据**；ORCID 样本偏科研/署名场景，语料样本有偏差，只能作估算；不得宣称“官方重名率”；`ChineseNames`（CC BY-NC-SA）与 `CN-RealNames`（CC BY-NC-SA）为非商业，商用不用；不抓取官方查询 |
| **HKO 年历/节气** | **HKO 开放数据只含“公历与农历对照表”（1901–2100，free under DATA.GOV.HK 条款）**；HKO 官网年历/24 节气页面**不是开放数据**，商用须事先取得 HKO 书面授权——按“只用开源/免费”约束**不使用**。节气/黄历数据改用 **LunarData（MIT，1970–2100）**、`lunar-go`/`sxtwl` 计算，并用 **Astronomy Engine（MIT）/Skyfield+JPL（MIT/公有领域）** 独立校验；农历日期仍以 HKO 开放表为官方基准 | HKO 开放数据：可商用、署名、承认政府 IP、弥偿、as-is；开源库 MIT/BSD/公有领域 | HKO 年历/节气页面数据不能免费纳入；免费替代没有 HKO 官方背书，需领域验收；HKO 农历表有 1901–2100 年表与 API（2023 至当前年+2）范围差异及临界日期“可能差一日”提示 |
| **占星星历（受同一约束）** | **不采用付费 Swiss Professional**；免费/开源路径：**Swiss Ephemeris AGPL**（仅当整个项目可接受 AGPL 开源）、或 **JPL DE440/DE441 + Astropy/Skyfield/jplephem（BSD/MIT，数据公有领域） + 自研宫位/相位**、或 **Ephemera（MIT，新项目）先做 PoC**；Astronomy Engine（MIT，约 ±1′）仅校验/低精度兜底 | AGPL（仅整体开源）；Astropy BSD-3、Skyfield/jplephem MIT、JPL 数据公有领域（需法务确认）；Ephemera MIT | 闭源商业下 AGPL 不可行；开源零许可费路线需自研占星层（估算 4–8+ 人周）并做精度验证；Swiss Professional（CHF 700/6 年）与 Kerykeion 商业授权不纳入本轮；`astrorigin/pyswisseph`（AGPL-only）、flatlib（弃用）不用 |

**必须接受的免费方案限制**：

1. **现代词典**：免费选项受 CC BY-ND（不得改作）或 CC BY-SA（相同方式共享）约束，且无免费可自由改写的简体中文词典；若使用 `shunshi` 现代释义，仍须尽调与领域校核。若这些义务不可接受，则只能自著释义或重新考虑采购（与“只用免费”冲突）。
2. **姓名频率**：只能用 `sinonym`/`Chinese-Names-Corpus` 的语料估算，明确标注“非官方、样本估算”；不能承诺官方重名率。
3. **HKO 年历/节气**：按免费/开源约束**不使用** HKO 年历/节气页面数据；使用 HKO 开放农历表 + 免费开源节气/黄历来源，并接受领域验收。
4. **黄历**：LunarData 等为开源数据/实现，许可免费但非官方标准；须领域签署规则与样例，1970 前不提供（或仅按已签规则另行计算）。

### 0.1.1 收费/商业产品下现代词典的可用性（2026-12-31 追加）

**结论：MOE 辞典可以用于收费产品，但只能“原样使用”；没有免费、可自由改写的简体中文现代词典。**

- **台湾教育部辞典（《重編國語辭典修訂本》等）**：官方[公眾授權網](https://language.moe.gov.tw/001/Upload/Files/site_content/M0001/respub/index.html)明确：“相關資料採創用CC-姓名標示-禁止改作 3.0 臺灣授權條款釋出；本授權條款允許使用者重製、散布、傳輸著作（**包括商業性利用**），但**不得修改**該著作，使用時必須遵照「使用說明」之內容要求。” 因此**收费/订阅产品可以使用**；但：
  - 必须署名并附许可信息、保留声明、遵守官方使用说明；不得暗示教育部背书；不得使用其商标/Logo 作为背书。
  - **不得改作**：不能改写、摘编、翻译、简体化、重新组织释义；不能把辞典文字改写后混入自有释义。CC BY-ND 3.0 TW 法律条款把“翻译、修改、衍生”等列为改用作品；**未修改完整作品的汇编**原则上不属改用作品，但数据库整合、格式转换、与自有内容混合展示是否越界，应由法务确认；MOE 对“格式转换及后续应用”的解释仅针对格式转换，不等于允许改字。
  - 付费墙/订阅限制与防复制技术措施不得限制接收者依许可行使的权利（CC BY-ND 要求）；具体访问控制设计请法务审核。
  - 本产品若以简体中文为主，**不要把 MOE 释义自动转成简体或改写**；可原样保留繁体作为独立词典模块，或只作内部参考。
- **Wiktionary / Kaikki（CC BY-SA 4.0 + GFDL）**：允许商业使用，但**相同方式共享**：修改/改编后的内容或衍生数据库须按 CC BY-SA 4.0（或兼容许可）共享，须署名、附许可链接并注明修改。对闭源收费产品，数据层可能需单独开源/共享；是否构成衍生数据库需法务判断。可作为“愿意共享该数据层”的免费方案，**不宜默认视为可自由闭源使用**。
- **CC-CEDICT（CC BY-SA 4.0）**：可商用，但同样有 BY-SA 义务；且为英文释义，不是中文现代词典。
- **`shunshi-kangxi-core` 现代释义（MIT）**：许可证允许商用/修改/再分发；但数据底本/来源未详细披露、仅常用 2 万余字、新项目 v0.1；**收费上线前须完成来源尽调与领域抽校，不能作为唯一现代词典依据**。
- **不可用**：`CNMan/XDHYCD7th`（《现代汉语词典》第 7 版全文，无合法开放授权）、`chinese-xinhua`（自述抓取、无商业目的）、以及任何未授权商业词典/起名网站抓取内容。
- **收费场景落地建议（二选一）**：
  1. **免费方案**：MOE 辞典原样繁体展示（不改作、署名、遵守使用说明）+ 起名/释义改写内容全部自著；如可接受 BY-SA，再叠加 Wiktionary 并履行共享义务。
  2. **需要简体中文、可自由改写、且不共享自有数据库**：免费源无法满足，只能**采购可修改的现代词典授权**或**完全自著**；这与“只用开源/免费”存在冲突，需产品负责人取舍（不是技术问题）。

> 以上为基于官方页面与 CC 法律条款文本的判断，**不构成法律意见**；收费上线前请法务复核订阅/DRM 设计、汇编与改作边界、署名格式及数据层许可隔离方式。

**后续决定（2026-12-31）**：用户已选择**自著“命名用字释义库”**并优先尽量全面、姓氏尽可能全；首批交付见 [命名用字释义库规格](r1-naming-lexicon.md) 与 [数据目录](../data/naming/README.md)：现代已观测姓名用字核心 2,775 字 + 姓氏候选 1,131 个 + 20,794 参考字；首批 120 条释义与 25 条姓氏说明为 `draft`（AI 辅助初稿，待领域审核）；**未使用 MOE/Wiktionary/CC-CEDICT/shunshi 现代释义文本**，未导入、未批准。收费产品的现代词典路线因此以自著为主，不采购现代词典；若未来要做通用词典全量查询，再单独评估采购/合作。**口径限制**：2,775 是“已观测核心”而非姓名用字全集（另有 GSC 8,105 字规范审查池待补充）；1,131 是许可明确的保守姓氏合并结果，含 1,027 单姓 + 104 多字姓，不是全国姓氏全量；详见规格 §2。

## 1. 汉字、笔画、字义与姓名数据源

### 1.1 Unicode / Unihan（基础事实源）

- **版本/许可**：UCD/Unihan 当前 **Unicode 18.0.0**（UAX #38 日期 2026-09-01；Unihan 文件头 2026-07-31）；[Unicode License v3](https://www.unicode.org/license.txt) 允许商用、复制、修改、分发、销售，须保留版权与许可声明；[Terms of Use](https://www.unicode.org/copyright.html) 明确 `/Public/`、`/reports/` 下 Data Files 受该许可约束。
- **可用字段**：`kMandarin`/`kHanyuPinyin`（读音）、`kDefinition`（英文释义）、`kTotalStrokes`/`kAlternateTotalStrokes`（现代/代表字形总笔画）、`kRSUnicode`（康熙部首号 + 部外笔画）、`kTraditionalVariant`/`kSimplifiedVariant`/`kSemanticVariant`/`kZVariant` 等变体关系。
- **边界**：
  - `kTotalStrokes` 是 IRG 笔画计数规范（含部首，Informative），**不是康熙字典笔画**；不能标为“康熙笔画”。
  - Unihan 不提供结构化“五行”“姓名吉凶”字段；`kDefinition` 是英文暂定释义，不是可改写的简体中文词典。
  - `kRSUnicode` 可能多值、简化部首带撇号；派生康熙总笔画需自建 214 部首标准笔画表并处理归一/异体。
  - 引用 Unicode 数据不得暗示 Unicode 背书。
- **建议**：作为全平台字符基础与校核主源；导入时固定 UCD 版本/文件 SHA-256、保留许可证、记录修订来源。

### 1.2 现代笔画、笔顺与字形（可选）

| 候选 | 许可（原文依据） | 覆盖/状态 | 结论 |
|---|---|---|---|
| **Make Me a Hanzi**（`skishore/makemeahanzi`） | **数据分许可**：[COPYING](https://github.com/skishore/makemeahanzi/blob/master/COPYING)：`dictionary.txt` 为 **LGPL-3.0-or-later**；`graphics.txt`/`svgs.tar.gz` 为 **Arphic Public License**。GitHub 整体显示 NOASSERTION；Hanzi Writer 代码 MIT 不等于数据 MIT | >9000 简繁字；`graphics.txt` 含 `strokes`/`medians`（PRC 规范笔顺）；`dictionary.txt` 含英文释义、拼音、IDS 分解、词源、部首等；数据基本冻结在 2018-10-16 | **需要笔顺图形时的首选**；法务审阅 APL/LGPL；`dictionary.txt` 如不接受 LGPL 则不入库 |
| **hanzi-writer-data 2.0.1** | README 明确 **Arphic Public License**；无顶层 LICENSE（`/LICENSE` 404）；npm license 字段 `SEE LICENSE IN ARPHICPL.TXT`；**不是 MIT** | 约 9,574 个汉字 JSON（第三方清点）；仅 `strokes`/`medians`；npm 2.0.1 为 2018-10-01 数据；仓库数据最后提交 2019-06-22 | 与 Make Me a Hanzi 二选一；固定 npm 2.0.1 tarball 完整性或 repo commit；保留 ARPHICPL 与修改说明 |
| **CNS11643 全字庫**（台湾） | **OGDL v1 或 OFL 1.1 择一**（data.gov.tw 5961）；须显名 | 10 万多汉字/符号；属性档含注音、拼音、笔画、部首、部件、笔顺等；台湾标准/繁体语境 | 可作补充与交叉校验；**不能直接当大陆规范笔顺或康熙权威** |
| `theajack/cnchar` / `cnchar-data` | 代码/数据仓库声明 MIT，但 README 自述“词库来源于网络”，无原始出处/授权链 | 功能全（拼音/笔画/笔顺/偏旁/结构/释义/姓名等）；`cnchar-data` 1.1.0（2022-10） | **不推荐作为主数据源**；MIT 标签不能证明上游数据已清权 |
| `pwxcoo/chinese-xinhua` | 仓库 MIT，但 README 自述从各网站抓取、“无任何商业目的” | 16,142 汉字等 | **不推荐商用**；存在上游字典/网站权利风险 |
| `cjkvi-ids` / KanjiVG | cjkvi-ids 混合 GPLv2/CHISE 条款；KanjiVG CC BY-SA 3.0、日本汉字为主 | 部件拆解/日本笔顺 | 仅对照；不适合作为主源 |

### 1.3 康熙笔画（起名/姓名学的关键）

**先区分口径**：`kTotalStrokes`（Unihan 代表字形/IRG 口径）、现代手写笔画、**康熙笔画**（按 214 部首及部首本字笔画，例：氵按水 4、艹按艸 6、忄按心 4）是三种不同口径。Unihan 的 `kRSUnicode` 提供的是康熙部首号 + 部外笔画；总笔画需用 214 部首标准笔画表计算。

**推荐路径（待领域签署）**：

1. **可解释的开放派生基线**：Unihan `kRSUnicode` + 214 部首标准笔画表；用 OpenCC/Unihan variants 做繁体归一，并处理多值、简化部首、异体/繁简合并字；建立姓名专用例外表。
2. **逐字对照/初始化候选**：
   - [`breezyreeds/kangxi-strokecount`](https://github.com/breezyreeds/kangxi-strokecount)（**MIT**，Kawai Lo）：63,696 字，Unicode 11.0.0 中源自康熙字典的汉字；CSV 只给总笔画；README 说明按康熙部首计算（氵=水 4、艹=艸 6 等）。
   - [`w2xg2022/kangxizidian`](https://github.com/w2xg2022/kangxizidian)（**MIT**，基于上游修正 8 行）：63,696 字；用 Unihan 14.0 `kRSKangXi` + 214 部首笔画重算核对；附修正清单；明确提示：**简体字需先转繁体再查**、约 1,142 个简体字沿用繁体笔画、约 1,789 个采用简体自身字形、部分字与纸本总笔画可能差 1；Unicode 无康熙部首索引的字不在表内。
   - [`shunshi-ai/kangxi-mcp`](https://github.com/shunshi-ai/kangxi-mcp)（**MIT**，2026 新项目 v0.1）：20,794 字、17,034 条康熙原文、康熙/简繁笔画、部首、五行、拼音、结构、现代释义等；但 README 仅称取自字表/公开资料，未给出具体底本与整理方法；五行约 40% 缺失；**只建议尽调后作种子/对照，不作为权威**。
   - `samsonhoi/kangxi-dictionary`（MIT 声明、48,710 条，来源未记录）仅对照；`cnshD/Kangxi-Dictionary` 为 **CC BY-NC 4.0**（非商业），不进入商业产品。
3. **权威声明**：如果对外/合同要承诺“依据指定版本《康熙字典》逐字一致”，**采购授权字典/数据库或委托专家按底本逐字校核**；开放派生值只能作为“可解释、经校核的康熙口径笔画”，不能冒充授权字典版本。
4. **验收建议**：领域负责人抽样（至少覆盖常用字、姓名高频字、繁简合并字、异体字、已知争议字如 妍/𦼨/廊/流/朗/郎 等）+ 明确简体/繁体输入规则 + 记录转换规则版本；所有争议值以 `disputed/pending` 保留并复核。**不要把 Unihan `kTotalStrokes`、现代笔画或未授权第三方表直接标为“康熙笔画”。**

### 1.4 字义、读音、异体与简繁

- **读音**：Unihan `kMandarin`/`kHanyuPinyin` 为主；`mozillazg/pinyin-data`（MIT）、`hotoo/pinyin`（MIT）可补充多音/拼音，但需固定版本并核对来源。多音字、姓氏特殊读音、姓名读音属于领域规则，需签署。
- **简繁/异体**：OpenCC 1.4.2（Apache-2.0）为工具首选；Unihan variants 作辅助；姓名/姓氏（于/於、余/餘、钟/鍾/鐘、叶/葉、肖/蕭等）必须建例外表并人工校核。
- **字义/释义**：
  - 没有发现可自由改写的现代汉语（简体）商用开放词典。台湾教育部辞典为 **CC BY-ND 3.0 TW**（可商用但**不得改作**，繁体语境）；CC-CEDICT 为 **CC BY-SA 4.0**（英文释义）；Wiktionary/Kaikki 为 **CC BY-SA 4.0 + GFDL**（社区质量参差）；Kaikki 中文提取仍在 work in progress。
  - **起名字义/寓意不应直接取自任何开放词典**：词典义、姓名寓意、适用性别/音律/字形等属于编辑内容，需自建 `name_meaning` 并由领域签署；如引用词典释义，优先采购可修改授权的现代辞书，或原样展示 MOE（注明来源、不改作），避免 SA/ND 污染核心专有数据库。
  - `chinese-xinhua` 抓取来源、明确无商业目的，**不推荐**；不得抓取汉典/起名网站/新华字典。

### 1.5 五行与姓名频率/重名率

- **五行/五格/三才/81 数理/生肖/音律/吉凶寓意**：没有权威、许可清晰的开放数据集；属于流派规则与编辑内容。建议按 `method`（字义/字形/字音/笔画/字典）+ `school` + `ruleVersion` 建模，由领域负责人签署；“笔画五行”常见按数理尾数（1/2 木、3/4 火、5/6 土、7/8 金、9/0 水）计算，但不同流派有差异，必须以选定规则与康熙笔画口径为准，不得宣称唯一正确。
- **可选种子**：`shunshi-ai` 的五行标注（MIT）覆盖约 60%，README 明言各派分歧、约 40% 生僻字无标注；只可作尽调/参考，不能当权威或补齐缺失值。
- **姓名用字频率、重名率**：
  - `ChineseNames`（R 包）：CC BY-NC-SA + GPL-3，明确仅非商业用途；不可嵌入商业产品。
  - `wainshine/Chinese-Names-Corpus`：Apache-2.0，语料/多词典汇总（约 120 万常见人名等），非官方频率统计、来源与偏差未审计；只能作估算/对照并显著标注，不可宣称官方重名率。
  - 公安部/国家统计局等官方查询与报告：没有可批量下载、可再分发的开放许可；不得抓取/自动化查询。需要该能力时采购/合作或使用自有合规数据。

## 2. 典籍与历法数据源

### 2.1 典籍原文（诗经/楚辞/唐诗/宋词）

**首选候选：`chinese-poetry/chinese-poetry`（MIT，Copyright 2016 JackeyGao）**

- 实测（2026-12-31，仓库最新提交 `b8594f81`）：**诗经 305、楚辞 65、唐诗 57,607、宋诗 254,248、宋词 21,050**；另有论语、四书五经、蒙学、五代诗词、纳兰性德、御定全唐詩等。**`楚辞/chuci.json` 确实存在**（README 数据集清单未列）；宋诗在 `全唐诗/poet.song.*.json`。
- 许可：MIT，可商用/修改/再分发/再许可/出售；须保留版权与许可声明；无担保。建议固定 commit 并在数据来源页署名。
- **重要限制**：README 明言“数据来源于互联网”“采集没有记录过程”；没有逐条底本/版本/校勘记；实测发现明显 OCR/形近讹字（如“兔罝”作“免罝”、“肆于时夏”作“四于时夏”、“绿衣黄里”作“绿衣黄裹”）；核心四类抽样无现代注释/译文，但全库部分子集含 notes，需逐子集审查。**MIT 只是仓库方声明，不能自动治愈互联网采集的第三方权利瑕疵；商用前建议法务确认。**
- 需求字段：源只提供作品/作者/篇章/原文等；`出处/版权状态` 由平台补录（仓库路径 + commit + 传世底本 + 卷次；原文公版/整理数据 MIT/现代释义平台自著）；`释义` 自著并单独确权，不使用现代版权注释。

**备选**：中文维基文库（CC BY-SA 4.0 + GFDL；可商用但须署名/相同方式共享；版本多、需逐页区分注释/译文）；CText 需机构订阅，首页拒绝自动化抓取，不批量抓取；Kanripo 许可版本（CC BY-SA 或 CC BY-NC-SA）冲突未核；Project Gutenberg 中文覆盖有限，未作为主源。

### 2.2 农历、节气与黄历

- **lunar-go v1.4.9（MIT，已用）**：计算引擎；但其 `ShouXingUtil` 明确标注“寿星天文历工具”，与 lunar-python/lunar-javascript/tyme 及 sxtwl 属同一寿星谱系，**不是独立校验源**。其宜忌数据作者在 lunar-swift issue #10 中答复来自 `tools.2345.com/rili.htm`，并称不确定哪些需要再授权；**MIT 只覆盖代码，不证明宜忌数据已清权**。
- **HKO 公历农历对照表/API**：官方基准，年表 1901–2100；API 仅 2023-01-01 至当前年+2（2026 年即 2028-12-31）；DATA.GOV.HK 条款可商用、须署名、承认政府 IP、弥偿、as-is；官方提示远期月相/节气误差可达数分钟、临界日期可能差一日（2057-09-28、2089-09-04、2097-08-07；2021 冬至、2051 春分、2083 立春、2084 春分）。**HKO 官网页面的年历/24 节气材料不在该开放数据集中，商用须事先取得 HKO 书面授权**；不能与 data.gov.hk 开放数据混同。
- **sxtwl_cpp / sxtwl（BSD-3-Clause）**：寿星天文历的 C++ 实现，PyPI 2.0.7，可作第二实现；与 lunar-go 同源寿星，只能发现编码/实现差异，不能独立验证寿星算法误差；上游 `sxwnl/sxwnl` 的版权说明限制“不得随意修改天文算法与古历数据/算法”，且非 OSI 许可，**建议法务确认 BSD/MIT 再许可效力**。
- **GB/T 33661-2017《农历的编算和颁行》**（紫金山天文台主要起草；2017-05-12 发布、2017-09-01 实施）可作为规则依据参考；标准文本/《中国天文年历》需按出版/采购条款取得；标准本身不提供宜忌数据。
- **JPL Horizons**：可作内部天文抽检（太阳视位置等），但使用条款未明确、不能当作已获商用/再分发授权；需自行定气/时区/ΔT，非农历成品。
- **黄历宜忌/冲煞/神煞/彭祖百忌/二十八宿/十二值神等**：没有开放权威数据，也无国家标准直接规定；sxtwl 不含宜忌；`lunar-go` 的宜忌来源存疑；`cnlunar` 许可为自定义 MITNC-1.0 与 README GPL3.0 表述冲突、作者自述不完整；**只能作规则对照/研究，不直接进入正式产品**。可行路径：以公版《钦定协纪辨方书》等为规则来源，自建规则引擎（每条规则记录卷次/原文/实现/审核人），由领域负责人签署；或采购正规黄历/通书数据授权。

**推荐组合**：正式农历日期以 HKO（1901–2100）为官方基准、lunar-go 计算；HKO 全量对账 + 临界日提示；sxtwl 仅编码级第二实现；节气/黄历规则由领域签署；HKO 节气/年历未授权前仅内部参考；JPL 仅内部抽检。

## 3. 占星星历与地理时区

### 3.1 星历与计算库

| 候选 | 许可/价格（2026-12-31 核验） | 适用性 / 关键结论 |
|---|---|---|
| **Swiss Ephemeris 3.02.00**（C 库 + 数据） | **双许可**：AGPL v3 或 Professional License；Professional **CHF 700 / 6 年 / 无限项目**；须在分发软件或启用公共服务前选择；AGPL 要求整个项目 AGPL/兼容；当前基于 JPL DE441，压缩数据覆盖约 13002 BCE–17000 CE；无官方 Go 绑定 | **商业闭源首选**；用官方 C 库或官方绑定；数据文件按组成部分对待（未发现独立数据许可；AGPL 对数据/网络服务适用需法务确认） |
| **pyswisseph3**（官方 Python 封装） | 官方称与 Swiss 同双许可；3.2.1（2026-12-18）；内嵌 SE 3.02.00；1200–2400 年数据内置 | 可随 Professional 授权使用；Go 后端可通过 Python sidecar 调用；新发布、Alpha 标记，需评估运维 |
| **astrorigin/pyswisseph** | 封装自身 **AGPL-3.0**，未提供 Professional 选项；版本落后 | **闭源不要使用**；购买 Swiss Professional 不当然解除该封装 AGPL |
| **flatlib** | 代码 MIT，但依赖 Swiss；FAQ 要求遵守 Swiss 许可；已 deprecated | 不推荐；不能误以为“MIT 就够了” |
| **Kerykeion 7 + LibEphemeris** | 双许可：AGPL 或商业协议；商业授权含 libephemeris；价格需询价 | 商业备选（Python/Rust 生态），先询价并确认范围；不能假定比 CHF 700 便宜 |
| **Ephemera**（新项目） | MIT；2026-10-10 创建；宣称 22 宫位/42 ayanamsa/DE440 精度 | 零许可费 PoC/备选；项目极新、维护者自述精度与数据来源，未独立审计；不作 R2 唯一底座 |
| **Astronomy Engine** | MIT；约 ±1′ 精度；无占星宫位/相位层 | 仅低精度兜底/校验；不足以做高精度星盘 |
| **JPL DE440/DE441 + Astropy/Skyfield/jplephem** | JPL 数据按美国政府作品/公有领域处理（需法务确认；JPL 导出页本次超时）；Astropy BSD-3、Skyfield/jplephem MIT；无 AGPL | 法律链路可商用，但宫位/交点/相位/视位置需自研；估算 4–8+ 人周；**不建议替代 CHF 700 作为商业闭源首发**，可作独立验证/长期自主备选 |
| **JPL Horizons** | 仅离线验证；API Fair Use，不应嵌入网页或作 SLA 依赖；许可/再分发未明确 | 独立天文抽检；不直接作占星数据层 |

**推荐栈（待签）**：商业闭源首发采用 **Swiss Ephemeris 3.02.00 Professional**（CHF 700/6 年），通过官方 C 库（cgo/服务封装）或官方 `pyswisseph3` sidecar 集成；以 **JPL DE440/DE441 + Skyfield/Astropy** 做独立位置验证；避免 `astrorigin/pyswisseph`、flatlib、AGPL 代码。若预算为零且能接受 4–8+ 人周，JPL+Skyfield/Astropy+自研或 Ephemera MIT 是备选，但需 PoC 与领域验收。**未签合同前不集成、不分发、不启用公共服务。**

**默认配置（领域签署，工程不默认）**：回归黄道、地心视位置、宫位制（建议候选 Placidus；Whole Sign 等可选）、True/Mean Node 明确选一、相位集合与按相位/发光体分档 Orb、高纬/极区策略（Placidus/Koch 极区不可算；Swiss 会切 Porphyry 并返回 ERR；不得静默切换后仍称 Placidus）、topocentric 是否支持、真太阳时是否启用。所有配置带版本并随盘保存。

**验证建议（内部建议，非行业标准）**：1800–2200 年主要范围行星/月球黄经与独立源同口径比较（如 ≤1″；宣称角秒级则更严）；交点 True/Mean 分开验；非极区宫位 cusp 与独立实现一致（如 ≤1′ 或按产品宣称）；极区 fallback 行为；中国 1986–1991 DST、新疆 +6；星座/宫位 cusp 附近、逆行站、闰日、1949 前；记录星历/规则/tzdb 版本；与 Horizons 的框架差异（约 53 mas）应作为已知项管理；每次升级重跑 golden fixtures。

### 3.2 地理与时区（OPEN-08）

- **R2 首发建议**：手工地点/坐标 + IANA tzdb 2026f；GeoNames 作为可选搜索/坐标初值层（CC BY 4.0，署名、as-is、API 限额 10k/day、1k/hour；部分字段另有上游许可）；OSM 首期不引入（ODbL 衍生数据库 share-alike，公共 Nominatim 禁止自动补全/重负载）；**中国非官方行政区划/坐标数据不进入商业默认链路**：modood 无坐标且停更，AreaCity 代码 MIT 但上游（国家地名信息库/高德/腾讯）许可不明，国家地名信息库版权声明限制商业原版原式转载，DataV/高德地图数据仅供学习交流；需要时走授权采购/官方标准地图并做审图合规。
- **历史时区**：tzdb 对现代出生时间足够，含中国 1986–1991 全国 DST、上海历史 DST、Asia/Urumqi +6；但 1970 前（尤其 1949 前中国）不具备权威历史时区能力，不能保证覆盖所有县市/地方时。必须允许用户人工覆盖实际 UTC 偏移并记录来源/置信度；新疆时间（北京时间 vs 乌鲁木齐时间）必须显式选择，不得按经纬度自动判定；不同时区历史 DST 需人工核验。
- **出生地记录字段建议**：地名、WGS84 经纬度与精度、坐标来源、IANA tzid、实际 UTC 偏移/DST、歧义标记、历史时区备注/人工覆盖、时间精度、tzdb/星历/配置版本。不要混入 GCJ-02/BD-09。
- **IANA 局限**（官方 Theory）：1970 年前数据不完整、数据库非权威且可能有误；`backzone` 可靠性更低；未来预测可能失效；时区边界可拆分。保留人工覆盖与版本更新。

## 4. 仍需采购 / 领域签署 / 法务确认

> 按用户 2026-12-31 的“只用开源/免费”约束，**本轮不采用付费采购路径**；下表“采购”行仅作为若未来改变约束的对照。免费方案当前需要的是：领域规则/质量签署、法务确认许可义务、以及免费源的来源/版本核验。

| 类别 | 具体事项 |
|---|---|
| 采购（本轮不采用，仅对照） | Swiss Ephemeris Professional License、可修改的现代汉语/辞书数据授权、权威康熙字典数据、商业黄历/通书数据、精校古籍库、中国地名/地图数据授权——**按用户只用开源/免费约束，本轮不采购**。 |
| 领域签署 | 康熙笔画口径/底本与简体-繁体查表规则、五格计算规则；五行/字义/姓名学规则与寓意；八字/占星默认配置与高纬策略；农历/节气/黄历宜忌/冲煞/神煞规则；典籍底本、异文取舍与释义；姓名用字/读音。 |
| 法务确认 | APL/LGPL 对数据库/离线包/SaaS 的适用；CC BY-SA/ND 的隔离与共享义务；`chinese-poetry` 互联网采集的 MIT 范围；HKO 年历/节气的书面授权；JPL 数据/public domain 与 Horizons 条款；GeoNames 字段级上游许可；OSM/ODbL 与 Nominatim 政策；中国地图/行政区划数据许可；`lunar-go` 寿星算法与 2345 宜忌数据再授权；AgPL/Professional 合同条款；名字/五行类数据采购的隐私合规。 |
| 数据质量 | 康熙派生/对照抽样；典籍 OCR/异文校勘；GeoNames 中文别名/坐标质量；chinese-poetry 全子集现代注释排查；真实数据导入前专项校验与双人审核。 |

## 5. 建议落地顺序（在签署之后；当前不导入）

1. **先签免费来源与规则（不采购）**：OPEN-06/07/08、OPEN-01/03/05、OPEN-04 与 D-03/D-04 的**开源/免费许可义务、来源版本与领域口径**；把本调研 §0.1 的免费候选写入正式来源登记与证据包；付费候选不进入本轮。
2. **固定版本**：Unicode 18.0.0、OpenCC 1.4.2、`shunshi-kangxi-core` 0.1.1、`donma/LunarData`（1970–2100）、`sinonym` 数据文件、`chinese-poetry` commit、HKO 开放农历表、IANA 2026f、JPL/Ephemera 星历数据版本；记录文件 SHA-256 与许可全文；建立 NOTICE/数据来源页；保存 HKO 开放数据条款快照。
3. **小批量 PoC/对照**（不发布、不进入正式库）：`shunshi-kangxi-core` vs Unihan `kRSUnicode`/`breezyreeds`/`w2xg2022` 抽样；`LunarData` vs lunar-go/sxtwl 与 HKO 农历表对账；`sinonym`/`Chinese-Names-Corpus` 频率口径核对；`chinese-poetry` 校勘样本；MOE/Wiktionary/CC-CEDICT 许可/质量样本；星历免费路线与 JPL 验证样本。
4. **领域验收**：按黄金样例（普通/边界/特殊/历史跨时区）与专项抽检（笔画/五行/历法/星历）签署；确立“可发布/需标争议/不可用”清单。
5. **正式导入**：只对已授权且经校验的数据导入；按批次、审核、发布、回滚流程；计算记录绑定数据/规则/参数版本；R2 引擎消费发布版本；无签不导入、不写默认。

## 6. 未核验与限制

- **未核验**：USNO（DNS 失败）、JPL 官方导出页/Horizons 许可（超时/条款未明）、OSM 实时版权页（超时；ODbL 全文与 Nominatim 政策可读）、CText 具体条款（自动化被拦截）、Kerykeion 报价、Ephemera 精度与上游数据、Swiss 合同 PDF 全文、HKO 年历书面授权、部分仓库上游数据来源（breezyreeds/samsonhoi/shunshi-ai/Make Me a Hanzi 数据最终来源）等。
- **免费方案新增待核**：`shunshi-kangxi-core` 0.1.1 的数据底本/现代释义来源、五行覆盖率与校勘；`donma/LunarData` 的规则底本、AI 生成数据准确性、1970–2100 范围与许可（MIT）；`sinonym` 中 ORCID 派生数据的许可/再分发条款与样本偏差；`Chinese-Names-Corpus` 数据来源/频率口径；MOE 辞典 BY-ND 下“格式转换/展示/简体转换”的具体边界；Wiktionary/Kaikki BY-SA 对数据库/产品的影响；HKO 开放农历表与 LunarData 的逐日对账结果。以上需法务/数据/领域签署。
- **未做**：未下载整包逐条比对（除 chinese-poetry 计数、Unicode/部分仓库元数据）；未执行真实数据导入；未对五行/姓名学/星历精度做领域实测；未获得任何授权或报价。所有“首选/备选”均为待签建议。
- **与基线/验收的关系**：本调研不改变任何正式决策、不解除 G1、不启动 R2；将“可采购/可核验候选”补充到 [数据源与技术决策基线](r1-data-technology-decision-baseline.md) 的待签来源建议中；正式来源登记、授权证据与导入仍需责任人按 [数据授权证据清单](r1-data-license-checklist.md) 签署后执行。

## 7. 主要核验入口（节选）

- Unicode：[UCD 18.0.0 ReadMe](https://www.unicode.org/Public/18.0.0/ucd/ReadMe.txt)、[License v3](https://www.unicode.org/license.txt)、[UAX #38](https://www.unicode.org/reports/tr38/)
- 康熙：<https://github.com/breezyreeds/kangxi-strokecount>、<https://github.com/w2xg2022/kangxizidian>、<https://github.com/shunshi-ai/kangxi-mcp>
- Make Me a Hanzi：<https://github.com/skishore/makemeahanzi>、<https://github.com/chanind/hanzi-writer-data>
- CNS11643：<https://data.gov.tw/dataset/5961>；OpenCC：<https://github.com/BYVoid/OpenCC>
- 典籍：<https://github.com/chinese-poetry/chinese-poetry>、<https://zh.wikisource.org/>、<https://ctext.org/>
- 历法：<https://www.hko.gov.hk/en/gts/time/conversion.htm>、<https://data.gov.hk/en-data/dataset/hk-hko-rss-gregorian-lunar-calendar-conversion-table>、<https://github.com/6tail/lunar-go>、<https://github.com/yuangu/sxtwl_cpp>、<https://github.com/sxwnl/sxwnl>
- 星历：<https://www.astro.com/swisseph/swephinfo_e.htm>、<https://www.astro.com/swisseph/swephprice_e.htm>、<https://www.astro.com/swisseph/bindings/>、<https://pypi.org/project/pyswisseph3/>、<https://github.com/intellecat/ephemera>、<https://github.com/cosinekitty/astronomy>、<https://github.com/astropy/astropy>、<https://rhodesmill.org/skyfield/>、<https://ssd-api.jpl.nasa.gov/>
- 地理/时区：<https://www.geonames.org/export/>、<https://www.iana.org/time-zones>、<https://data.iana.org/time-zones/theory.html>、<https://www.openstreetmap.org/copyright>、<https://operations.osmfoundation.org/policies/nominatim/>

**一句话**：以 **Unicode/Unihan + 开放康熙笔画派生/对照 + 自建领域规则 + chinese-poetry + HKO + Swiss Ephemeris Professional（或 JPL 开源备选）+ 手工地点/IANA** 作为可执行的候选组合；**权威康熙版本、五格/五行/姓名学规则、黄历宜忌、姓名频率、可改写简体中文释义** 没有可靠的免费商用替代，必须采购、专家校核或领域签署。**本轮不导入任何数据。**
