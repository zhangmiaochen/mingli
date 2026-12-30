/** R1 domain labels and helpers shared by the workbench components. */
import type {
  BirthInput,
  CalendarInput,
  CalendarResult,
  CalendarRecordSummary,
  ProfileInput,
} from "./platform";

export type RelationshipValue = "self" | "partner" | "child" | "parent" | "sibling" | "friend" | "other";
export type GenderValue = "unspecified" | "female" | "male" | "other";
export type AccuracyValue = "exact" | "approximate" | "shichen" | "range" | "unknown";

export const RELATIONSHIP_LABELS: Record<string, string> = {
  self: "本人",
  partner: "伴侣",
  child: "子女",
  parent: "父母",
  sibling: "兄弟姐妹",
  friend: "朋友",
  other: "其他",
};

export const GENDER_LABELS: Record<string, string> = {
  unspecified: "未指定",
  female: "女",
  male: "男",
  other: "其他",
};

export const CALENDAR_TYPE_LABELS: Record<string, string> = {
  gregorian: "公历",
  lunar: "农历",
};

export const ACCURACY_LABELS: Record<string, string> = {
  exact: "精确",
  approximate: "约数",
  shichen: "仅时辰",
  range: "时间范围",
  unknown: "未知",
};

export const RELATIONSHIP_OPTIONS = Object.entries(RELATIONSHIP_LABELS).map(([value, label]) => ({ value, label }));
export const GENDER_OPTIONS = Object.entries(GENDER_LABELS).map(([value, label]) => ({ value, label }));
export const CALENDAR_TYPE_OPTIONS = Object.entries(CALENDAR_TYPE_LABELS).map(([value, label]) => ({ value, label }));
export const ACCURACY_OPTIONS = Object.entries(ACCURACY_LABELS).map(([value, label]) => ({ value, label }));

/** Traditional 时辰 with their civil clock ranges, shown as hints only. */
export const SHICHEN_OPTIONS = [
  { value: "子", label: "子时（23:00–00:59）" },
  { value: "丑", label: "丑时（01:00–02:59）" },
  { value: "寅", label: "寅时（03:00–04:59）" },
  { value: "卯", label: "卯时（05:00–06:59）" },
  { value: "辰", label: "辰时（07:00–08:59）" },
  { value: "巳", label: "巳时（09:00–10:59）" },
  { value: "午", label: "午时（11:00–12:59）" },
  { value: "未", label: "未时（13:00–14:59）" },
  { value: "申", label: "申时（15:00–16:59）" },
  { value: "酉", label: "酉时（17:00–18:59）" },
  { value: "戌", label: "戌时（19:00–20:59）" },
  { value: "亥", label: "亥时（21:00–22:59）" },
];

/** Convenience suggestions only; any valid IANA zone can be typed in. */
export const TIMEZONE_SUGGESTIONS = [
  "Asia/Shanghai",
  "Asia/Hong_Kong",
  "Asia/Taipei",
  "Asia/Tokyo",
  "Asia/Singapore",
  "Asia/Kolkata",
  "Europe/London",
  "Europe/Paris",
  "America/New_York",
  "America/Chicago",
  "America/Los_Angeles",
  "Australia/Sydney",
  "Pacific/Honolulu",
  "UTC",
];

export function labelOf(map: Record<string, string>, value: string | null | undefined): string {
  if (!value) return "—";
  return map[value] ?? value;
}

export function relationshipLabel(value: string): string {
  return labelOf(RELATIONSHIP_LABELS, value);
}

export function genderLabel(value: string): string {
  return labelOf(GENDER_LABELS, value);
}

export function accuracyLabel(value: string): string {
  return labelOf(ACCURACY_LABELS, value);
}

export function calendarTypeLabel(value: string): string {
  return labelOf(CALENDAR_TYPE_LABELS, value);
}

export function integrityLabel(value: string): string {
  switch (value) {
    case "verified":
      return "校验通过";
    case "invalid":
      return "校验失败";
    case "none":
      return "未安装";
    default:
      return value || "未知";
  }
}

export function keySourceLabel(value: string): string {
  switch (value) {
    case "environment":
      return "环境变量 MINGLI_DESKTOP_ENCRYPTION_KEY";
    case "file":
      return "本机 desktop.key 文件（0600）";
    default:
      return "未知";
  }
}

export function emptyProfileInput(): ProfileInput {
  return { displayName: "", relationship: "self", gender: "unspecified", notes: "" };
}

export function emptyBirthInput(): BirthInput {
  return {
    calendar: {
      calendarType: "gregorian",
      year: 0,
      month: 0,
      day: 0,
      isLeapMonth: false,
      timeAccuracy: "",
      time: "",
      rangeStart: "",
      rangeEnd: "",
      shichen: "",
      timezone: "",
    },
    country: "",
    province: "",
    city: "",
    placeName: "",
    latitude: null,
    longitude: null,
    coordinateSource: "",
    timezoneConfirmed: false,
  };
}

export function cloneBirthInput(input: BirthInput): BirthInput {
  return {
    calendar: { ...input.calendar },
    country: input.country,
    province: input.province,
    city: input.city,
    placeName: input.placeName,
    latitude: input.latitude ?? null,
    longitude: input.longitude ?? null,
    coordinateSource: input.coordinateSource,
    timezoneConfirmed: input.timezoneConfirmed,
  };
}

function pad2(value: number): string {
  return String(value).padStart(2, "0");
}

export function civilDateText(year: number, month: number, day: number): string {
  return `${String(year).padStart(4, "0")}-${pad2(month)}-${pad2(day)}`;
}

/** One-line description of a calendar input snapshot. */
export function describeCalendarInput(input: CalendarInput): string {
  const datePart = `${calendarTypeLabel(input.calendarType)} ${input.year || "—"}-${pad2(input.month || 0)}-${pad2(input.day || 0)}${
    input.isLeapMonth ? "（闰月）" : ""
  }`;
  let timePart = "未选择时间准确度";
  switch (input.timeAccuracy) {
    case "exact":
      timePart = `精确 ${input.time || "—"}`;
      break;
    case "approximate":
      timePart = `约数 ${input.time || "—"}`;
      break;
    case "shichen":
      timePart = `仅时辰 ${input.shichen || "—"}`;
      break;
    case "range":
      timePart = `范围 ${input.rangeStart || "—"}–${input.rangeEnd || "—"}`;
      break;
    case "unknown":
      timePart = "时间未知（不生成时刻）";
      break;
    default:
      break;
  }
  return `${datePart} · ${timePart} · ${input.timezone || "未填写时区"}`;
}

export function lunarText(lunar: { year: number; month: number; day: number; isLeapMonth: boolean }): string {
  return `${lunar.year} 年${lunar.isLeapMonth ? "闰" : ""}${lunar.month} 月 ${lunar.day} 日`;
}

export function ganZhiText(gz: { year: string; month: string; day: string; time?: string }): string {
  return `年柱 ${gz.year || "—"} · 月柱 ${gz.month || "—"} · 日柱 ${gz.day || "—"} · 时柱 ${gz.time || "未生成"}`;
}

export function offsetText(offsetSeconds: number): string {
  const sign = offsetSeconds < 0 ? "-" : "+";
  const abs = Math.abs(offsetSeconds);
  return `${sign}${pad2(Math.floor(abs / 3600))}:${pad2(Math.floor((abs % 3600) / 60))}`;
}

/** Place description for a birth payload (never shown for calendar-only input). */
export function describePlace(birth: BirthInput): string {
  const parts = [birth.country, birth.province, birth.city, birth.placeName].map((part) => part.trim()).filter(Boolean);
  const place = parts.length > 0 ? parts.join(" / ") : "未填写地点";
  const coords =
    birth.latitude !== null && birth.longitude !== null
      ? ` · 坐标 ${birth.latitude.toFixed(4)}, ${birth.longitude.toFixed(4)}`
      : "";
  return `${place}${coords}`;
}

function warningFallback(warnings: string[] | null | undefined): string[] {
  return warnings ?? [];
}

export function recordWarnings(summary: CalendarRecordSummary): string[] {
  return warningFallback(summary.warnings);
}

export function calendarResultWarnings(result: CalendarResult): string[] {
  return warningFallback(result.warnings);
}
