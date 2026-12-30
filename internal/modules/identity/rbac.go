package identity

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
)

const (
	RoleUser       = "user"
	RoleSuperAdmin = "super_admin"
	RoleDataAdmin  = "data_admin"
	RoleRuleAdmin  = "rule_admin"
	RoleAIOpsAdmin = "ai_ops_admin"
	RoleReviewer   = "reviewer"
)

const (
	PermDashboardRead = "admin.dashboard.read"
	PermUsersRead     = "admin.users.read"
	PermUsersManage   = "admin.users.manage"
	PermTasksRead     = "admin.tasks.read"
	PermSystemManage  = "admin.system.manage"
	PermAuditRead     = "admin.audit.read"
	PermDataRead      = "admin.data.read"
	PermDataManage    = "admin.data.manage"
	PermRulesRead     = "admin.rules.read"
	PermRulesManage   = "admin.rules.manage"
	PermPromptsRead   = "admin.prompts.read"
	PermPromptsManage = "admin.prompts.manage"
	PermModelsManage  = "admin.models.manage"
)

type Role struct {
	Code        string `json:"code" db:"code"`
	Name        string `json:"name" db:"name"`
	Scope       string `json:"scope" db:"scope"`
	Description string `json:"description" db:"description"`
}

type permissionDef struct {
	Code        string
	Name        string
	Description string
}

var permissionDefs = []permissionDef{
	{PermDashboardRead, "查看管理仪表盘", "查看系统概况、用户数量、任务状态与审计摘要"},
	{PermUsersRead, "查看用户与角色", "查看后台用户、普通用户及其角色"},
	{PermUsersManage, "管理用户与角色", "创建用户、调整角色和禁用账号的前置权限"},
	{PermTasksRead, "查看后台任务", "查看任务队列、重试次数和失败原因"},
	{PermSystemManage, "管理系统测试任务", "提交受控的系统验证任务，不开放任意代码执行"},
	{PermAuditRead, "查看审计记录", "查看配置变更、权限调整、审核和关键数据操作记录"},
	{PermDataRead, "查看基础资料", "查看资料、审核状态与数据变更"},
	{PermDataManage, "管理基础资料", "新增、编辑、停用、导入和回滚基础资料"},
	{PermRulesRead, "查看算法规则", "查看规则版本、参数和适用模块"},
	{PermRulesManage, "管理算法规则", "管理规则参数、启用状态与发布，不开放任意代码执行"},
	{PermPromptsRead, "查看 AI 提示词", "查看提示词版本、测试与审核信息"},
	{PermPromptsManage, "管理 AI 提示词", "编辑、测试、发布、停用和回滚提示词版本"},
	{PermModelsManage, "管理 AI 模型", "管理供应商、模型、路由与加密密钥元数据"},
}

func allAdminPermissions() []string {
	out := make([]string, 0, len(permissionDefs))
	for _, permission := range permissionDefs {
		out = append(out, permission.Code)
	}
	return out
}

func roleDefs() []struct {
	Role
	Permissions []string
} {
	return []struct {
		Role
		Permissions []string
	}{
		{Role{Code: RoleUser, Name: "普通用户", Scope: "user", Description: "管理个人档案并使用用户端功能，不可访问管理后台"}, nil},
		{Role{Code: RoleSuperAdmin, Name: "超级管理员", Scope: "admin", Description: "管理全部后台功能、角色权限、系统配置和关键发布"}, allAdminPermissions()},
		{Role{Code: RoleDataAdmin, Name: "数据管理员", Scope: "admin", Description: "管理基础资料及导入校验，可查看审计记录"}, []string{
			PermDashboardRead, PermDataRead, PermDataManage, PermAuditRead,
		}},
		{Role{Code: RoleRuleAdmin, Name: "规则管理员", Scope: "admin", Description: "管理算法规则、参数和版本发布，可查看审计记录"}, []string{
			PermDashboardRead, PermRulesRead, PermRulesManage, PermAuditRead,
		}},
		{Role{Code: RoleAIOpsAdmin, Name: "AI 运营管理员", Scope: "admin", Description: "管理模型、提示词、测试发布与调用质量"}, []string{
			PermDashboardRead, PermPromptsRead, PermPromptsManage, PermModelsManage, PermAuditRead,
		}},
		{Role{Code: RoleReviewer, Name: "只读审核人员", Scope: "admin", Description: "查看待审核资料、配置变更和审计记录，不修改核心配置"}, []string{
			PermDashboardRead, PermUsersRead, PermTasksRead, PermAuditRead, PermDataRead, PermRulesRead, PermPromptsRead,
		}},
	}
}

// SeedRBAC is idempotent. R0 treats built-in roles and permissions as code-owned
// definitions; admin-editable custom roles are intentionally not implied.
func SeedRBAC(ctx context.Context, db *sqlx.DB) error {
	now := time.Now().UTC()
	return database.WithTx(ctx, db, func(tx *sqlx.Tx) error {
		for _, permission := range permissionDefs {
			query := tx.Rebind(`INSERT INTO permissions (code, name, description, created_at)
				VALUES (?, ?, ?, ?)
				ON CONFLICT(code) DO UPDATE SET name = excluded.name, description = excluded.description`)
			if _, err := tx.ExecContext(ctx, query, permission.Code, permission.Name, permission.Description, now); err != nil {
				return err
			}
		}
		for _, role := range roleDefs() {
			query := tx.Rebind(`INSERT INTO roles (code, name, scope, description, created_at)
				VALUES (?, ?, ?, ?, ?)
				ON CONFLICT(code) DO UPDATE SET name = excluded.name, scope = excluded.scope, description = excluded.description`)
			if _, err := tx.ExecContext(ctx, query, role.Code, role.Name, role.Scope, role.Description, now); err != nil {
				return err
			}
			deleteQuery := tx.Rebind(`DELETE FROM role_permissions WHERE role_code = ?`)
			if _, err := tx.ExecContext(ctx, deleteQuery, role.Code); err != nil {
				return err
			}
			for _, permissionCode := range role.Permissions {
				linkQuery := tx.Rebind(`INSERT INTO role_permissions (role_code, permission_code, created_at) VALUES (?, ?, ?)`)
				if _, err := tx.ExecContext(ctx, linkQuery, role.Code, permissionCode, now); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
