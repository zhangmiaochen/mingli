"""R1 admin UI check: submit, reject, resubmit and second-admin approve through the real Docker stack.

Run after r1_record_form_e2e.py. It uses root and reviewer2 from the main R1
admin E2E and verifies the self-review rejection, a reviewer rejection, the
rejected record being resubmitted by its owner, and the second-admin approval.
"""
import os
import sys

from playwright.sync_api import expect, sync_playwright

BASE = os.environ.get("ADMIN_E2E_BASE_URL", "http://127.0.0.1:13001")
SHOT = "apps/admin/docs/screenshots/r1-admin-ui-real-13-record-review.png"


def login(page, email, password):
    page.goto(BASE, wait_until="domcontentloaded")
    page.wait_for_selector('[data-testid="login-email"]')
    page.fill('[data-testid="login-email"]', email)
    page.fill('[data-testid="login-password"]', password)
    page.click('[data-testid="login-submit"]')
    page.wait_for_selector(".admin-shell")
    page.locator(".nav-item", has_text="基础资料").click()
    page.wait_for_selector('[data-testid="records-panel"]')


def open_record(page, key):
    row = page.locator('[data-testid="records-table"] tbody tr[data-record-id]', has_text=key)
    row.wait_for(state="visible", timeout=15000)
    row.get_by_role("button", name="查看").click()
    page.wait_for_selector('[data-testid="record-detail"]')


def main() -> int:
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        page = browser.new_context(viewport={"width": 1440, "height": 1000}, locale="zh-CN").new_page()
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)

        login(page, "root@example.test", "StrongPassw0rd-2026!")
        open_record(page, "测")
        page.click('[data-testid="record-submit"]')
        page.wait_for_selector('[data-testid="record-review-box"]', timeout=15000)
        page.fill('[data-testid="record-review-note"]', "root 自审应被拒绝（合成）")
        page.click('[data-testid="record-review-approve"]')
        page.wait_for_selector('[data-testid="record-action-error"]', timeout=15000)
        error_text = page.locator('[data-testid="record-action-error"]').inner_text()
        assert "审核" in error_text and ("创建人" in error_text or "内容作者" in error_text), error_text
        page.locator(".slideover__close").click()
        page.wait_for_selector('[data-testid="record-detail"]', state="detached")

        page.click(".sidebar-logout")
        page.wait_for_selector('[data-testid="login-email"]')
        login(page, "reviewer2@example.test", "ReviewerPassw0rd-2026!")
        open_record(page, "测")
        # First reviewer decision: reject. The record becomes rejected and can be resubmitted.
        page.fill('[data-testid="record-review-note"]', "第一位审核人驳回：请补充笔画来源说明（合成）")
        page.click('[data-testid="record-review-reject"]')
        expect(page.locator('[data-testid="record-detail"]')).to_contain_text("已驳回", timeout=15000)
        expect(page.locator('[data-testid="record-review-box"]')).to_have_count(0)
        expect(page.locator('[data-testid="record-detail"]')).to_contain_text("第一位审核人驳回", timeout=10000)
        page.locator(".slideover__close").click()
        page.wait_for_selector('[data-testid="record-detail"]', state="detached")
        page.click(".sidebar-logout")
        page.wait_for_selector('[data-testid="login-email"]')

        # Owner resubmits the rejected record; the review box returns for a second decision.
        login(page, "root@example.test", "StrongPassw0rd-2026!")
        open_record(page, "测")
        page.click('[data-testid="record-submit"]')
        page.wait_for_selector('[data-testid="record-review-box"]', timeout=15000)
        page.locator(".slideover__close").click()
        page.wait_for_selector('[data-testid="record-detail"]', state="detached")
        page.click(".sidebar-logout")
        page.wait_for_selector('[data-testid="login-email"]')

        login(page, "reviewer2@example.test", "ReviewerPassw0rd-2026!")
        open_record(page, "测")
        page.fill('[data-testid="record-review-note"]', "第二位管理员审核通过（合成）")
        page.click('[data-testid="record-review-approve"]')
        expect(page.locator('[data-testid="record-detail"]')).to_contain_text("已通过", timeout=15000)
        expect(page.locator('[data-testid="record-review-box"]')).to_have_count(0)
        page.screenshot(path=SHOT, full_page=True)
        browser.close()
        unexpected = [e for e in errors if "status of 401" not in e and "status of 422" not in e and "status of 403" not in e]
        if unexpected:
            print("UNEXPECTED_UI_ERRORS:", unexpected)
            return 1
        print("ADMIN_RECORD_REVIEW_UI_OK: submit, self-review blocked, reviewer rejected, owner resubmitted, second admin approved")
        return 0


if __name__ == "__main__":
    sys.exit(main())
