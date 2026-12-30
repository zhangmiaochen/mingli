import crypto from "node:crypto";
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright-core";

// R1 desktop E2E supports two transports for the same UI checks:
// - headless-edge-bridge (default): headless Edge against the e2e-tagged Go
//   bridge, which serves the production bundle and a minimal Wails RPC.
// - real-window-webview2: attach over CDP to the embedded WebView2 of a real
//   windowtest desktop binary (scripts/desktop-window-e2e.ps1), exercising the
//   actual Wails runtime, embedded assets and Go bindings.
// Run scripts/desktop-e2e.ps1 or scripts/desktop-window-e2e.ps1; paths below
// resolve relative to this script.
const HERE = path.dirname(fileURLToPath(import.meta.url));
const BASE = process.env.MINGLI_DESKTOP_E2E_BASE ?? "http://127.0.0.1:18765";
const CDP_URL = process.env.MINGLI_DESKTOP_E2E_CDP ?? "";
const MODE = CDP_URL === "" ? "headless-edge-bridge" : "real-window-webview2";
const SHOTS = process.env.MINGLI_DESKTOP_E2E_SHOT_DIR ?? path.resolve(HERE, "../docs/screenshots");
const RESULT_PATH = process.env.MINGLI_DESKTOP_E2E_RESULT ?? path.resolve(HERE, "../docs/r1-e2e-results.json");
const EDGE_CANDIDATES = [
  process.env.MINGLI_DESKTOP_E2E_BROWSER,
  "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
  "C:/Program Files/Microsoft/Edge/Application/msedge.exe",
].filter(Boolean);
const results = [];
const consoleErrors = [];
const pageErrors = [];
const failedRequests = [];
let browser = null;
let page = null;
let packageServer = null;
let packageUrl = process.env.MINGLI_DESKTOP_E2E_PACKAGE_URL ?? "";

function check(name, condition, detail = "") {
  results.push({ name, pass: Boolean(condition), detail });
  console.log(`${condition ? "PASS" : "FAIL"}  ${name}${detail ? `  [${detail}]` : ""}`);
}

async function waitFor(fn, description, timeout = 15000) {
  const started = Date.now();
  let lastError = "";
  while (Date.now() - started < timeout) {
    try {
      if (await fn()) return;
    } catch (error) {
      lastError = String(error?.message ?? error);
    }
    await page.waitForTimeout(100);
  }
  throw new Error(`timeout waiting for ${description}${lastError ? ` (${lastError})` : ""}`);
}

// The three negative UI cases intentionally produce HTTP 422 RuntimeError
// responses; every other console error or failed request is unexpected.
function classifyErrors() {
  return {
    expectedConsole: consoleErrors.filter((text) => text.includes("status of 422")),
    unexpectedConsole: consoleErrors.filter((text) => !text.includes("status of 422")),
    expectedRequests: failedRequests.filter((entry) => entry.startsWith("422 ") && entry.includes("/wails/runtime")),
    unexpectedRequests: failedRequests.filter((entry) => !(entry.startsWith("422 ") && entry.includes("/wails/runtime"))),
  };
}

async function start() {
  if (CDP_URL !== "") {
    browser = await chromium.connectOverCDP(CDP_URL);
    const pages = browser.contexts().flatMap((context) => context.pages());
    page = pages.find((item) => item.url().startsWith(BASE)) ?? null;
    if (page === null) {
      throw new Error(`no real-window page matching ${BASE} at ${CDP_URL} (pages: ${pages.map((item) => item.url()).join(", ")})`);
    }
    await page.setViewportSize({ width: 1280, height: 820 });
  } else {
    const executablePath = EDGE_CANDIDATES.find((candidate) => fs.existsSync(candidate));
    browser = await chromium.launch({
      ...(executablePath ? { executablePath } : { channel: "msedge" }),
      headless: true,
      args: ["--no-sandbox", "--disable-gpu"],
    });
    page = await browser.newPage({ viewport: { width: 1280, height: 820 } });
  }
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(error.message));
  page.on("requestfailed", (request) => failedRequests.push(`${request.url()} ${request.failure()?.errorText ?? ""}`));
  page.on("response", (response) => {
    if (response.status() >= 400) failedRequests.push(`${response.status()} ${response.url()}`);
  });
}

// The real window serves only the embedded production bundle, so its data
// package URL must come from a separate loopback HTTP server owned by this
// script. The headless bridge keeps serving /e2e/package.json itself.
function syntheticPackageBytes() {
  const pkg = {
    schemaVersion: "mingli.data-package/v1",
    packageVersion: "e2e-2026.12.30",
    createdAt: "2026-12-30T00:00:00Z",
    source: "合成测试来源（非真实资料）",
    license: "CC0-1.0 合成测试许可",
    datasets: [
      {
        key: "calendar-notes",
        records: [
          { key: "note-001", payload: { title: "合成资料一", tags: ["a", "b"] } },
          { key: "note-002", payload: { title: "合成资料二", count: 2 } },
        ],
      },
      {
        key: "glossary",
        records: [{ key: "term-001", payload: { term: "合成术语", note: "仅用于本地数据包测试" } }],
      },
    ],
    goldenExamples: [
      { id: "金样例-1", expected: "合成" },
      { id: "金样例-2", expected: "合成" },
    ],
  };
  return Buffer.from(JSON.stringify(pkg), "utf8");
}

async function ensurePackageUrl() {
  if (packageUrl !== "") return packageUrl;
  if (CDP_URL === "") {
    packageUrl = `${BASE}/e2e/package.json`;
    return packageUrl;
  }
  const body = syntheticPackageBytes();
  packageServer = http.createServer((request, response) => {
    if (request.url !== "/e2e/package.json") {
      response.statusCode = 404;
      response.end("not found");
      return;
    }
    response.setHeader("Content-Type", "application/json");
    response.end(body);
  });
  await new Promise((resolve, reject) => {
    packageServer.once("error", reject);
    packageServer.listen(0, "127.0.0.1", resolve);
  });
  packageUrl = `http://127.0.0.1:${packageServer.address().port}/e2e/package.json`;
  return packageUrl;
}

async function bodyText() {
  return await page.locator("body").innerText();
}
async function hasText(text) {
  return (await bodyText()).includes(text);
}
async function nav(name) {
  await page.locator(".nav-item", { hasText: name }).first().click();
  await page.waitForTimeout(150);
}
async function shot(name) {
  await page.screenshot({ path: `${SHOTS}/${name}` });
}
async function scrollTop() {
  await page.locator(".content").evaluate((el) => {
    el.scrollTop = 0;
  });
  await page.waitForTimeout(250);
}

async function main() {
  fs.mkdirSync(SHOTS, { recursive: true });
  await start();
  await ensurePackageUrl();

  // ---------------------------------------------------------------- overview
  // The real window is already on the embedded page; navigating again could
  // abort in-flight Wails runtime requests and pollute the stability checks.
  if (CDP_URL === "") {
    await page.goto(`${BASE}/`, { waitUntil: "load" });
  }
  await waitFor(async () => (await page.locator(".status-card").count()) > 0, "R1 status card");
  check("页面标题", (await page.title()) === "综合命理与占星平台");
  check("R1 总览标题与横幅", (await hasText("R1 本地工作台")) && (await hasText("本地 SQLite / 离线")));

  const navText = await page.locator(".nav").innerText();
  check(
    "R1 导航项齐全",
    ["R1 总览", "本地档案", "离线历法", "本地数据包", "离线验证", "工程底座"].every((item) => navText.includes(item)),
  );
  const plannedCount = await page.locator(".nav-item.is-planned").count();
  const disabledPlanned = await page.locator(".nav-item.is-planned:disabled").count();
  check("R2+ 规划模块禁用", plannedCount === 5 && disabledPlanned === 5, `${disabledPlanned}/${plannedCount} disabled`);

  let overviewText = await page.locator(".status-card").innerText();
  check("本地 / 云端来源明确标识", overviewText.includes("本地来源：本机 SQLite") && overviewText.includes("云端来源：R1 未实现"));
  check("Schema v2 与应用版本展示", overviewText.includes("v2 · R1") && overviewText.includes("v0.2.0"));
  check("加密密钥来源展示", overviewText.includes("加密密钥来源") && overviewText.includes("环境变量"));
  check("R0 诊断保留展示", overviewText.includes("R0 诊断") && overviewText.includes("local_diagnostics"));
  check("数据包未安装初始状态", overviewText.includes("尚未安装本地数据包"));
  check("范围边界说明", (await hasText("R1 范围与来源边界")) && (await hasText("账号、上传、云同步")));

  // ---------------------------------------------------------- offline verify
  await page.getByRole("button", { name: /运行离线验证/ }).click();
  await waitFor(async () => await hasText("全部通过"), "offline verification pass");
  const verifyCount = await page.locator(".verify-item").count();
  const summaryText = await page.locator(".summary-counts").innerText();
  check("离线验证 12 项全部通过", verifyCount === 12 && summaryText.replace(/\s+/g, " ").includes("12 通过 0 失败 12 用例"), `items=${verifyCount} summary=${summaryText.replace(/\s+/g, " ")}`);
  check("离线验证逐项摘要", (await hasText("C-01 精确民用时间与农历新年")) && (await hasText("2024-02-04T08:27:07Z")) && (await hasText("S-01 工程验证样例")));
  check("离线验证历史持久化", (await page.locator(".run-row").count()) === 1);
  check("离线验证来源说明", await hasText("pkg/core/calendar") && await hasText("不代表 R2/R4 命理业务"));

  // --------------------------------------------------------------- profiles
  await nav("本地档案");
  await page.waitForSelector("#profile-name");
  await page.fill("#profile-name", "端到端合成档案");
  await page.selectOption("#profile-relationship", "partner");
  await page.selectOption("#profile-gender", "female");
  await page.fill("#profile-notes", "合成备注：仅用于本地 E2E 验证");
  await page.fill("#profile-birth-year", "2024");
  await page.fill("#profile-birth-month", "2");
  await page.fill("#profile-birth-day", "10");
  await page.selectOption("#profile-birth-accuracy", "exact");
  await page.fill("#profile-birth-time", "08:30");
  await page.fill("#profile-birth-timezone", "Asia/Shanghai");
  await page.fill("#profile-birth-country", "中国");
  await page.fill("#profile-birth-province", "上海");
  await page.fill("#profile-birth-city", "上海");
  await page.fill("#profile-birth-place", "合成 E2E 地点");
  await page.fill("#profile-birth-latitude", "31.2304");
  await page.fill("#profile-birth-longitude", "121.4737");
  await page.fill("#profile-birth-coordinate-source", "合成 E2E 坐标");
  await page.locator("label.bf-check", { hasText: "已确认该 IANA 时区" }).locator("input").check();
  await page.getByRole("button", { name: /保存并加密/ }).click();
  await waitFor(async () => (await page.locator(".detail-title h2").count()) > 0, "profile detail");
  check("本地档案创建成功", (await page.locator(".detail-title h2").innerText()).includes("端到端合成档案"));
  check("初始出生版本 v1", (await page.locator(".version-card").count()) === 1 && (await page.locator(".version-card").first().innerText()).includes("v1"));
  check("档案列表回读", (await page.locator(".profile-row").count()) === 1 && (await page.locator(".profile-list").innerText()).includes("端到端合成档案"));
  check("隐私字段回读（关系/性别/备注）", (await hasText("伴侣")) && (await hasText("女")) && (await hasText("合成备注：仅用于本地 E2E 验证")));
  check("加密与只读说明", (await hasText("AES-256-GCM")) && (await hasText("只读历史")) && (await hasText("旧版本不会被覆盖或删除")));

  // Append v2 with unknown time.
  await waitFor(async () => (await page.locator("#new-version-year").count()) === 1, "new version form");
  await page.fill("#new-version-year", "2024");
  await page.fill("#new-version-month", "2");
  await page.fill("#new-version-day", "4");
  await page.selectOption("#new-version-accuracy", "unknown");
  await page.fill("#new-version-timezone", "Asia/Shanghai");
  await page.getByRole("button", { name: /追加为 v2/ }).click();
  await waitFor(async () => (await page.locator(".version-card").count()) === 2, "v2 appended");
  const firstVersion = await page.locator(".version-card").first().innerText();
  const secondVersion = await page.locator(".version-card").nth(1).innerText();
  check("追加 v2 成为当前版本", firstVersion.includes("v2") && firstVersion.includes("当前版本"));
  check("v2 未知时间不补全", firstVersion.includes("时间未知（不生成时刻）"));
  check("v1 历史保持 08:30 精确", secondVersion.includes("v1") && secondVersion.includes("精确") && secondVersion.includes("08:30:00"));
  check("版本数/当前版本更新", (await hasText("当前 v2")) && (await hasText("共 2 个版本")));
  await scrollTop();
  await shot("r1-profiles-1280.png");
  await page.locator(".content").evaluate((el) => {
    el.scrollTop = 330;
  });
  await page.waitForTimeout(250);
  await shot("r1-profiles-versions-1280.png");
  await page.locator(".content").evaluate((el) => {
    el.scrollTop = 0;
  });

  // --------------------------------------------------------------- calendar
  await nav("离线历法");
  await page.waitForSelector("#calendar-year");
  await page.fill("#calendar-year", "2024");
  await page.fill("#calendar-month", "2");
  await page.fill("#calendar-day", "10");
  await page.selectOption("#calendar-accuracy", "exact");
  await page.fill("#calendar-time", "08:30");
  await page.fill("#calendar-timezone", "Asia/Shanghai");
  const calendarProfileValue = await page
    .locator("#calendar-profile option", { hasText: "端到端合成档案" })
    .getAttribute("value");
  await page.selectOption("#calendar-profile", calendarProfileValue ?? "");
  await page.getByRole("button", { name: /离线预览/ }).click();
  await waitFor(async () => (await page.locator(".preview-card").innerText()).includes("2024-02-10T00:30:00Z"), "calendar preview");
  let previewText = await page.locator(".preview-card").innerText();
  check("离线历法 C-01 UTC", previewText.includes("2024-02-10T00:30:00Z"));
  check("离线历法 C-01 农历", previewText.includes("2024 年1 月 1 日") && previewText.includes("非闰月"));
  check(
    "离线历法 C-01 干支",
    previewText.includes("年柱 甲辰") && previewText.includes("月柱 丙寅") && previewText.includes("日柱 甲辰") && !previewText.includes("时柱 未生成"),
  );
  check("离线历法来源版本", previewText.includes("lunar-calendar-v1") && previewText.includes("github.com/6tail/lunar-go@v1.4.9") && previewText.includes("Go time/tzdata"));
  await scrollTop();
  await shot("r1-calendar-1280.png");

  await page.getByRole("button", { name: /保存为只读记录/ }).click();
  await waitFor(async () => await hasText("已保存只读历法记录"), "calendar record saved");
  await waitFor(async () => (await page.locator(".record-row").count()) === 1, "calendar history 1 row");
  check("保存后显示只读快照详情", (await page.locator(".detail-card").count()) > 0 && (await page.locator(".detail-card").innerText()).includes("只读 · 不可修改"));
  check("来源版本随快照固化", (await page.locator(".provenance-grid").innerText()).includes("builtin:github.com/6tail/lunar-go@v1.4.9"));

  // DST gap must be rejected, never shifted.
  await page.fill("#calendar-year", "2024");
  await page.fill("#calendar-month", "3");
  await page.fill("#calendar-day", "10");
  await page.fill("#calendar-time", "02:30");
  await page.fill("#calendar-timezone", "America/New_York");
  await page.getByRole("button", { name: /离线预览/ }).click();
  await waitFor(async () => await hasText("当地时间不存在"), "DST gap rejection");
  check("DST 缺口被 Go 核心拒绝", (await page.locator(".preview-card").innerText()).includes("当地时间不存在"));
  check("DST 缺口未新增记录", (await page.locator(".record-row").count()) === 1);

  // Unknown time: no instant, no default 12:00.
  await page.fill("#calendar-year", "2024");
  await page.fill("#calendar-month", "2");
  await page.fill("#calendar-day", "4");
  await page.selectOption("#calendar-accuracy", "unknown");
  await page.fill("#calendar-timezone", "Asia/Shanghai");
  await page.selectOption("#calendar-profile", "");
  await page.getByRole("button", { name: /离线预览/ }).click();
  await waitFor(async () => (await page.locator(".preview-card").innerText()).includes("未生成 UTC 时刻"), "unknown time preview");
  const unknownPreview = await page.locator(".preview-card").innerText();
  check(
    "未知时间不生成 instant 与时柱",
    unknownPreview.includes("未生成 UTC 时刻") && unknownPreview.includes("时柱 未生成") && unknownPreview.includes("12:00") && unknownPreview.includes("非闰月"),
  );
  await page.getByRole("button", { name: /保存为只读记录/ }).click();
  await waitFor(async () => (await page.locator(".record-row").count()) === 2, "calendar history 2 rows");
  check("未知时间记录持久化", (await page.locator(".detail-card").innerText()).includes("未生成（时间不确定）"));

  // Query by archive/date.
  await page.fill("#calendar-filter-date", "2024-02-10");
  await page.locator(".records-card").getByRole("button", { name: /^查询$/ }).click();
  await waitFor(async () => (await page.locator(".record-row").count()) === 1, "calendar date filter");
  check("按公历日期查询历法记录", (await page.locator(".record-row").innerText()).includes("2024-02-10"));
  await page.locator(".records-card").getByRole("button", { name: /重置/ }).click();
  await waitFor(async () => (await page.locator(".record-row").count()) === 2, "calendar filter reset");

  await page.locator(".content").evaluate((el) => {
    el.scrollTop = 640;
  });
  await page.waitForTimeout(250);
  await shot("r1-calendar-records-1280.png");
  await page.locator(".content").evaluate((el) => {
    el.scrollTop = 0;
  });

  // ------------------------------------------------------------- data package
  await nav("本地数据包");
  await page.waitForSelector("#package-url");
  const packageResponse = await fetch(packageUrl);
  const packageBytes = Buffer.from(await packageResponse.arrayBuffer());
  const packageSha = crypto.createHash("sha256").update(packageBytes).digest("hex");
  check("本地数据包无假默认值", (await page.inputValue("#package-url")) === "" && (await page.inputValue("#package-sha")) === "");

  await page.fill("#package-url", packageUrl);
  await page.fill("#package-sha", packageSha);
  await page.getByRole("button", { name: /下载并校验/ }).click();
  await waitFor(async () => (await page.locator(".status-card").innerText()).includes("e2e-2026.12.30"), "package installed");
  await waitFor(async () => (await page.locator(".pkg-record").count()) === 3, "package records loaded");
  const packageText = await page.locator(".status-card").innerText();
  check("数据包版本与校验通过", packageText.includes("e2e-2026.12.30") && packageText.includes("校验通过"));
  check("数据包记录数/数据集数", /记录数\s*3/.test(packageText) && /数据集\s*2/.test(packageText));
  check("数据包来源非云同步", packageText.includes("非云同步") && packageText.includes("本地下载"));
  check("SHA-256 展示完整", packageText.includes(packageSha) && packageText.includes("当前重算 SHA-256"));
  check("下载表单成功后清空", (await page.inputValue("#package-url")) === "" && (await page.inputValue("#package-sha")) === "");
  check("数据包历史记录", (await page.locator(".history-row").count()) === 1 && (await page.locator(".history-row").innerText()).includes("当前生效"));

  // Offline query: dataset filter + payload expansion.
  await page.selectOption("#package-dataset", "glossary");
  await page.locator(".records-card").getByRole("button", { name: /^查询$/ }).click();
  await waitFor(async () => (await page.locator(".pkg-record").count()) === 1, "dataset filter");
  check("按数据集查询离线记录", (await page.locator(".pkg-record").innerText()).includes("term-001"));
  await page.locator(".pkg-record-head").first().click();
  await waitFor(async () => (await page.locator(".pkg-payload").count()) === 1, "payload expanded");
  check("payload 展开显示", (await page.locator(".pkg-payload").innerText()).includes("合成术语"));
  await page.locator(".records-card").getByRole("button", { name: /重置/ }).click();
  await waitFor(async () => (await page.locator(".pkg-record").count()) === 3, "record filter reset");
  await scrollTop();
  await shot("r1-packages-1280.png");

  // Failed download (hash mismatch) must leave the previous package untouched.
  await page.fill("#package-url", packageUrl);
  await page.fill("#package-sha", "0".repeat(64));
  await page.getByRole("button", { name: /下载并校验/ }).click();
  await waitFor(async () => await hasText("SHA-256 校验失败"), "hash mismatch error");
  const afterFailText = await page.locator(".status-card").innerText();
  check("哈希校验失败提示", (await hasText("未写入本地数据包")) && (await hasText("SHA-256 校验失败")));
  check("校验失败不改变当前数据包", afterFailText.includes("e2e-2026.12.30") && afterFailText.includes("校验通过"));
  check("校验失败不新增历史", (await page.locator(".history-row").count()) === 1);
  check("校验失败后记录仍可查询", (await page.locator(".pkg-record").count()) === 3);

  // Non-http scheme refusal.
  await page.fill("#package-url", "file:///C:/synthetic/package.json");
  await page.fill("#package-sha", packageSha);
  await page.getByRole("button", { name: /下载并校验/ }).click();
  await waitFor(async () => await hasText("仅支持 http/https"), "scheme rejection");
  check("非 http/https 被拒绝", (await page.locator(".status-card").innerText()).includes("e2e-2026.12.30"));

  // ----------------------------------------------------------- verification
  await nav("离线验证");
  await waitFor(async () => (await page.locator(".verify-item").count()) === 12, "verification page loaded");
  check("离线验证页复用历史结果", (await hasText("全部通过")) && (await page.locator(".run-row").count()) === 1);
  check("离线验证版本信息", (await page.locator(".version-row").innerText()).includes("历法算法 v0.1.0"));
  await scrollTop();
  await shot("r1-verification-1280.png");

  // ------------------------------------------------- cascade delete profile
  await nav("本地档案");
  await waitFor(async () => (await page.locator(".profile-row").count()) === 1, "profile list before delete");
  await page.locator(".profile-row").first().click();
  await waitFor(async () => (await page.locator(".detail-title h2").count()) > 0, "profile detail before delete");
  await page.getByRole("button", { name: /删除档案/ }).click();
  await waitFor(async () => (await page.locator(".confirm-box").count()) === 1, "delete confirm inline");
  check("删除使用内联确认（非 alert）", await hasText("确认删除“端到端合成档案”？"));
  await page.getByRole("button", { name: /^确认删除$/ }).click();
  await waitFor(async () => (await page.locator(".profile-row").count()) === 0, "profile removed");
  check("删除后档案空状态", await hasText("还没有本地档案"));

  await nav("离线历法");
  await waitFor(async () => (await page.locator(".record-row").count()) === 1, "cascade calendar records");
  const remainingRecord = await page.locator(".record-row").innerText();
  check("档案删除级联删除关联历法记录", remainingRecord.includes("时间未知") && remainingRecord.includes("未关联档案"));

  // ------------------------------------------------------------ R0 diagnostics
  await nav("工程底座");
  await page.waitForSelector("#diagnostic-note");
  await page.fill("#diagnostic-note", "R1 E2E 后 R0 诊断仍可用");
  await page.getByRole("button", { name: /写入诊断记录/ }).click();
  await waitFor(async () => (await page.locator(".history-table tbody tr").count()) === 1, "R0 diagnostic row");
  check("R0 诊断写入回读", (await page.locator(".history-table").innerText()).includes("R1 E2E 后 R0 诊断仍可用"));
  check("R0 信息卡保留并显示 Schema v2", (await hasText("R0 工程验证（R1 中保留）")) && (await hasText("v2（R0 v1 自动迁移）")));
  await scrollTop();
  await page.waitForTimeout(3400);
  await shot("r1-r0-1280.png");

  // ------------------------------------------------------------ overview final
  await nav("R1 总览");
  await waitFor(async () => (await page.locator(".status-card").count()) === 1, "overview final");
  await waitFor(async () => {
    const text = await page.locator(".status-card").innerText();
    return /离线验证\s*1/.test(text) && /R0 诊断\s*1/.test(text) && text.includes("e2e-2026.12.30");
  }, "status refreshed counts");
  const finalStatus = await page.locator(".status-card").innerText();
  check("总览计数与数据包状态刷新", /本地档案\s*0/.test(finalStatus) && /历法快照\s*1/.test(finalStatus) && /离线验证\s*1/.test(finalStatus) && /R0 诊断\s*1/.test(finalStatus));
  check("总览数据包校验状态", finalStatus.includes("e2e-2026.12.30") && finalStatus.includes("校验通过"));
  await page.locator(".content").evaluate((el) => {
    el.scrollTop = 0;
  });
  await page.waitForTimeout(3400);
  await shot("r1-overview-1280.png");

  // ------------------------------------------------------------- responsive
  await page.setViewportSize({ width: 980, height: 680 });
  await page.waitForTimeout(350);
  const overflowOverview = await page.evaluate(() => ({
    doc: document.documentElement.scrollWidth,
    win: window.innerWidth,
    contentScroll: document.querySelector(".content")?.scrollWidth ?? 0,
    contentClient: document.querySelector(".content")?.clientWidth ?? 0,
  }));
  check(
    "980×680 总览无横向溢出",
    overflowOverview.doc <= overflowOverview.win + 1 && overflowOverview.contentScroll <= overflowOverview.contentClient + 1,
    JSON.stringify(overflowOverview),
  );
  await shot("r1-overview-980.png");

  await nav("离线历法");
  await page.waitForSelector("#calendar-year");
  await page.waitForTimeout(400);
  const overflowCalendar = await page.evaluate(() => ({
    doc: document.documentElement.scrollWidth,
    win: window.innerWidth,
    contentScroll: document.querySelector(".content")?.scrollWidth ?? 0,
    contentClient: document.querySelector(".content")?.clientWidth ?? 0,
  }));
  check(
    "980×680 离线历法无横向溢出",
    overflowCalendar.doc <= overflowCalendar.win + 1 && overflowCalendar.contentScroll <= overflowCalendar.contentClient + 1,
    JSON.stringify(overflowCalendar),
  );
  await shot("r1-calendar-980.png");

  // --------------------------------------------------------------- stability
  // The three negative UI cases (DST gap, SHA mismatch, non-http URL) are
  // intentionally routed to Wails RuntimeError responses (HTTP 422); the
  // browser logs those as failed resource loads. Everything else must be clean.
  const { unexpectedConsole, expectedRequests, unexpectedRequests } = classifyErrors();
  check("预期校验失败的 RuntimeError 响应数", expectedRequests.length === 3, `422=${expectedRequests.length}`);
  check("无未处理 console error", unexpectedConsole.length === 0, unexpectedConsole.slice(0, 3).join(" | "));
  check("无 pageerror", pageErrors.length === 0, pageErrors.slice(0, 3).join(" | "));
  check("无预期外的失败请求", unexpectedRequests.length === 0, unexpectedRequests.slice(0, 5).join(" | "));
}

try {
  await main();
} catch (error) {
  check("E2E 主流程未中断", false, String(error?.stack ?? error).slice(0, 600));
} finally {
  const passed = results.filter((item) => item.pass).length;
  const { expectedConsole, unexpectedConsole, expectedRequests, unexpectedRequests } = classifyErrors();
  const report = {
    ok: passed === results.length,
    mode: MODE,
    base: BASE,
    cdp: CDP_URL,
    packageUrl,
    total: results.length,
    passed,
    checks: results,
    consoleErrors,
    expectedConsoleErrors: expectedConsole,
    unexpectedConsoleErrors: unexpectedConsole,
    expectedRequestFailures: expectedRequests,
    unexpectedRequestFailures: unexpectedRequests,
    pageErrors,
  };
  fs.mkdirSync(path.dirname(RESULT_PATH), { recursive: true });
  fs.writeFileSync(RESULT_PATH, `${JSON.stringify(report, null, 2)}\n`);
  console.log(`\nRESULT ${passed}/${results.length} checks passed`);
  console.log(`REPORT ${RESULT_PATH}`);
  if (passed !== results.length) {
    console.log("FAILED:");
    for (const item of results.filter((entry) => !entry.pass)) console.log(` - ${item.name}${item.detail ? ` :: ${item.detail}` : ""}`);
  }
  try {
    await packageServer?.close();
  } catch {
    // The process is exiting; a listener-close error must not hide the report.
  }
  try {
    await browser?.close();
  } catch {
    // A CDP disconnect error is not a test failure; the launcher kills the app.
  }
  process.exit(passed === results.length ? 0 : 1);
}
