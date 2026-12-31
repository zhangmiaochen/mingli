# 基础数据与算法来源登记

| 数据/算法 | 版本 | 用途 | 授权/来源 | 当前状态 |
|---|---|---|---|---|
| Go `time/tzdata` | 随 Go 1.26.12 | IANA 时区、历史规则、夏令时 | Go 标准库 BSD 许可；内嵌 IANA 数据库 | 已在 Web API 与桌面历法底座使用 |
| lunar-go | `v1.4.9` | 公历/农历互转、闰月、干支、节气 | MIT，https://github.com/6tail/lunar-go | 根模块与桌面模块均锁定该版本，经 `go.sum` 校验并随历法结果输出来源版本 |
| 汉字、字典、康熙笔画、读音、频率、姓名用字数据 | 未确定 | 起名、姓名分析 | OPEN-06，待授权确认 | 数据集 `hanzi` / `dictionary` 已建为空 schema；后台来源登记、导入、审核、回滚与导出管线可用；**未导入真实记录**，不得用无出处数据填充 |
| 历法、天文、占星基础资料 | 未确定 | 历法配置、占星本命盘、推运等 | OPEN-04/OPEN-05，待授权与技术验证 | 数据集 `calendar` / `astronomy` / `astrology` 已建为空 schema；**未导入真实记录**；R2 前完成来源、版本与授权确认 |
| 诗经、楚辞、唐诗宋词等典籍与知识资料 | 未确定 | 诗词典故、文化解释、知识检索 | OPEN-07，待授权确认 | 数据集 `classics` / `knowledge` 已建为空 schema；**未导入真实记录** |
| 出生地/经纬度数据 | 未确定 | 地点检索与坐标来源 | OPEN-08，待授权确认 | 本轮仅允许用户录入坐标/地点，不伪造地点库 |

## R1 数据准入与来源登记的实现状态

- 后台“基础资料 → 数据来源”可登记 `code/name/kind/publisher/licenseName/licenseUrl/authorizationStatus/sourceVersion/notes`。`authorizationStatus` 分为 `pending`、`authorized`、`restricted`。
- 资料记录必须引用一个已登记来源；草稿、导入和提交审核允许来源为 `pending/restricted`，但**审核通过前来源必须为 `authorized`**，否则后端拒绝（`source_not_authorized`）。
- 迁移只预置七个**空**数据集与字段 schema（`hanzi`、`dictionary`、`calendar`、`astronomy`、`astrology`、`classics`、`knowledge`），不预置任何来源、汉字、典籍、频率、重名率或占星解释。R1 自动化测试中的“明/地/甲”和来源均为明确标注的合成夹具，仅用于验证版本、审核、导入与回滚机制，不是生产资料。
- 导入 CSV/XLSX/JSON 前必须预览；关键资料记录来源、修改人、版本、审核状态，批次可按规则回滚且不覆盖后续批次或历史版本。授权证据与数据版本由管理员在来源/批次记录中维护。
- 真实资料的导入必须先完成上述来源与授权登记，并取得相应产品/法务确认。未关闭的 OPEN-04/05/06/07/08 不允许用抓取、复制受版权保护字典或编造频率的方式“补齐”验收数据。

## 候选来源调研（未登记、未导入）

2026-12-31 对汉字/笔画/字典/典籍/历法/星历/地理候选的调研、许可核验与推荐组合见 [数据源落地调研与推荐组合](r1-data-source-research.md)。这些是待签候选，不是已登记或已授权来源；在来源/授权证据与领域签署完成前，不导入、不发布。当前已登记使用的来源见上表与 [数据授权证据清单](r1-data-license-checklist.md)。
