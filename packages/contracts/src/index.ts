/**
 * Shared HTTP contracts for the R0 platform foundation.
 * Business contracts for R1+ are added alongside their versioned APIs.
 */

export type RoleScope = "admin" | "user";

export interface Role {
  code: string;
  name: string;
  scope: RoleScope;
  description: string;
}

export interface User {
  id: string;
  email: string;
  displayName: string;
  status: "active" | "disabled";
  createdAt: string;
  roles: Role[];
}

export interface SessionUser extends User {
  permissions: string[];
}

export interface AuthSession {
  user: SessionUser;
  csrfToken: string;
}

export interface ApiErrorPayload {
  code: string;
  message: string;
  requestId: string;
  details?: unknown;
}

export interface ApiErrorEnvelope {
  error: ApiErrorPayload;
}

export interface ApiMessage {
  status: "ok";
}

export interface AuthSessionUserPayload {
  user: SessionUser;
  csrfToken: string;
}

export interface AdminRuntimeInfo {
  appVersion: string;
  commit: string;
  algorithmVersion: string;
  ruleVersion: string;
  database: string;
  environment: string;
}

export interface AdminCounts {
  users: number;
  admins: number;
  activeSessions: number;
  tasksQueued: number;
  tasksRunning: number;
  tasksSucceeded: number;
  tasksFailed: number;
  sampleCalculations: number;
  auditLogs: number;
}

export interface AuditLog {
  id: string;
  actorUserId: string | null;
  actorEmail: string;
  action: string;
  resourceType: string;
  resourceId: string;
  result: string;
  requestId: string;
  details: Record<string, unknown>;
  createdAt: string;
}

export interface AdminOverview {
  counts: AdminCounts;
  runtime: AdminRuntimeInfo;
  recentAudit: AuditLog[];
  generatedAt: string;
}

export interface SampleCalculationInput {
  value: number;
  note?: string;
}

export interface SampleCalculationOutput {
  result: number;
  formula: string;
  algorithmVersion: string;
  ruleVersion: string;
  inputDigest: string;
}

export interface SampleCalculation {
  id: string;
  userId: string;
  input: { value: number; note: string };
  output: SampleCalculationOutput;
  algorithmVersion: string;
  ruleVersion: string;
  createdAt: string;
}

export type TaskStatus = "queued" | "running" | "succeeded" | "failed" | "canceled";

export interface BackgroundTask {
  id: string;
  type: string;
  status: TaskStatus;
  payload: Record<string, unknown>;
  result: Record<string, unknown> | null;
  ownerUserId: string | null;
  attempts: number;
  maxAttempts: number;
  lastError: string;
  createdAt: string;
  updatedAt: string;
  completedAt: string | null;
}

export interface TaskEnqueueInput {
  type: "system.echo";
  payload: { message: string };
}

export interface Paginated<T> {
  items: T[];
  total: number;
}

export interface CreateUserInput {
  email: string;
  password: string;
  displayName: string;
  roleCodes: string[];
}

export interface UpdateUserRolesInput {
  roleCodes: string[];
}

export interface LoginInput {
  email: string;
  password: string;
}

export type CalendarType = "gregorian" | "lunar";
export type TimeAccuracy = "exact" | "approximate" | "shichen" | "range" | "unknown";
export type ProfileRelationship = "self" | "partner" | "child" | "parent" | "sibling" | "friend" | "other";
export type ProfileGender = "unspecified" | "female" | "male" | "other";
export type ProfileAccess = "owner" | "edit" | "view";
export type ShareAccess = "view" | "edit";

export interface CalendarInput {
  calendarType: CalendarType;
  year: number;
  month: number;
  day: number;
  isLeapMonth: boolean;
  timeAccuracy: TimeAccuracy;
  time: string;
  rangeStart: string;
  rangeEnd: string;
  shichen: string;
  timezone: string;
}

export interface CalendarDate {
  year: number;
  month: number;
  day: number;
}

export interface LunarDate extends CalendarDate {
  isLeapMonth: boolean;
}

export interface CalendarGanZhi {
  year: string;
  month: string;
  day: string;
  time?: string;
  basis: string;
}

export interface CalendarInstant {
  localDateTime: string;
  utc: string;
  timezone: string;
  offsetSeconds: number;
  abbreviation: string;
  dst: boolean;
  julianDay: number;
}

export interface CalendarSolarTermOnDate {
  name: string;
  instantUtc: string;
  localDateTime: string;
  referenceTime: string;
  referenceZone: string;
}

export interface CalendarProvenance {
  algorithmVersion: string;
  ruleVersion: string;
  calendarLibrary: string;
  timezoneData: string;
  solarTermZone: string;
}

export interface SolarTerm {
  name: string;
  instantUtc: string;
  referenceTime: string;
  referenceZone: string;
}

export interface CalendarConversion {
  input: CalendarInput;
  solarDate: CalendarDate;
  lunarDate: LunarDate;
  ganZhi: CalendarGanZhi;
  instant?: CalendarInstant;
  solarTermOnDate?: CalendarSolarTermOnDate;
  warnings: string[];
  provenance: CalendarProvenance;
}

export interface BirthInfoPayload {
  calendar: CalendarInput;
  country: string;
  province: string;
  city: string;
  placeName: string;
  latitude: number | null;
  longitude: number | null;
  coordinateSource: string;
  timezoneConfirmed: boolean;
}

export interface BirthInfo {
  id: string;
  profileId: string;
  version: number;
  schemaVersion: string;
  payload: BirthInfoPayload;
  createdBy: string;
  createdAt: string;
}

export interface Profile {
  id: string;
  ownerUserId: string;
  displayName: string;
  relationship: ProfileRelationship;
  gender: ProfileGender;
  notes: string;
  currentVersion: number;
  access: ProfileAccess;
  createdAt: string;
  updatedAt: string;
  currentBirth: BirthInfo;
}

export interface ProfileDetail extends Profile {
  calendar?: CalendarConversion;
  calendarError?: string;
}

export interface CreateProfileInput {
  displayName: string;
  relationship: ProfileRelationship;
  gender: ProfileGender;
  notes: string;
  birth: BirthInfoPayload;
}

export interface ProfilePatch {
  displayName?: string;
  relationship?: ProfileRelationship;
  gender?: ProfileGender;
  notes?: string;
}

export interface ProfileShare {
  granteeUserId: string;
  email: string;
  displayName: string;
  access: ShareAccess;
  createdAt: string;
}

export interface CreateProfileShareInput {
  email: string;
  access: ShareAccess;
}

export const adminPermissions = {
  dashboardRead: "admin.dashboard.read",
  usersRead: "admin.users.read",
  usersManage: "admin.users.manage",
  tasksRead: "admin.tasks.read",
  systemManage: "admin.system.manage",
  auditRead: "admin.audit.read",
  dataRead: "admin.data.read",
  dataManage: "admin.data.manage",
  rulesRead: "admin.rules.read",
  rulesManage: "admin.rules.manage",
  promptsRead: "admin.prompts.read",
  promptsManage: "admin.prompts.manage",
  modelsManage: "admin.models.manage"
} as const;
