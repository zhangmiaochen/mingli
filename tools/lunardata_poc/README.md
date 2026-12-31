# LunarData ↔ R1 历法对照 PoC（OPEN-03）

只用于 **OPEN-03（每日黄历）数据源技术验证**；不导入 R1 数据中心、不发布黄历结果、不作为 R2 规则实现。

## 来源与许可

- 数据：<https://github.com/donma/LunarData>（MIT，Copyright (c) 2026 當麻實驗室），本文核对 commit `100c604f237eaea1a307ba4b7244af6a3a7a6fa0`。
- 许可全文与哈希、各月 JSON SHA-256 见 [OPEN-03 验证报告](../../docs/r1-open03-lunardata-poc.md)。
- 黄历宜忌、神煞、冲煞、值日等没有统一国标；本 PoC 只校核农历日期、年/月/日干支与节气日期，不验证宜忌内容。

## 准备数据（不提交仓库）

```powershell
New-Item -ItemType Directory -Force .work/lunardata/2025, .work/lunardata/2026 | Out-Null
foreach ($year in 2025, 2026) {
  foreach ($month in 1..12) {
    $mm = '{0:d2}' -f $month
    curl.exe -4 -sSL --retry 3 --max-time 90 `
      "https://raw.githubusercontent.com/donma/LunarData/main/$year/$mm.json" `
      -o ".work/lunardata/$year/$mm.json"
  }
}
```

请检查每个 JSON 可解析且 `totalDays` 与 `days` 长度一致；网络中断可能产生截断文件。

## 运行

```powershell
go run ./tools/lunardata_poc -year 2026
go run ./tools/lunardata_poc -year 2025
```

工具以每日 `12:00 Asia/Shanghai` 调用 `pkg/core/calendar.Convert`，比较：

- `lunar` 年月日与闰月；
- 年、月、日干支；
- `calendar.SolarTerms(year)` 的 24 节气当地日期与 provider `solarTerm.startDate` 日期。

同时报告 provider 活动节气元数据与自身日期不一致的天数。2025 年用于覆盖闰六月（29 天）。

## 已知边界

- provider 只有节气日期，没有节气时刻；PoC 不能验证节气交接时刻精度。
- R1 历法的月干支按日切换，非按节气交接时刻切换；R2 八字/黄历若采用“交节时刻换月”，需领域规则与独立实现，不能直接照搬该字段。
- 宜忌/神煞/三派择日属于领域规则与内容审核，不在本工具范围。
