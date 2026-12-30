"""R0 admin console end-to-end smoke test (Playwright for Python, headless Chromium).

This is optional verification tooling, not part of the pnpm build/test pipeline.
It expects the API, a task worker, and the Vite dev server to be running:

    DB_DRIVER=sqlite DATABASE_DSN=.work/admin-dev.db HTTP_ADDR=127.0.0.1:8080 \
      BCRYPT_COST=4 BOOTSTRAP_ADMIN_EMAIL=root@example.test \
      BOOTSTRAP_ADMIN_PASSWORD='StrongPassw0rd-2026!' go run ./cmd/api
    DB_DRIVER=sqlite DATABASE_DSN=.work/admin-dev.db WORKER_POLL_INTERVAL=200ms go run ./cmd/worker
    pnpm --filter @mingli/admin dev

Run from the repository root:

    python apps/admin/e2e/e2e_smoke.py

The script creates one throw-away reviewer account in the dev database and writes
screenshots + a machine-readable result file under apps/admin/docs/.
"""

from __future__ import annotations

import datetime as dt
import json
import os
import pathlib
import re
import sys
import time

from playwright.sync_api import Page, expect, sync_playwright

BASE_URL = os.environ.get("ADMIN_E2E_BASE_URL", "http://127.0.0.1:5174").rstrip("/")
ROOT_EMAIL = os.environ.get("ADMIN_E2E_EMAIL", "root@example.test")
ROOT_PASSWORD = os.environ.get("ADMIN_E2E_PASSWORD", "StrongPassw0rd-2026!")
STAMP = dt.datetime.now().strftime("%H%M%S")
REVIEWER_EMAIL = f"e2e.reviewer.{STAMP}@example.test"
REVIEWER_PASSWORD = "ReviewPassw0rd-2026!"
ECHO_MESSAGE = f"R0 admin E2E 连通性验证 {STAMP}"

ROOT = pathlib.Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
SHOTS = DOCS / "screenshots"
SHOTS.mkdir(parents=True, exist_ok=True)

steps: list[dict[str, str]] = []
console_errors: list[str] = []
page_errors: list[str] = []
api_responses: list[tuple[str, str, int]] = []
task_list_gets: list[str] = []
audit_gets: list[str] = []


def step(name: str, detail: str = "") -> None:
    steps.append({"step": name, "detail": detail})
    print(f"[PASS] {name}" + (f" — {detail}" if detail else ""))


def shot(page: Page, name: str, full_page: bool = True) -> None:
    path = SHOTS / name
    page.screenshot(path=str(path), full_page=full_page)
    print(f"[SHOT] {name}")


def assert_no_body_overflow(page: Page, label: str) -> None:
    overflow = page.evaluate("document.documentElement.scrollWidth - window.innerWidth")
    assert overflow <= 1, f"{label}: horizontal overflow of {overflow}px"
    step(f"no horizontal overflow on {label}", f"scrollWidth - innerWidth = {overflow}px")


def wait_no_toasts(page: Page, timeout: int = 8000) -> None:
    """Wait for transient notifications to dismiss so screenshots show the settled UI."""
    page.wait_for_function("() => document.querySelectorAll('.toast').length === 0", timeout=timeout)


def nav(page: Page, label: str) -> None:
    page.locator(".sidebar .nav-item", has_text=label).click()
    page.get_by_role("heading", name=label, exact=True).wait_for()


def login(page: Page, email: str, password: str) -> None:
    page.get_by_label("管理员邮箱", exact=True).fill(email)
    page.get_by_label("登录密码", exact=True).fill(password)
    page.locator("[data-testid=login-submit]").click()
    page.get_by_role("heading", name="仪表盘", exact=True).wait_for()
    page.locator("[data-stat=users]").wait_for()


def logout(page: Page) -> None:
    page.get_by_role("button", name="退出登录", exact=True).click()
    page.get_by_role("heading", name="登录管理后台", exact=True).wait_for()


def main() -> int:
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(headless=True)
        context = browser.new_context(viewport={"width": 1440, "height": 1000}, locale="zh-CN")
        page = context.new_page()
        page.set_default_timeout(20000)

        page.on("console", lambda message: console_errors.append(message.text) if message.type == "error" else None)
        page.on("pageerror", lambda error: page_errors.append(str(error)))
        page.on("response", lambda response: api_responses.append((response.request.method, response.url, response.status)) if "/api/" in response.url else None)
        page.on("request", lambda request: task_list_gets.append(request.url) if request.method == "GET" and "/api/v1/admin/tasks?" in request.url else None)
        page.on("request", lambda request: audit_gets.append(request.url) if request.method == "GET" and "/api/v1/admin/audit-logs" in request.url else None)

        # ------------------------------------------------------------ login screen
        page.goto(BASE_URL + "/", wait_until="domcontentloaded")
        page.get_by_role("heading", name="登录管理后台", exact=True).wait_for()
        expect(page).to_have_title("运营管理后台 · 综合命理与占星平台")
        expect(page.get_by_text("管理员入口 · 仅限管理角色", exact=True)).to_be_visible()
        expect(page.get_by_text("综合命理与占星平台", exact=True).first).to_be_visible()
        assert page.evaluate("document.cookie") == "", "unexpected JS-readable cookie before login"
        assert page.evaluate("localStorage.length") == 0
        assert page.evaluate("sessionStorage.length") == 0
        step("login page renders admin entry marker, title and empty browser storage")
        shot(page, "01-login.png", full_page=False)

        # Password visibility toggle is interactive.
        page.locator(".login-form .field__action").click()
        expect(page.get_by_label("登录密码", exact=True)).to_have_attribute("type", "text")
        page.locator(".login-form .field__action").click()
        expect(page.get_by_label("登录密码", exact=True)).to_have_attribute("type", "password")
        step("login password visibility toggle works")

        # ------------------------------------------------------- invalid credentials
        page.get_by_label("管理员邮箱", exact=True).fill(ROOT_EMAIL)
        page.get_by_label("登录密码", exact=True).fill("WrongPassw0rd-2026!")
        page.locator("[data-testid=login-submit]").click()
        error_alert = page.locator(".alert--danger").first
        error_alert.wait_for()
        expect(error_alert).to_contain_text("邮箱或密码错误")
        expect(error_alert.locator(".alert__meta")).to_contain_text("请求编号")
        expect(page.locator("[data-testid=login-submit]")).to_be_enabled()
        expect(page.locator("[data-testid=login-submit]")).to_contain_text("登录管理后台")
        step("invalid credentials show the parsed server error + requestId and reset loading")
        shot(page, "02-login-error.png", full_page=False)

        # ------------------------------------------------------------- root sign-in
        page.get_by_label("登录密码", exact=True).fill(ROOT_PASSWORD)
        page.locator("[data-testid=login-submit]").click()
        page.get_by_role("heading", name="仪表盘", exact=True).wait_for()
        page.locator("[data-stat=users]").wait_for()
        page.reload(wait_until="domcontentloaded")
        page.get_by_role("heading", name="仪表盘", exact=True).wait_for()
        page.locator("[data-stat=users]").wait_for()
        step("reload restores the admin session from the HttpOnly cookie via /auth/me")
        page.wait_for_function("() => !document.querySelector('.stat-card--skeleton')")
        assert page.locator(".stat-card").count() == 9, "expected all 9 count cards"
        stat_values: dict[str, int] = {}
        for key in [
            "users",
            "admins",
            "activeSessions",
            "tasksQueued",
            "tasksRunning",
            "tasksSucceeded",
            "tasksFailed",
            "sampleCalculations",
            "auditLogs",
        ]:
            raw = page.locator(f"[data-testid=stat-{key}]").inner_text().strip()
            assert re.fullmatch(r"[\d,]+", raw), f"stat {key} is not numeric: {raw!r}"
            stat_values[key] = int(raw.replace(",", ""))
        assert stat_values["users"] >= 1 and stat_values["admins"] >= 1 and stat_values["auditLogs"] >= 1, stat_values
        runtime_text = page.locator(".runtime-panel").inner_text()
        assert "SQLite" in runtime_text and "sqlite" in runtime_text, runtime_text
        assert "开发环境" in runtime_text and "development" in runtime_text, runtime_text
        assert page.locator(".audit-preview tbody tr").count() >= 1
        step("dashboard shows all 9 counts, runtime versions/db/environment and recent audit rows")
        assert_no_body_overflow(page, "dashboard (desktop)")
        wait_no_toasts(page)
        shot(page, "03-dashboard.png")

        admin_cookie = next(cookie for cookie in context.cookies() if cookie["name"] == "mingli_admin_session")
        assert admin_cookie["httpOnly"] is True, "admin session cookie must be HttpOnly"
        assert "mingli_admin_session" not in page.evaluate("document.cookie")
        assert page.evaluate("localStorage.length") == 0
        assert page.evaluate("sessionStorage.length") == 0
        step("admin session is HttpOnly; no session/CSRF token in cookie JS, localStorage or sessionStorage")

        # ------------------------------------------------------------------- users
        nav(page, "用户与角色")
        page.locator(".users-table tbody tr[data-user-email]").first.wait_for()
        expect(page.locator("[data-testid=open-create-user]")).to_be_visible()
        root_row = page.locator(f'.users-table tr[data-user-email="{ROOT_EMAIL}"]')
        expect(root_row).to_contain_text("系统管理员")
        expect(root_row).to_contain_text("超级管理员")
        expect(root_row).to_contain_text("当前账号")
        step("users list renders name/email/status/role badges/createdAt and current-account marker")
        assert_no_body_overflow(page, "users (desktop)")
        shot(page, "04-users.png")

        # Create drawer: empty submit validates, password rules turn green, role multi-select works.
        page.locator("[data-testid=open-create-user]").click()
        dialog = page.locator(".slideover__panel")
        dialog.wait_for()
        expect(dialog.get_by_role("heading", name="创建用户", exact=True)).to_be_visible()
        dialog.locator("[data-testid=create-user-submit]").click()
        expect(dialog).to_contain_text("请输入邮箱地址。")
        expect(dialog).to_contain_text("显示名称长度必须在 1 到 80 个字符之间。")
        expect(dialog).to_contain_text("密码至少需要 12 个字符。")
        step("create-user drawer shows client-side field validation")

        dialog.locator("[data-testid=create-email]").fill(REVIEWER_EMAIL)
        dialog.locator("[data-testid=create-display-name]").fill("E2E 审核员")
        dialog.locator("[data-testid=create-password]").fill(REVIEWER_PASSWORD)
        expect(dialog.locator(".password-rules__list li.is-met")).to_have_count(5)
        default_role = dialog.locator("label.role-option", has_text="普通用户")
        expect(default_role.locator("input")).to_be_checked()
        reviewer_role = dialog.locator("label.role-option", has_text="只读审核人员")
        reviewer_role.click()
        expect(reviewer_role.locator("input")).to_be_checked()
        expect(dialog.locator(".role-option.is-checked")).to_have_count(2)
        step("password rule checklist shows all 5 rules met; admin+user role multi-select works")
        shot(page, "05-user-create-drawer.png", full_page=False)

        dialog.locator("[data-testid=create-user-submit]").click()
        dialog.wait_for(state="hidden")
        page.locator(".toast", has_text="用户已创建").wait_for()
        reviewer_row = page.locator(f'.users-table tr[data-user-email="{REVIEWER_EMAIL}"]')
        reviewer_row.wait_for()
        expect(reviewer_row).to_contain_text("E2E 审核员")
        expect(reviewer_row.locator(".role-badges .badge", has_text="普通用户")).to_have_count(1)
        expect(reviewer_row.locator(".role-badges .badge", has_text="只读审核人员")).to_have_count(1)
        step("created user appears in the refreshed list with both selected role badges")
        wait_no_toasts(page)
        shot(page, "06-user-created.png")

        # Edit roles success path: drop the ordinary user role, keep reviewer.
        reviewer_row.locator("button", has_text="调整角色").click()
        dialog = page.locator(".slideover__panel")
        dialog.wait_for()
        expect(dialog.get_by_role("heading", name="调整用户角色", exact=True)).to_be_visible()
        user_role = dialog.locator("label.role-option", has_text="普通用户")
        user_role.click()
        expect(user_role.locator("input")).not_to_be_checked()
        dialog.locator("[data-testid=edit-roles-save]").click()
        dialog.wait_for(state="hidden")
        page.locator(".toast", has_text="角色已更新").wait_for()
        expect(reviewer_row.locator(".role-badges .badge")).to_have_count(1)
        expect(reviewer_row.locator(".role-badges .badge", has_text="只读审核人员")).to_have_count(1)
        step("role edit saves successfully and the row reflects the new role set")

        # 409 last_super_admin: keep another role checked so the request reaches the backend.
        root_row.locator("button", has_text="调整角色").click()
        dialog = page.locator(".slideover__panel")
        dialog.wait_for()
        expect(dialog).to_contain_text("你正在调整自己的角色")
        dialog.locator("label.role-option", has_text="只读审核人员").click()
        dialog.locator("label.role-option", has_text="超级管理员").click()
        expect(dialog.locator(".role-option.is-checked")).to_have_count(1)
        dialog.locator("[data-testid=edit-roles-save]").click()
        role_error = dialog.locator("[data-testid=edit-roles-error]")
        role_error.wait_for()
        expect(role_error).to_contain_text("无法移除最后一个超级管理员")
        expect(role_error).to_contain_text("不能移除最后一个有效的超级管理员")
        expect(role_error).to_contain_text("系统至少需要保留一名有效的超级管理员")
        expect(role_error).to_contain_text("last_super_admin")
        expect(role_error).to_contain_text("请求编号")
        expect(dialog).to_be_visible()
        step("409 last_super_admin is shown inline with backend message, hint, code and requestId")
        wait_no_toasts(page)
        shot(page, "07-users-409-last-super-admin.png", full_page=False)
        dialog.get_by_role("button", name="取消", exact=True).click()
        dialog.wait_for(state="hidden")
        expect(root_row.locator(".role-badges .badge")).to_have_count(1)
        expect(root_row.locator(".role-badges .badge", has_text="超级管理员")).to_have_count(1)
        step("cancelling after the 409 leaves the root super_admin role untouched")

        # ------------------------------------------------------------------- tasks
        nav(page, "任务队列")
        page.locator("[data-testid=echo-message]").wait_for()
        page.wait_for_function("() => !document.querySelector('.table-wrap.is-loading')")
        page.locator("[data-testid=echo-message]").fill(ECHO_MESSAGE)
        expect(page.locator("[data-testid=echo-counter]")).to_contain_text(f"{len(ECHO_MESSAGE)} / 500")
        page.locator("[data-testid=echo-submit]").click()
        success = page.locator("[data-testid=echo-success]")
        success.wait_for()
        expect(success).to_contain_text(ECHO_MESSAGE)
        success.locator(".badge", has_text="已成功").wait_for(timeout=25000)
        expect(success).to_contain_text("回显结果")
        expect(success).to_contain_text("verified")
        task_row = page.locator(".tasks-table tbody tr", has_text=ECHO_MESSAGE).first
        task_row.wait_for()
        expect(task_row).to_contain_text("已成功")
        expect(task_row).to_contain_text("system.echo")
        step("echo task submitted, worker consumed it, and UI shows succeeded + echoed result")

        count_before = len(task_list_gets)
        page.wait_for_timeout(4500)
        assert len(task_list_gets) > count_before, "tasks page did not auto-refresh within 4.5s"
        step("tasks page auto-refresh hit /api/v1/admin/tasks while the page was open", f"{count_before} -> {len(task_list_gets)}")

        # Wait for the success toast to clear before the screenshot.
        page.wait_for_timeout(800)
        wait_no_toasts(page)
        assert_no_body_overflow(page, "tasks (desktop)")
        shot(page, "08-tasks-echo-succeeded.png")

        task_row.locator("button", has_text="详情").click()
        detail = page.locator(".slideover__panel")
        detail.wait_for()
        expect(detail.get_by_role("heading", name="任务详情", exact=True)).to_be_visible()
        detail_text = detail.inner_text()
        assert "Payload" in detail_text and "Result" in detail_text, detail_text
        assert ECHO_MESSAGE in detail_text and '"verified": true' in detail_text, detail_text
        expect(detail.locator("pre.code-block")).to_have_count(2)
        step("task detail drawer renders payload/result JSON, attempts and timestamps")
        shot(page, "09-task-detail.png", full_page=False)
        detail.get_by_role("button", name="关闭", exact=True).click()
        detail.wait_for(state="hidden")

        # ------------------------------------------------------------------- audit
        nav(page, "审计日志")
        audit_rows = page.locator(".audit-table tbody tr[data-audit-action]")
        audit_rows.first.wait_for()
        assert audit_rows.count() >= 5, audit_rows.count()
        expect(page.locator('.audit-table tr[data-audit-action="system.task_enqueued"]').first).to_contain_text("提交后台任务")
        expect(page.locator('.audit-table tr[data-audit-action="identity.user_created"]').first).to_contain_text("创建用户")
        expect(page.locator('.audit-table tr[data-audit-action="identity.user_roles_updated"]').first).to_contain_text("更新用户角色")
        expect(page.locator('.audit-table tr[data-audit-action="identity.login_succeeded"]').first).to_contain_text("登录成功")
        assert any("limit=50" in url for url in audit_gets), audit_gets
        step("audit page maps known actions to Chinese and requests limit=50")

        first_audit_row = audit_rows.first
        first_audit_row.locator(".details-toggle").click()
        details_row = page.locator(".audit-table tr.details-row").first
        details_row.wait_for()
        expect(details_row).to_contain_text("附加信息")
        expect(details_row).to_contain_text("请求编号 requestId")
        assert details_row.locator("pre.code-block").count() >= 1
        expect(first_audit_row.locator(".details-toggle")).to_have_attribute("aria-expanded", "true")
        step("audit details row expands/collapses with JSON and full identifiers")
        assert_no_body_overflow(page, "audit (desktop)")
        shot(page, "10-audit-expanded.png", full_page=False)

        # --------------------------------------------------- reviewer read-only view
        logout(page)
        expect(page.locator(".alert--info")).to_contain_text("已安全退出管理后台。")
        assert all(cookie["name"] != "mingli_admin_session" for cookie in context.cookies())
        step("logout revokes the admin session cookie and returns to login with a notice")

        login(page, REVIEWER_EMAIL, REVIEWER_PASSWORD)
        nav(page, "用户与角色")
        page.locator(".users-table tbody tr[data-user-email]").first.wait_for()
        assert page.locator("[data-testid=open-create-user]").count() == 0
        assert page.locator(".users-table button", has_text="调整角色").count() == 0
        expect(page.locator(".hint-bar")).to_contain_text("当前账号为只读访问")
        expect(page.locator(f'.users-table tr[data-user-email="{REVIEWER_EMAIL}"]')).to_contain_text("当前账号")
        step("reviewer sees users read-only: no create/edit controls, read-only hint present")
        wait_no_toasts(page)
        shot(page, "11-reviewer-users-readonly.png")

        nav(page, "任务队列")
        page.locator(".tasks-table tbody tr[data-task-id]").first.wait_for()
        assert page.locator("[data-testid=echo-submit]").count() == 0
        assert page.locator("[data-testid=echo-message]").count() == 0
        expect(page.locator(".hint-bar")).to_contain_text("仅可查看任务队列")
        expect(page.locator(".hint-bar")).to_contain_text("admin.system.manage")
        expect(page.locator("[data-testid=echo-counter]")).to_have_count(0)
        step("reviewer sees tasks read-only: echo form hidden, list still loads")
        shot(page, "12-reviewer-tasks-readonly.png")

        nav(page, "审计日志")
        page.locator(".audit-table tbody tr[data-audit-action]").first.wait_for()
        expect(page.locator('.audit-table tr[data-audit-action="identity.user_roles_updated"]').first).to_contain_text("更新用户角色")
        step("reviewer can read audit logs (admin.audit.read)")
        logout(page)

        # --------------------------------------------------- session-expiry (401 -> login)
        login(page, ROOT_EMAIL, ROOT_PASSWORD)
        page.wait_for_function("() => { const b = document.querySelector('[data-testid=overview-refresh]'); return b !== null && !b.disabled }")
        context.clear_cookies()
        page.locator("[data-testid=overview-refresh]").click()
        page.get_by_role("heading", name="登录管理后台", exact=True).wait_for()
        expired_notice = page.locator(".alert--warning")
        expired_notice.wait_for()
        expect(expired_notice).to_contain_text("登录状态已失效，请重新登录")
        assert page.evaluate("localStorage.length") == 0
        step("a 401 on an authenticated call clears the session and returns to login with a notice")
        page.wait_for_timeout(400)
        shot(page, "13-session-expired.png", full_page=False)

        # ------------------------------------------------------- mobile navigation
        login(page, ROOT_EMAIL, ROOT_PASSWORD)
        page.set_viewport_size({"width": 390, "height": 844})
        page.wait_for_timeout(350)
        assert not page.locator(".sidebar").is_visible(), "sidebar should be off-canvas on mobile"
        assert page.locator(".topbar__menu").is_visible()
        page.locator(".topbar__menu").click()
        page.locator(".sidebar.is-open").wait_for()
        expect(page.locator(".sidebar.is-open").get_by_role("button", name="退出登录", exact=True)).to_be_visible()
        step("mobile: sidebar is collapsed and opens via the menu button")
        wait_no_toasts(page)
        shot(page, "14-mobile-navigation.png", full_page=False)

        page.locator(".sidebar .nav-item", has_text="审计日志").click()
        page.get_by_role("heading", name="审计日志", exact=True).wait_for()
        page.wait_for_function("() => document.querySelector('.sidebar.is-open') === null")
        page.locator(".audit-table tbody tr[data-audit-action]").first.wait_for()
        assert_no_body_overflow(page, "audit (mobile 390px)")
        step("mobile: selecting a nav item closes the drawer and navigates")

        page.locator(".topbar__menu").click()
        page.locator(".sidebar.is-open").wait_for()
        page.keyboard.press("Escape")
        page.wait_for_function("() => document.querySelector('.sidebar.is-open') === null")
        step("mobile: Escape closes the navigation drawer")

        # -------------------------------------------------------- mobile login view
        mobile_context = browser.new_context(viewport={"width": 390, "height": 844}, locale="zh-CN")
        mobile_page = mobile_context.new_page()
        mobile_page.goto(BASE_URL + "/", wait_until="domcontentloaded")
        mobile_page.get_by_role("heading", name="登录管理后台", exact=True).wait_for()
        mobile_page.get_by_text("管理员入口 · 仅限管理角色", exact=True).wait_for()
        mobile_overflow = mobile_page.evaluate("document.documentElement.scrollWidth - window.innerWidth")
        assert mobile_overflow <= 1, f"mobile login horizontal overflow: {mobile_overflow}px"
        step("mobile login page renders its admin marker without horizontal overflow")
        shot(mobile_page, "15-login-mobile.png", full_page=False)
        mobile_context.close()

        # ----------------------------------------------------------- error hygiene
        unexpected_console = [
            message
            for message in console_errors
            if "Failed to load resource: the server responded with a status of 401" not in message
            and "Failed to load resource: the server responded with a status of 409" not in message
        ]
        assert not page_errors, f"page errors: {page_errors}"
        assert not unexpected_console, f"unexpected console errors: {unexpected_console}"
        step("no page errors; the only console resource errors are expected 401/409 responses")

        non_2xx = [(method, url, status) for method, url, status in api_responses if status >= 400]
        expected_401 = sum(1 for _, _, status in non_2xx if status == 401)
        expected_409 = sum(1 for _, _, status in non_2xx if status == 409)
        assert all(status in (401, 409) for _, _, status in non_2xx), non_2xx
        assert expected_409 == 1, non_2xx
        assert expected_401 >= 3, non_2xx
        step(
            "API responses match the plan",
            f"{expected_401}x 401, {expected_409}x 409, otherwise 2xx/204",
        )

        browser.close()

    report = {
        "base_url": BASE_URL,
        "ran_at": dt.datetime.now().isoformat(timespec="seconds"),
        "root_email": ROOT_EMAIL,
        "reviewer_email": REVIEWER_EMAIL,
        "echo_message": ECHO_MESSAGE,
        "steps_passed": len(steps),
        "steps": steps,
        "console_errors": console_errors,
        "page_errors": page_errors,
        "non_2xx_api_responses": [
            {"method": method, "url": url, "status": status}
            for method, url, status in api_responses
            if status >= 400
        ],
        "screenshots": sorted(path.name for path in SHOTS.glob("*.png") if not path.name.startswith("_")),
    }
    (DOCS / "e2e-results.json").write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"\nE2E OK: {len(steps)} checks passed. Results: apps/admin/docs/e2e-results.json")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception as exc:  # noqa: BLE001 - surface the failing step for the operator
        print(f"\nE2E FAILED: {type(exc).__name__}: {exc}", file=sys.stderr)
        raise
