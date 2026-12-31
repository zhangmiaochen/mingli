# 每日黄历模块（MVP）

- 状态：**功能预览**。只读、无数据库写入；黄历宜忌、神煞、冲煞、吉时等字段来自 **未领域审核** 的 `donma/LunarData` 2025–2026 参考数据，不等同 R2 业务验收，不改变 R1/G1/G2 状态。
- 入口：
  - API：`GET /api/v1/almanac/day?date=YYYY-MM-DD`（需用户登录；`Cache-Control: private, no-store`）。
  - Web：`#/almanac`（侧边导航“每日黄历”）。
- 响应：`date`、`available`、`status=reference-preview`、`schemaVersion`、`source`、`range`、`notice`、`calendarNotice`、`unavailableReason`、`calendar`（R1 历法结果）、`almanac`（范围内为参考字段，范围外为 `null`）。
- 数据：`data/almanac.json` 为生成文件，覆盖 **2025-01-01 至 2026-12-31 共 730 天**（含 2025 闰六月 29 天）；许可证原文见 [`data/LUNARDATA-LICENSE.txt`](data/LUNARDATA-LICENSE.txt)。
- 生成：数据或脚本变更后运行
  ```powershell
  python scripts/build_almanac_seed.py
  ```
  需要 `opencc-python-reimplemented`（可安装到 `.work/pylibs`）；脚本读取 `.work/lunardata/{2025,2026}/MM.json`，源文件哈希见 [`tools/lunardata_poc/MANIFEST.tsv`](../../../tools/lunardata_poc/MANIFEST.tsv)，上游固定 commit 为 `100c604f237eaea1a307ba4b7244af6a3a7a6fa0`。

## 当前实现

- 后端 `internal/modules/almanac`：嵌入 seed，启动时校验 schema、MIT 来源、日期连续且唯一、730 天、核心字段非空；`Day(date)` 只读查询。
- API 以 `Asia/Shanghai` 12:00 调用 R1 `calendar.Convert` 计算任意 1900–2100 日期；范围内合并黄历参考，范围外仍返回 R1 历法并给出 `available=false` 与 `unavailableReason`。日期格式、有效性和范围错误返回 `422 validation_failed`。
- 前端 `#/almanac`：默认今日；日期输入、前一日/后一日/今日；显示 R1 农历与年/月/日柱，以及值神/建除、冲煞、节气、纳音、宜忌、吉神/凶神、吉时/凶时、吉方、彭祖百忌、月相、星宿、胎神、季节、西座、幸运色/数字与日级参考；加载、错误重试与过期响应丢弃。
- 页面显著标注“参考数据 / 未经领域审核 / 不作择日建议”，并展示数据来源、范围、提交与转换方式；范围外明确提示只含 R1 历法。
- `scripts/build_almanac_seed.py` 从已验证的 LunarData 选取核心字段，经 OpenCC `t2s` 转为简体；修正上游 2025/2026 每年 1 月 1–4 日“下一节气”元数据错误（通过扫描实际节气切换日重算；2026 年末指向 2027-01-05 的范围外值保留）。

## 与 R1 历法的关系

- R1 `calendar.Convert` 的农历日期、年/月/日干支与 LunarData 在 730 天、每日 12:00 上已由 [OPEN-03 技术验证](../../../docs/r1-open03-lunardata-poc.md) 核对一致；本模块不修改 R1 历法。
- R1 `GanZhi.Month` 是**日期级**切换（不是交节瞬时）；黄历参考中的月柱也只是数据源按日给出的值。页面通过 `calendarNotice` 明确：**月柱不能直接用作 R2 八字月柱或择日依据**，交节时刻边界属于 OPEN-01。
- 黄历参考数据仅有节气日期与名称，不含交节时刻；吉时时辰边界也未经领域审核。

## 验证

- 后端：`go test ./internal/modules/almanac ./internal/api -run 'Almanac' -count=1`（服务覆盖 730 天、闰六月、代表日字段、简体、年界 nextDate 修正；API 覆盖登录、日期校验、范围内外、缓存头、1900/2100 边界）。
- 前端：`pnpm --filter @mingli/web typecheck && pnpm --filter @mingli/web test`（日期工具、组件交互、错误重试、过期响应、边界按钮、路由与导航）。
- 本地 `go vet ./...`、`go test ./...`、Web 生产构建；远端 CI 结果见 [R1 进展](../../../docs/r1-progress.md)。

## 已知限制与后续优化（记录，不阻塞 MVP）

1. **年份覆盖**：当前只有 2025–2026。扩展至 1970–2100 或 1900–2100 全量时，应改为按年加载/压缩 seed 或按年数据包，避免单文件无限增长，并补边界与体积预算；范围外当前仅展示 R1 历法。
2. **领域审核**：宜忌、吉神/凶神、冲煞、彭祖百忌、吉时/凶时、吉方、月相、幸运色/数字、日级参考均未经领域审核；需要审核、版本与发布流程后才能成为正式黄历数据。`todayLevelName` 等原始长文本暂按数据源照录。
3. **规则口径**：不提供择日/吉凶保证；无“适合某人”的个性化规则；不接入三派择日（数据源中的 `threeSchools` 尚未选取）、八字喜用或生肖冲合决策。
4. **交节与时辰边界**：上游只有节气日期；R1 月柱为日期级；OPEN-01 明确交节时刻、子时换日、真太阳时之前，不能将本页月柱/吉时用于 R2 八字或择日。吉时边界与时区（当前 R1 固定 Asia/Shanghai）也需规则确认。
5. **数据来源与同步**：seed 为生成文件；应增加 CI 校验 seed 与源数据/生成脚本一致、记录数据版本与哈希、失败可复现；上游每年 1 月 1–4 日的 nextDate 修正逻辑要有脚本回归测试。上游数据可能变更，需固定 commit 与许可证复核。
6. **来源与合规**：本数据不导入 R1 数据中心，不进入发布版本，不标记 `approved`；MIT 许可证已随数据保存。若未来正式发布，需完成 G1 数据来源/授权与领域责任人审核。
7. **浏览器 E2E**：目前有 API/服务与前端组件/工具测试；后续在 `compose-smoke` 增加真实浏览器打开 `#/almanac`、切换日期、范围外提示与来源链接的冒烟，并保存证据。
8. **可访问性与移动端**：已有语义标题、按钮 aria-label、状态/错误提示和响应式布局；后续补 axe 扫描、真实移动设备、键盘日期输入与屏幕阅读器检查；日期栏在极窄屏下的按钮顺序可再优化。
9. **性能**：seed 约 1.5 MB 嵌入进程内存；`/almanac/day` 每次仅返回一天。全量后需评估启动解压/解析耗时、内存与镜像体积；`private, no-store` 符合登录态接口，后续可评估只读缓存的隐私边界。
10. **国际化/文案**：当前仅简体中文；OpenCC 只做字形转换，不校对术语/异体字、不做拼音或白话翻译；若未来需要多语言需单独数据与审核。
11. **体验**：默认日期为浏览器本地今日；若今日超出参考数据范围，页面只显示 R1 历法并引导用户查看范围说明。后续可增加直接跳转到范围首尾、日期快捷选择、复制当天摘要与分享（需先评估隐私与内容合规）。
