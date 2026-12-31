# R1 读取延迟与核心计算性能基线（D-09 测量方法工装）

- 日期：2026-12-31
- 分支：`feature/r1-data-foundation`
- 对照代码：`c3aa964`（本次未改产品代码；新增测量脚本、测试、benchmark、结果 JSON 与本文）
- 状态：**D-09“先建立测量方法”的工程工装与本地基线快照；不是 SLO，不是 RPO/RTO，不是生产能力或部署规格承诺。D-09 仍待签，R1/G1 状态不变，R2 未启动。**
- 关联：[R1 验收追踪](r1-acceptance.md)、[R1 进展](r1-progress.md)、[G1 决策准备包](r1-g1-decision-pack.md)、[数据源与技术决策基线（待签建议稿）](r1-data-technology-decision-baseline.md)

## 1. 目的与边界

D-09 要求“先建立测量口径”，并明确“不得把未测数值宣传为承诺”。本工装只回答两个工程问题：

1. 在本机 Docker Compose + PostgreSQL 17 栈上，固定的只读 HTTP 场景延迟与错误率如何，能否被重复测量；
2. 历法核心与既有样例计算在固定 benchmark 下的大致单次成本与分配，作为后续优化和回归比较的基线。

它**不**做以下事情：不设置或暗示 p95/p99 目标、SLO、RPO/RTO、可用性指标；不把本地 loopback 结果当作生产容量；不覆盖并发、写负载、批量导入、静态资源、浏览器渲染、资源占用、多实例或真实数据规模；不改变任何决策状态、G1 条件或 R2 范围。D-09 的数值目标、部署规格与恢复目标仍由产品/技术/运维责任人签署。

## 2. 新增与修改的工装

| 文件 | 作用 |
|---|---|
| `scripts/perf_baseline.py` | 仅用 Python 标准库的 HTTP 读取延迟采样器：11 个固定只读 GET 场景，管理员登录一次，keep-alive 复用连接，输出 Markdown 与 `mingli-perf-baseline-v1` JSON；凭据只从 CLI/环境变量读取且不写入输出；网络/非 200 记为错误样本且不静默重试；有场景错误退出 1，登录/参数/凭据问题退出 2 |
| `scripts/tests/test_perf_baseline.py` | 11 个单元测试：R-7 分位、样本汇总与错误率、默认场景与 Markdown、以及用本地回环 stub 服务器验证登录 Set-Cookie、受保护端点携带 Cookie、keep-alive 连接复用、未登录 401 计错、登录失败不泄露口令 |
| `pkg/core/calendar/benchmark_test.go` | 4 个 Go benchmark：精确公历转换、未知时间、农历闰月、全年节气，均 `b.ReportAllocs()` |
| `docs/r1-performance-baseline.json` | 本次本地运行的结构化结果；由脚本生成，不含账号/口令 |
| `.github/workflows/ci.yml` | `compose-smoke` 作业在 `setup-python` 后增加 `python -m unittest discover -s scripts/tests -p "test_*.py"`；仅本地执行过；GitHub Actions 已首次远端运行但整体失败（见进展第四十一批），本步骤尚无远端通过证据 |
| `README.md` | 补充性能工装、benchmark 与本文链接 |

既有 `scripts/perf-smoke.ps1`（单路径、无认证、p50/p95）与 `pkg/core/samplecalc/benchmark_test.go` 保留；本工装是其上的多场景只读基线，不替代已确认的 SLO。

## 3. HTTP 测量环境与方法

### 3.1 环境

| 项 | 本次值 |
|---|---|
| 主机 | Windows 11（`Windows-11-10.0.22631-SP0`），AMD Ryzen 7 6800H（16 逻辑处理器） |
| Python | 3.12.14（标准库） |
| Go | 1.26.12 windows/amd64（benchmark） |
| 服务栈 | WSL2 Ubuntu 中的 Docker Compose；API/Worker 镜像 `mingli-local/api:local`、Web `mingli-local/web:local`、Admin `mingli-local/admin:local`，PostgreSQL `postgres:17-alpine` |
| 代码版本 | 产品代码 `c3aa964`；本次只新增测量工装与文档 |
| 数据状态 | 本地 compose 冒烟后的合成夹具与系统记录（如管理员、审计、规则基线），非真实授权数据、非生产规模 |
| 请求方式 | 单客户端顺序请求，HTTP/1.1 keep-alive 复用一条连接；仅在连接失败/关闭后重连；不重试 |

### 3.2 场景

| 场景 | 路径 | 认证 |
|---|---|---|
| `healthz` | `/healthz` | 否 |
| `readyz` | `/readyz` | 否 |
| `admin_overview` | `/api/v1/admin/overview` | 是 |
| `admin_audit_logs` | `/api/v1/admin/audit-logs?limit=50&offset=0` | 是 |
| `admin_audit_logs_filtered` | `/api/v1/admin/audit-logs?limit=50&offset=0&action=rule.&resourceType=rule_version&result=success` | 是 |
| `admin_rules_list` | `/api/v1/admin/rules?limit=20&offset=0` | 是 |
| `admin_validation_runs` | `/api/v1/admin/rules/validations/runs?limit=20&offset=0` | 是 |
| `admin_data_records` | `/api/v1/admin/data/records?dataset=hanzi&limit=20&offset=0` | 是 |
| `admin_datasets` | `/api/v1/admin/data/datasets` | 是 |
| `admin_imports` | `/api/v1/admin/data/imports?limit=20&offset=0` | 是 |
| `admin_users` | `/api/v1/admin/users?limit=20&offset=0` | 是 |

全部为只读 GET；唯一写入是登录产生的 `identity.login_succeeded` 审计记录。

### 3.3 方法

- 先以 `POST /api/v1/admin/auth/login` 建立管理员会话，登录耗时单独记录（含 bcrypt），**不计入**场景样本；之后仅发 GET。
- 每个场景先预热 5 次，再记录 50 个样本；任一次 HTTP 状态不是 200 或发生网络/超时错误即计为错误样本，不静默重试。
- 分位数采用有序样本线性插值（R-7）；p99 在 N=50 下仅为指示值。
- 凭据只从 `--email/--password` 或 `MINGLI_PERF_EMAIL/MINGLI_PERF_PASSWORD` 获取，不写入 Markdown/JSON。JSON 只记录认证方式、场景、样本统计与限制。
- 输出 JSON schema 为 `mingli-perf-baseline-v1`；报告含 `environment`、`loginMs`、`scenarios`、`limitations`。

复现命令（示例；不要提交真实口令）：

```powershell
$env:MINGLI_PERF_BASE_URL = 'http://127.0.0.1:18081'
$env:MINGLI_PERF_EMAIL = '<admin email>'
$env:MINGLI_PERF_PASSWORD = '<admin password>'
python scripts/perf_baseline.py --label local-docker-postgres17 --count 50 --warmup 5 --json-out docs/r1-performance-baseline.json
Remove-Item Env:MINGLI_PERF_PASSWORD -ErrorAction SilentlyContinue
```

运行前需已启动完整 Docker Compose 栈（API 端口示例为 `18081`）；本地冒烟使用的环境文件与口令不进入版本库。

## 4. 本次 HTTP 读取延迟结果

本次运行：`2026-12-31T04:39:04Z`，`local-docker-postgres17`，每场景 50 样本 + 5 预热，11 个场景，全部 0 错误。原始值见 [r1-performance-baseline.json](r1-performance-baseline.json)。

| 场景 | 认证 | N | 错误 | 错误率 | p50 ms | p95 ms | p99 ms | max ms | 平均 ms | 平均响应字节 |
|---|---|---|---|---|---|---|---|---|---|---|
| healthz | 否 | 50 | 0 | 0.0% | 0.573 | 0.780 | 0.857 | 0.871 | 0.596 | 15 |
| readyz | 否 | 50 | 0 | 0.0% | 0.759 | 1.145 | 1.324 | 1.456 | 0.798 | 18 |
| admin_overview | 是 | 50 | 0 | 0.0% | 2.814 | 3.426 | 3.592 | 3.685 | 2.905 | 2,947 |
| admin_audit_logs | 是 | 50 | 0 | 0.0% | 1.960 | 2.630 | 2.988 | 3.194 | 2.074 | 4,540 |
| admin_audit_logs_filtered | 是 | 50 | 0 | 0.0% | 1.796 | 2.308 | 2.496 | 2.577 | 1.877 | 841 |
| admin_rules_list | 是 | 50 | 0 | 0.0% | 2.031 | 2.749 | 3.116 | 3.255 | 2.157 | 2,345 |
| admin_validation_runs | 是 | 50 | 0 | 0.0% | 1.893 | 2.486 | 2.650 | 2.746 | 1.973 | 22 |
| admin_data_records | 是 | 50 | 0 | 0.0% | 2.628 | 3.485 | 3.579 | 3.643 | 2.735 | 22 |
| admin_datasets | 是 | 50 | 0 | 0.0% | 2.464 | 3.927 | 4.327 | 4.587 | 2.647 | 14,198 |
| admin_imports | 是 | 50 | 0 | 0.0% | 1.961 | 2.671 | 3.176 | 3.241 | 2.056 | 22 |
| admin_users | 是 | 50 | 0 | 0.0% | 2.800 | 3.577 | 3.764 | 3.889 | 2.883 | 671 |

- 管理员登录（单次、未计入样本）：**19.012 ms**。
- 本次 p95 范围 0.780–3.927 ms，p99 范围 0.857–4.327 ms，全部场景 0 错误。
- 这些数字只描述该主机、该容器栈、该数据量、单客户端顺序 keep-alive 的一次测量；不能外推为生产延迟、并发容量或可用性承诺，也不能据此宣称满足或未满足尚未签署的 D-09 目标。

## 5. 核心计算 microbenchmark

环境：Go 1.26.12，windows/amd64，AMD Ryzen 7 6800H；运行命令：

```powershell
go test --% -bench=. -benchmem -run=^$ ./pkg/core/calendar ./pkg/core/samplecalc
```

| 包 / Benchmark | ns/op | B/op | allocs/op | 说明 |
|---|---|---|---|---|
| `calendar` / `BenchmarkConvertExactGregorian` | 46,618 | 20,367 | 283 | 精确公历时间转换（含农历、干支、快照） |
| `calendar` / `BenchmarkConvertUnknownTime` | 36,399 | 19,575 | 264 | 未知时间不生成 instant/时柱 |
| `calendar` / `BenchmarkConvertLeapLunar` | 66,734 | 28,948 | 486 | 农历闰月转换 |
| `calendar` / `BenchmarkSolarTermsYear` | 10,511 | 8,912 | 69 | 单年 24 节气 |
| `samplecalc` / `BenchmarkCompute`（既有） | 430.6 | 200 | 4 | R0 工程验证样例，非业务引擎 |

这是单次本地 microbenchmark 快照，用于后续同类环境下的回归比较；CPU、Go 版本、并发与负载都会影响结果。它不构成端到端延迟或 SLA 证据；`go test ./...` 默认不运行 benchmark。

## 6. 自动化、复现与验证

| 验证 | 命令／位置 | 结果 |
|---|---|---|
| Python 单测（11 个） | `python -m unittest discover -s scripts/tests -p "test_*.py"` | 本地通过（11 tests OK）；其中一个测试用回环 stub 服务器验证 Cookie、keep-alive 与 401 计错 |
| CI 接入 | `.github/workflows/ci.yml` 的 `compose-smoke`：`setup-python` 后 `Perf harness unit tests` | 已修改 YAML；本地执行过同一命令；GitHub Actions 已首次远端运行但整体失败（见进展第四十一批），本步骤尚无远端通过证据 |
| Go 格式/静态检查/测试 | `gofmt -l cmd internal pkg`、`go vet ./...`、`go test ./... -count=1` | 本轮收尾时执行，见 [R1 进展](r1-progress.md) 的对应批次记录 |
| 本地 HTTP 运行 | 上述复现命令 | `PERF_EXIT=0`；11 场景 0 错误；结果写入 JSON |
| 凭据检查 | 检查 JSON 字段与人工审阅 | JSON 无邮箱/口令/会话 Cookie；仅有认证方式说明 |

## 7. 仍待签署与未覆盖事项

以下仍属 D-09 / D-10 / OPEN-12 或后续阶段，不由本工装决定，也不因本轮测量而关闭：

1. **D-09 数值目标**：计算/非 AI 页面 API 的 p95/p99、数据库连接错误率、计算成功率、批量导入单独基准等初始目标仍待产品/技术/运维签署；本文件不填这些数值，更不把它们写成已达成。
2. **RPO/RTO 与备份演练**：需要目标环境恢复演练后测量，属 D-10（备份与保留）及 D-09 的恢复目标，当前未承诺数值。
3. **部署规格与容量**：CPU/内存、实例数、数据库规格、连接池、并发模型、限流阈值、缓存与静态资源、CDN/代理尚未定；本地结果不能作为容量规划依据。
4. **负载场景**：本工具仅顺序单客户端只读 GET，不含并发、写请求、批量导入、导出、登录/限流、AI（R3 且为可选层）、浏览器渲染、桌面端或移动网络。
5. **数据规模与质量**：当前为合成夹具/冒烟数据，7 个业务数据集无真实授权数据；真实数据导入后的查询与校验负载未测。
6. **指标口径**：p99 样本量、错误定义、超时/重试、分位算法、预热与统计窗口需在 D-09 签署时统一；本工具采用的处理已写在 §3，可调整。
7. **CI 远端**：GitHub Actions 首次运行失败后已修复，最新 run `52920516705`（commit `291ac26`）8 个作业全部成功（见 [R1 进展](r1-progress.md) 第四十四批）；本性能快照仍是本地执行，不以 CI 全绿替代 D-09 指标签署。

## 8. 结论

本轮交付的是 D-09 的**测量方法工装**与一次可复现的本地基线：11 个只读场景全部 0 错误，核心历法 benchmark 与既有样例 benchmark 可运行，Python 单测与 CI 步骤已接入。数值只用于工程回归比较；D-09 的正式指标、RPO/RTO、部署规格和验收阈值仍待签。**R1/G1 未通过，R2 未启动，目标保持 blocked。**
