"""R1 user-facing web E2E against the Dockerized PostgreSQL stack.

Run after the admin E2E scripts have seeded their fixtures (or against a fresh
stack). Defaults match the local Docker stack: web http://127.0.0.1:13000 and
API http://127.0.0.1:18081. CI sets R1_E2E_WEB/R1_E2E_API to its own ports.

The script creates a throw-away reader account and one synthetic profile owned
by root, verifies calendar preview, immutable v1/v2 snapshots, read-only
sharing, owner-scoped export and delete, then writes screenshots plus
r1-e2e-results.json under apps/web/docs/. Reproduce from the repository root:

    python apps/web/e2e/r1_ui_e2e.py
"""
import http.cookiejar
import json
import os
import sys
import traceback
import urllib.error
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

BASE_WEB = os.environ.get("R1_E2E_WEB", "http://127.0.0.1:13000")
BASE_API = os.environ.get("R1_E2E_API", "http://127.0.0.1:18081")
OUT = Path(os.environ.get("R1_E2E_SHOT_DIR", "apps/web/docs/screenshots"))
RESULT_PATH = Path(os.environ.get("R1_E2E_RESULT", "apps/web/docs/r1-e2e-results.json"))
OUT.mkdir(parents=True, exist_ok=True)
steps: list[dict[str, str]] = []
errors: list[str] = []
error_text = ""


def note(step: str, detail: str = "") -> None:
    steps.append({"step": step, "detail": detail})
    print(f"[STEP] {step} {detail}".rstrip())


def create_reader_user() -> None:
    jar = http.cookiejar.CookieJar()
    opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
    request = urllib.request.Request(
        BASE_API + "/api/v1/admin/auth/login",
        data=json.dumps({"email": "root@example.test", "password": "StrongPassw0rd-2026!"}).encode(),
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    with opener.open(request) as response:
        session = json.loads(response.read())
    csrf = session["csrfToken"]
    request = urllib.request.Request(
        BASE_API + "/api/v1/admin/users",
        data=json.dumps({
            "email": "reader.e2e@example.test",
            "password": "VisitorPassw0rd-2026!",
            "displayName": "只读验收成员",
            "roleCodes": ["user"],
        }).encode(),
        headers={"Content-Type": "application/json", "X-CSRF-Token": csrf},
        method="POST",
    )
    try:
        with opener.open(request) as response:
            json.loads(response.read())
    except urllib.error.HTTPError as error:
        # The verification fixture is idempotent so the script can be rerun
        # against an existing stack without wiping its data.
        if error.code != 409:
            raise


def login(page, email: str, password: str) -> None:
    page.goto(BASE_WEB + "/#/login")
    page.fill("#login-email", email)
    page.fill("#login-password", password)
    page.click(".login-submit")
    page.wait_for_selector(".shell", timeout=15000)
    page.wait_for_timeout(400)


def main() -> int:
    create_reader_user()
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        owner_context = browser.new_context(viewport={"width": 1440, "height": 1000}, locale="zh-CN", accept_downloads=True)
        page = owner_context.new_page()
        page.on("pageerror", lambda error: errors.append(str(error)))
        # A guest GET /auth/me intentionally returns 401 and logs one browser resource error.
        page.on("console", lambda message: errors.append(message.text) if message.type == "error" and "status of 401" not in message.text else None)

        login(page, "root@example.test", "StrongPassw0rd-2026!")
        page.wait_for_selector(".overview")
        assert "R1" in page.locator(".hero__kicker").inner_text()
        note("overview rendered", "R1 kicker visible")
        page.click('a.nav-link[href="#/profiles"]')
        page.wait_for_selector(".profiles")
        page.wait_for_timeout(500)
        if page.locator(".empty-state").count():
            page.screenshot(path=str(OUT / "r1-profiles-empty.png"), full_page=True)

        page.get_by_role("button", name="新建档案").click()
        page.wait_for_selector(".profile-create")
        page.fill("#profile-display-name", "浏览器验收档案")
        page.select_option("#profile-relationship", "partner")
        page.select_option("#profile-gender", "female")
        page.fill("#profile-notes", "全栈人物档案验收")
        page.fill("#birth-year", "2024")
        page.fill("#birth-month", "2")
        page.fill("#birth-day", "10")
        page.fill("#birth-time", "08:30")
        page.fill("#birth-timezone", "Asia/Shanghai")
        page.fill("#birth-country", "中国")
        page.fill("#birth-province", "上海")
        page.fill("#birth-city", "上海")
        page.fill("#birth-place", "合成地点")
        page.fill("#birth-latitude", "31.2304")
        page.fill("#birth-longitude", "121.4737")
        page.fill("#birth-coordinate-source", "浏览器验收坐标")
        page.locator("label.checkbox").filter(has_text="我已核对").locator("input").check()
        page.get_by_role("button", name="预览历法").click()
        page.wait_for_selector(".calendar-preview")
        preview_text = page.locator(".calendar-preview").inner_text()
        assert "2024-02-10T00:30:00Z" in preview_text
        assert "公历" in preview_text and "农历" in preview_text
        assert "lunar-go" in preview_text
        page.screenshot(path=str(OUT / "r1-profile-create-preview.png"), full_page=True)
        note("profile create preview", "2024-02-10T00:30:00Z, lunar date and lunar-go provenance visible")
        page.get_by_role("button", name="保存档案").click()
        page.wait_for_url("**/#/profiles/*", timeout=15000)
        page.wait_for_selector(".detail-head__title")
        assert page.locator(".detail-head__title").inner_text() == "浏览器验收档案"
        assert "v1" in page.locator(".detail-head__identity").inner_text()
        assert "2024-02-10T00:30:00Z" in page.locator(".calendar-summary").inner_text()
        page.screenshot(path=str(OUT / "r1-profile-detail.png"), full_page=True)
        note("profile v1 saved", "exact 2024-02-10 08:30 Asia/Shanghai")

        page.get_by_role("button", name="新增出生信息版本").click()
        page.wait_for_selector(".version-form-card")
        page.fill("#birth-year", "2024")
        page.fill("#birth-month", "2")
        page.fill("#birth-day", "10")
        page.select_option("#birth-accuracy", "unknown")
        page.fill("#birth-timezone", "Asia/Shanghai")
        assert page.locator("#birth-time").count() == 0
        page.get_by_role("button", name="预览历法").click()
        page.wait_for_selector(".calendar-preview")
        assert "未生成 UTC" in page.locator(".calendar-preview").inner_text()
        page.get_by_role("button", name="保存为新版本").click()
        page.wait_for_selector(".detail-notice")
        assert "v2" in page.locator(".detail-head__identity").inner_text()
        assert "未生成 UTC" in page.locator(".calendar-summary").inner_text()
        assert "v2" in page.locator(".history-card").inner_text() and "v1" in page.locator(".history-card").inner_text()
        # The earlier version keeps its saved result snapshot rather than being
        # recomputed from the current (unknown-time) version.
        history_items = page.locator(".history-item")
        assert history_items.count() == 2
        history_items.nth(1).locator("summary").click()
        history_facts = history_items.nth(1).locator(".history-item__facts").inner_text()
        assert "结果快照" in history_facts, history_facts
        assert "2024-02-10T00:30:00Z" in history_facts, history_facts
        assert "规则 1.0.0" in history_facts, history_facts
        page.locator(".detail-head__title").scroll_into_view_if_needed()
        page.wait_for_timeout(250)
        page.screenshot(path=str(OUT / "r1-profile-version-snapshot.png"), full_page=True)
        note("profile v2 unknown-time with immutable v1 snapshot", "v2 has no instant; v1 keeps 2024-02-10T00:30:00Z and rule 1.0.0")

        page.get_by_role("button", name="编辑识别信息").click()
        page.fill("#detail-notes", "E2E 已更新备注")
        page.get_by_role("button", name="保存识别信息").click()
        page.locator(".edit-card").wait_for(state="detached")
        assert "E2E 已更新备注" in page.locator(".side-facts").inner_text()
        note("profile metadata updated", "notes updated without changing birth versions")

        page.fill("#share-email", "reader.e2e@example.test")
        page.select_option("#share-access", "view")
        page.get_by_role("button", name="添加 / 更新分享").click()
        page.locator(".share-list", has_text="reader.e2e@example.test").wait_for()
        assert "只读验收成员" in page.locator(".share-list").inner_text()
        page.screenshot(path=str(OUT / "r1-profile-detail-shared.png"), full_page=True)
        note("profile shared read-only", "reader.e2e@example.test")

        reader_context = browser.new_context(viewport={"width": 1280, "height": 900}, locale="zh-CN")
        reader_page = reader_context.new_page()
        reader_page.on("pageerror", lambda error: errors.append("reader: " + str(error)))
        reader_page.on("console", lambda message: errors.append("reader: " + message.text) if message.type == "error" and "status of 401" not in message.text else None)
        login(reader_page, "reader.e2e@example.test", "VisitorPassw0rd-2026!")
        reader_page.click('a.nav-link[href="#/profiles"]')
        reader_page.wait_for_selector(".profiles")
        reader_page.wait_for_timeout(500)
        assert "浏览器验收档案" in reader_page.locator(".profile-grid").inner_text()
        assert "仅查看" in reader_page.locator(".profile-grid").inner_text()
        reader_page.screenshot(path=str(OUT / "r1-profiles-shared-reader.png"), full_page=True)
        reader_page.click(".profile-card__open")
        reader_page.wait_for_selector(".detail-head__title")
        assert "只读共享" in reader_page.inner_text("main")
        assert reader_page.get_by_role("button", name="编辑识别信息").count() == 0
        assert reader_page.get_by_role("button", name="新增出生信息版本").count() == 0
        assert "邀请其他用户" not in reader_page.inner_text("main")
        reader_context.close()
        note("shared reader access", "read-only; no edit, new-version or invite controls")

        # Export the signed-in owner's data from the profile list. Only owned
        # profiles, versions, snapshots, granted shares and sample records are
        # included; the downloaded blob must be a valid JSON attachment.
        page.click('a.nav-link[href="#/profiles"]')
        page.wait_for_selector(".profiles")
        page.wait_for_timeout(300)
        page.screenshot(path=str(OUT / "r1-profiles-export.png"), full_page=True)
        with page.expect_download(timeout=20000) as download_info:
            page.get_by_test_id("export-data").click()
        download = download_info.value
        assert download.suggested_filename.startswith("mingli-user-export-"), download.suggested_filename
        assert download.suggested_filename.endswith(".json"), download.suggested_filename
        exported = json.loads(Path(download.path()).read_text(encoding="utf-8"))
        assert exported["schemaVersion"] == "user-data-export-v1", exported.keys()
        assert exported["user"]["email"] == "root@example.test", exported["user"]
        owned = [item for item in exported["profiles"] if item["profile"]["displayName"] == "浏览器验收档案"]
        assert len(owned) == 1, [item["profile"]["displayName"] for item in exported["profiles"]]
        assert owned[0]["profile"]["access"] == "owner", owned[0]["profile"]
        assert len(owned[0]["birthInfos"]) == 2, owned[0]["birthInfos"]
        assert owned[0]["birthInfos"][0]["calendar"].get("instant") is None
        assert owned[0]["birthInfos"][1]["calendar"]["instant"]["utc"] == "2024-02-10T00:30:00Z"
        assert any(share["email"] == "reader.e2e@example.test" for share in owned[0]["shares"])
        assert exported["counts"]["profiles"] == len(exported["profiles"])
        assert exported["counts"]["birthInfos"] == sum(len(item["birthInfos"]) for item in exported["profiles"])
        raw_export = json.dumps(exported, ensure_ascii=False)
        assert "enc:v1:" not in raw_export and "password_hash" not in raw_export
        note(
            "owned-data export downloaded",
            f"{download.suggested_filename}; profiles={exported['counts']['profiles']}, birthInfos={exported['counts']['birthInfos']}",
        )

        page.locator(".profile-card", has_text="浏览器验收档案").locator(".profile-card__open").click()
        page.wait_for_selector(".detail-head__title")
        page.get_by_role("button", name="删除档案").click()
        page.get_by_role("button", name="确认永久删除").click()
        page.wait_for_url("**/#/profiles", timeout=15000)
        page.wait_for_selector(".profiles")
        page.wait_for_timeout(400)
        assert "浏览器验收档案" not in page.locator("main").inner_text()
        browser.close()
        note("profile deleted", "removed from owner's list")

    if errors:
        print("BROWSER_ERRORS:", "\n".join(errors), file=sys.stderr)
        return 1
    print("R1_UI_E2E_OK: overview, profiles, calendar preview, version 2, metadata update, share, read-only access, owned-data export, delete")
    return 0


if __name__ == "__main__":
    try:
        exit_code = main()
    except Exception as exc:  # noqa: BLE001
        error_text = str(exc)
        traceback.print_exc()
        exit_code = 1
    result = {
        "ok": exit_code == 0 and len(errors) == 0,
        "baseWeb": BASE_WEB,
        "baseApi": BASE_API,
        "steps": steps,
        "consoleErrors": errors,
        "error": error_text,
    }
    RESULT_PATH.parent.mkdir(parents=True, exist_ok=True)
    RESULT_PATH.write_text(json.dumps(result, ensure_ascii=False, indent=2), encoding="utf-8")
    print("RESULT " + json.dumps(result, ensure_ascii=False))
    raise SystemExit(exit_code if not errors else 1)
