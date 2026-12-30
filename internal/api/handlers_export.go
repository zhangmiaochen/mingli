package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"mingli.local/platform/internal/infrastructure/httpx"
	"mingli.local/platform/internal/modules/audit"
	"mingli.local/platform/internal/modules/identity"
	"mingli.local/platform/internal/modules/profiles"
)

const userDataExportSchema = "user-data-export-v1"

type userExportAccount struct {
	ID          string          `json:"id"`
	Email       string          `json:"email"`
	DisplayName string          `json:"displayName"`
	Status      string          `json:"status"`
	CreatedAt   time.Time       `json:"createdAt"`
	Roles       []identity.Role `json:"roles"`
}

type userExportCounts struct {
	Profiles           int `json:"profiles"`
	BirthInfos         int `json:"birthInfos"`
	ProfileShares      int `json:"profileShares"`
	SampleCalculations int `json:"sampleCalculations"`
}

type userDataExport struct {
	SchemaVersion      string                   `json:"schemaVersion"`
	ExportedAt         time.Time                `json:"exportedAt"`
	User               userExportAccount        `json:"user"`
	Profiles           []profiles.ProfileExport `json:"profiles"`
	SampleCalculations []sampleResponse         `json:"sampleCalculations"`
	Counts             userExportCounts         `json:"counts"`
	ScopeNotes         []string                 `json:"scopeNotes"`
}

// exportMyData returns the authenticated user's owned personal data as a
// downloadable JSON document. Only profiles owned by the account are included;
// profiles merely shared with the user are excluded to avoid exporting another
// person's data. No password hashes, sessions, encryption keys, audit logs or
// admin data are included. Every export is recorded in the audit log.
func (h *handler) exportMyData(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	principal := principalFromContext(r.Context())
	profileExports, err := h.profiles.ExportOwned(r.Context(), principal.User.ID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	sampleItems, err := h.sample.ExportAllForUser(r.Context(), principal.User.ID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	sampleExports := make([]sampleResponse, 0, len(sampleItems))
	for _, item := range sampleItems {
		sampleExports = append(sampleExports, toSampleResponse(item))
	}
	counts := userExportCounts{Profiles: len(profileExports), SampleCalculations: len(sampleExports)}
	for _, item := range profileExports {
		counts.BirthInfos += len(item.BirthInfos)
		counts.ProfileShares += len(item.Shares)
	}
	roles := principal.User.Roles
	if roles == nil {
		roles = []identity.Role{}
	}
	now := time.Now().UTC()
	payload := userDataExport{
		SchemaVersion: userDataExportSchema,
		ExportedAt:    now,
		User: userExportAccount{
			ID: principal.User.ID, Email: principal.User.Email, DisplayName: principal.User.DisplayName,
			Status: principal.User.Status, CreatedAt: principal.User.CreatedAt, Roles: roles,
		},
		Profiles:           profileExports,
		SampleCalculations: sampleExports,
		Counts:             counts,
		ScopeNotes: []string{
			"仅包含当前账号拥有的档案；他人共享给当前账号的档案不在此导出。",
			"包含档案识别信息、全部出生信息版本与历法结果快照、已授予的分享关系，以及本人的工程验证记录。",
			"导出文件为明文 JSON，请妥善保管；不包含密码哈希、会话令牌、数据加密密钥或审计日志。",
			"删除的备份生命周期、导出格式与法定时限按 D-10 尚待确认；本导出不构成受管备份副本。",
		},
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		h.writeServiceError(w, r, fmt.Errorf("encode user data export: %w", err))
		return
	}
	if err := audit.Record(r.Context(), h.db, audit.Entry{
		ActorUserID: principal.User.ID, ActorEmail: principal.User.Email, Action: "user.data_exported",
		ResourceType: "user", ResourceID: principal.User.ID,
		RequestID: httpx.RequestIDFromContext(r.Context()), IP: clientIP(r),
		Details: map[string]any{
			"schemaVersion": userDataExportSchema, "profiles": counts.Profiles,
			"birthInfos": counts.BirthInfos, "profileShares": counts.ProfileShares,
			"sampleCalculations": counts.SampleCalculations,
		},
	}); err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	filename := fmt.Sprintf("mingli-user-export-%s.json", now.Format("20060102T150405Z"))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(encoded)
	_, _ = w.Write([]byte("\n"))
}
