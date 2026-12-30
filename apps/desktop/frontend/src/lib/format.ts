/** Date/time formatting helpers shared by the status card and history table. */

function pad2(value: number): string {
  return String(value).padStart(2, "0");
}

function toDate(value: string | Date | null | undefined): Date | null {
  if (value === null || value === undefined || value === "") return null;
  const date = value instanceof Date ? value : new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}

/** "2026-12-30 13:45:02" in the local timezone; falls back to the raw string. */
export function formatDateTime(value: string | Date | null | undefined): string {
  if (value === null || value === undefined || value === "") return "—";
  const date = toDate(value);
  if (!date) {
    return typeof value === "string" ? value : "—";
  }
  return (
    `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ` +
    `${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`
  );
}

/** "13:45:02" in the local timezone. */
export function formatClock(value: Date | string | null | undefined): string {
  const date = toDate(value ?? null);
  if (!date) return "—";
  return `${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`;
}

/** Split an RFC3339 timestamp into local date and clock parts for table rows. */
export function splitDateTime(value: string): { date: string; time: string } {
  const date = toDate(value);
  if (!date) return { date: value, time: "" };
  return {
    date: `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`,
    time: `${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`,
  };
}
