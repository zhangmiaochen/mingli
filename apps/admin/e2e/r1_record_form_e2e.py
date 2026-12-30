"""R1 admin UI check: create and edit a hanzi record through the real Docker stack.

Run after r1_admin_e2e.py has seeded the synthetic ``ui-synthetic`` source. The
script creates synthetic record ``测`` and leaves it in draft v2 for
r1_record_review_e2e.py.
"""
import json
import os
import sys

from playwright.sync_api import sync_playwright

BASE = os.environ.get("ADMIN_E2E_BASE_URL", "http://127.0.0.1:13001")
SHOT = "apps/admin/docs/screenshots/r1-admin-ui-real-12-record-create.png"


def main() -> int:
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        page = browser.new_context(viewport={"width": 1440, "height": 1000}, locale="zh-CN").new_page()
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.on("console", lambda m: errors.append(m.text) if m.type == "error" and "status of 401" not in m.text else None)
        page.goto(BASE, wait_until="domcontentloaded")
        page.wait_for_selector('[data-testid="login-email"]')
        page.fill('[data-testid="login-email"]', "root@example.test")
        page.fill('[data-testid="login-password"]', "StrongPassw0rd-2026!")
        page.click('[data-testid="login-submit"]')
        page.wait_for_selector(".admin-shell")
        page.locator(".nav-item", has_text="基础资料").click()
        page.wait_for_selector('[data-testid="records-panel"]')
        page.click('[data-testid="records-create"]')
        page.wait_for_selector('[data-testid="record-key"]')
        page.fill('[data-testid="record-key"]', "测")
        assert page.locator('[data-testid="record-source"]').input_value() != ""
        page.fill('[data-testid="record-field-char"]', "测")
        page.select_option('[data-testid="record-field-structure"]', "left_right")
        page.fill(
            '[data-testid="record-field-strokeSystems"]',
            json.dumps([
                {
                    "system": "modern",
                    "strokes": 9,
                    "source": "合成笔画来源",
                    "sourceVersion": "合成规范 2024 版",
                    "status": "verified",
                    "updatedAt": "2026-12-30T00:00:00Z",
                }
            ]),
        )
        page.fill('[data-testid="record-field-categories"]', "[")
        page.click('[data-testid="record-save"]')
        page.wait_for_selector('[data-testid="record-field-error-categories"]')
        assert "JSON" in page.locator('[data-testid="record-field-error-categories"]').inner_text()
        page.fill('[data-testid="record-field-categories"]', '["general"]')
        page.fill(
            '[data-testid="record-field-wuxing"]',
            json.dumps([{"method": "meaning", "element": "水", "school": "合成测试流派", "source": "合成测试来源"}]),
        )
        page.fill('[data-testid="record-field-notes"]', "UI 创建（合成）")
        page.click('[data-testid="record-save"]')
        page.wait_for_selector('[data-testid="record-key"]', state="detached", timeout=15000)
        row = page.locator('[data-testid="records-table"] tbody tr[data-record-id]', has_text="测")
        row.wait_for(state="visible", timeout=15000)
        assert "草稿" in row.inner_text()
        row.get_by_role("button", name="编辑").click()
        page.wait_for_selector('[data-testid="record-key"]')
        page.fill('[data-testid="record-field-notes"]', "UI 编辑后（合成）")
        page.click('[data-testid="record-save"]')
        page.wait_for_selector('[data-testid="record-key"]', state="detached", timeout=15000)
        row = page.locator('[data-testid="records-table"] tbody tr[data-record-id]', has_text="测")
        row.wait_for(state="visible", timeout=15000)
        assert "v2" in row.inner_text()
        page.screenshot(path=SHOT, full_page=True)
        browser.close()
        unexpected = [e for e in errors if "403" not in e]
        if unexpected:
            print("UNEXPECTED_UI_ERRORS:", unexpected)
            return 1
        print("ADMIN_RECORD_UI_OK: create with JSON validation, save, edit v2, screenshot")
        return 0


if __name__ == "__main__":
    sys.exit(main())
