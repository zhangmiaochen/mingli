/** Workbench navigation metadata shared by App.vue, the sidebar and the top bar. */
export type ViewKey = "overview" | "profiles" | "calendar" | "packages" | "verification" | "r0";

export interface ViewMeta {
  eyebrow: string;
  title: string;
  subtitle: string;
  stage: string;
  banner: string;
  bannerTag: string;
}

export const VIEW_META: Record<ViewKey, ViewMeta> = {
  overview: {
    eyebrow: "R1 · LOCAL WORKBENCH",
    title: "本地工作台",
    subtitle: "加密本地档案 · 离线历法 · 本地数据包校验 · 离线验证",
    stage: "R1 本地离线",
    banner: "R1 本地工作台：档案与历法快照写入本机 SQLite（个人数据 AES-256-GCM 加密）；数据包仅在 SHA-256 校验通过后写入。R1 无账号、无上传、无云同步，R2+ 模块保持禁用。",
    bannerTag: "本地 SQLite / 离线",
  },
  profiles: {
    eyebrow: "R1 · LOCAL PROFILES",
    title: "本地档案",
    subtitle: "档案与出生信息版本加密保存；版本只增不改",
    stage: "R1 本地离线",
    banner: "本地档案：识别信息与出生信息使用 AES-256-GCM 加密后写入本机 SQLite；出生信息每次修改新增版本，旧版本只读。删除档案会级联删除出生版本与关联历法记录。",
    bannerTag: "AES-256-GCM · 本机加密",
  },
  calendar: {
    eyebrow: "R1 · OFFLINE CALENDAR",
    title: "离线历法",
    subtitle: "复用根模块 pkg/core/calendar 的 Go 核心；结果可保存为只读快照",
    stage: "R1 本地离线",
    banner: "离线历法：调用根模块 Go 核心完成公历/农历、闰月、时区、DST、节气与干支基线；未知时间不生成时刻。保存后的记录是不可变加密快照，规则升级不会改写历史。",
    bannerTag: "Go 核心复用 · 只读快照",
  },
  packages: {
    eyebrow: "R1 · LOCAL DATA PACKAGE",
    title: "本地数据包",
    subtitle: "由 Go 执行下载与 SHA-256 校验；校验通过才入库，离线可查",
    stage: "R1 本地离线",
    banner: "本地数据包：URL 与 SHA-256 由用户填写，Go 端下载、限时限量并校验后才写入本地 SQLite；失败不改动现有数据包。R1 只支持本地下载与离线查询，不提供账号、上传或云同步。",
    bannerTag: "本地下载 · 非云同步",
  },
  verification: {
    eyebrow: "R1 · OFFLINE VERIFICATION",
    title: "离线验证",
    subtitle: "Go 内置只读黄金样例，断网可用；通过/失败逐项可追溯",
    stage: "R1 本地离线",
    banner: "离线验证：由 Go 服务内置的只读黄金样例执行，不接收脚本上传、不调用网络或 AI；结果持久化到本机 SQLite。R2/R4 业务类别不在 R1 范围。",
    bannerTag: "内置样例 · 断网可用",
  },
  r0: {
    eyebrow: "R0 · DESKTOP FOUNDATION",
    title: "工程底座",
    subtitle: "R0 桌面端技术验证：本地 SQLite 诊断与 Go 核心版本复用",
    stage: "R0 工程验证",
    banner: "R0 工程验证：保留本地 SQLite 诊断记录与 Go 核心版本复用；诊断数据在 R1 schema 迁移中保留。正式命理/占星业务从 R2 开始。",
    bannerTag: "R0 工程验证 · 数据保留",
  },
};

export const VIEW_KEYS: ViewKey[] = ["overview", "profiles", "calendar", "packages", "verification", "r0"];
