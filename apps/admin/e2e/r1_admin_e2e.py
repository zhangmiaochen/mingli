"""R1 admin console browser E2E against the Dockerized PostgreSQL stack.

Run from the repository root after starting the five-service Docker stack
(defaults: admin http://127.0.0.1:13001, API http://127.0.0.1:18081):

    python apps/admin/e2e/r1_admin_e2e.py

The script seeds synthetic sources/records, one skipped-row import batch that it
rolls back, and a sample rule draft through the real API. It then verifies the
Data, Rules, validation-centre and audit pages in headless Chromium, including a
full browser import (upload -> preview with data impact -> apply -> rollback of
the browser-created "辰" record), and writes screenshots plus r1-e2e-results.json
under apps/admin/docs/. It requires a fresh stack because it creates fixed
synthetic rule version 1.0.4 and imports "辰". No production data is used.
"""
import csv
import hashlib
import http.cookiejar
import io
import urllib.error
import urllib.parse
import urllib.request
import json
import os
import re
import shutil
import sys
import tempfile
import traceback
import uuid
import zipfile

import openpyxl
from datetime import date, timedelta

from playwright.sync_api import sync_playwright, expect

BASE = os.environ.get("ADMIN_E2E_BASE_URL", "http://127.0.0.1:13001")
API = os.environ.get("ADMIN_E2E_API_URL", "http://127.0.0.1:18081")
SHOT_DIR = os.environ.get("ADMIN_E2E_SHOT_DIR", "apps/admin/docs/screenshots")
RESULT_PATH = os.environ.get("ADMIN_E2E_RESULT", "apps/admin/docs/r1-e2e-results.json")
ROOT_EMAIL = "root@example.test"
ROOT_PASSWORD = "StrongPassw0rd-2026!"
REVIEWER_EMAIL = "reviewer2@example.test"
REVIEWER_PASSWORD = "ReviewerPassw0rd-2026!"
RULE_NAME = "Admin UI 浏览器验证 C"
RULE_VERSION = "1.0.4"
AUDIT_RANGE_FROM = (date.today() - timedelta(days=1)).isoformat()
AUDIT_RANGE_TO = date.today().isoformat()

results = []
console_errors = []


def note(step, detail=""):
    results.append({"step": step, "detail": detail})
    print(f"[STEP] {step} {detail}")


def login(page, email, password):
    page.wait_for_selector('[data-testid="login-email"]', timeout=20000)
    page.fill('[data-testid="login-email"]', email)
    page.fill('[data-testid="login-password"]', password)
    page.click('[data-testid="login-submit"]')
    page.wait_for_selector(".admin-shell", timeout=20000)
    page.wait_for_timeout(500)


def shot(page, name):
    page.screenshot(path=os.path.join(SHOT_DIR, "r1-" + name), full_page=True)


def request(opener, method, path, body=None, csrf="", raw=None, headers=None):
    url = API + path
    hdrs = {"Accept": "application/json"}
    data = None
    if raw is not None:
        data = raw
        hdrs.update(headers or {})
    elif body is not None:
        data = json.dumps(body).encode()
        hdrs["Content-Type"] = "application/json"
    if csrf:
        hdrs["X-CSRF-Token"] = csrf
    req = urllib.request.Request(url, data=data, headers=hdrs, method=method)
    try:
        with opener.open(req, timeout=30) as response:
            return response.status, response.read()
    except urllib.error.HTTPError as error:
        return error.code, error.read()


def expect_status(label, status, body, allowed):
    if status not in allowed:
        raise AssertionError(f"{label}: HTTP {status} {body[:800]!r}")
    try:
        return json.loads(body) if body else None
    except json.JSONDecodeError:
        return body


def admin_session(email, password):
    jar = http.cookiejar.CookieJar()
    opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
    status, body = request(opener, "POST", "/api/v1/admin/auth/login", {"email": email, "password": password})
    session = expect_status(f"login {email}", status, body, {200})
    return opener, session["csrfToken"]


def multipart(fields, files):
    boundary = "----mingli" + uuid.uuid4().hex
    chunks = []
    for key, value in fields.items():
        chunks.append(
            f'--{boundary}\r\nContent-Disposition: form-data; name="{key}"\r\n\r\n{value}\r\n'.encode()
        )
    for key, (filename, content, content_type) in files.items():
        chunks.append(
            (
                f'--{boundary}\r\nContent-Disposition: form-data; name="{key}"; filename="{filename}"\r\n'
                f"Content-Type: {content_type}\r\n\r\n"
            ).encode()
            + content
            + b"\r\n"
        )
    chunks.append(f"--{boundary}--\r\n".encode())
    return b"".join(chunks), {"Content-Type": f"multipart/form-data; boundary={boundary}"}


def source_payload():
    return {
        "code": "ui-synthetic",
        "name": "Admin UI 合成来源",
        "kind": "dictionary",
        "publisher": "R1 验收测试（合成）",
        "licenseName": "CC BY 4.0 (synthetic)",
        "licenseUrl": "https://example.test/synthetic-license",
        "authorizationStatus": "authorized",
        "sourceVersion": "synthetic-v1",
        "notes": "仅用于自动化验收的合成来源，不代表任何真实字典、授权或汉字数据。",
    }


def hanzi_payload(char, notes, name_usage="suitable"):
    modern = 8 if char == "明" else 6
    element = "火" if char == "明" else "土"
    categories = ["high_frequency", "name_common"] if char == "明" else ["general"]
    wuxing = (
        [
            {"method": "meaning", "element": "火", "school": "合成测试流派", "source": "合成测试来源", "status": "verified"},
            {"method": "strokes", "element": "水", "school": "合成测试流派", "source": "合成测试来源", "status": "pending"},
        ]
        if char == "明"
        else [
            {"method": "shape", "element": "土", "school": "合成测试流派", "source": "合成测试来源", "status": "verified"}
        ]
    )
    return {
        "char": char,
        "unicode": "U+660E" if char == "明" else "U+5730",
        "simplified": char,
        "traditional": char,
        "structure": "left_right",
        "kangxiRadical": "日",
        "normLevel": "level1",
        "compatibilityRisk": [
            {"channel": "mobile_input", "level": "low", "note": "合成风险说明", "source": "合成笔画来源"}
        ],
        "strokeSystems": [
            {
                "system": "modern", "strokes": modern, "source": "合成笔画来源（现代规范）",
                "radical": "日", "extraStrokes": 4,
                "sourceVersion": "合成规范 2024 版", "status": "verified", "updatedAt": "2026-12-30T00:00:00Z",
            },
            {
                "system": "kangxi", "strokes": modern, "source": "合成笔画来源（康熙）",
                "radical": "日", "extraStrokes": 4,
                "sourceVersion": "合成康熙底本 2024 版", "status": "pending", "updatedAt": "2026-12-30T00:00:00Z",
            },
        ],
        "categories": categories,
        "wuxing": wuxing,
        "nameUsage": name_usage,
        "notes": notes,
    }


def find_record(opener, csrf, key):
    query = urllib.parse.quote(key)
    status, body = request(opener, "GET", f"/api/v1/admin/data/records?dataset=hanzi&query={query}&limit=20", csrf=csrf)
    payload = expect_status("list records", status, body, {200})
    for item in payload["items"]:
        if item["key"] == key:
            return item
    return None


def seed_fixtures():
    os.makedirs(SHOT_DIR, exist_ok=True)
    root, csrf = admin_session(ROOT_EMAIL, ROOT_PASSWORD)
    status, body = request(
        root,
        "POST",
        "/api/v1/admin/users",
        {"email": REVIEWER_EMAIL, "password": REVIEWER_PASSWORD, "displayName": "第二位验收管理员（合成）", "roleCodes": ["data_admin", "rule_admin"]},
        csrf,
    )
    expect_status("create second admin", status, body, {201, 409})
    reviewer, reviewer_csrf = admin_session(REVIEWER_EMAIL, REVIEWER_PASSWORD)

    status, body = request(root, "GET", "/api/v1/admin/data/sources", csrf=csrf)
    sources = expect_status("list sources", status, body, {200})["items"]
    source = next((item for item in sources if item.get("code") == "ui-synthetic"), None)
    if source is None:
        status, body = request(root, "POST", "/api/v1/admin/data/sources", source_payload(), csrf)
        source = expect_status("create source", status, body, {201})
    source_id = source["id"]

    ming = find_record(root, csrf, "明")
    if ming is None:
        status, body = request(
            root,
            "POST",
            "/api/v1/admin/data/records",
            {"datasetId": "hanzi", "key": "明", "sourceId": source_id, "payload": hanzi_payload("明", "仅用于 R1 验收的合成汉字记录")},
            csrf,
        )
        ming = expect_status("create 明", status, body, {201})
    if ming["reviewStatus"] == "draft":
        status, body = request(root, "POST", f"/api/v1/admin/data/records/{ming['id']}/submit", csrf=csrf)
        expect_status("submit 明", status, body, {200})
        status, body = request(
            reviewer,
            "POST",
            f"/api/v1/admin/data/records/{ming['id']}/review",
            {"action": "approve", "comment": "第二位管理员验收审核（合成）"},
            reviewer_csrf,
        )
        ming = expect_status("approve 明", status, body, {200})
    assert ming["reviewStatus"] == "approved", ming

    di = find_record(root, csrf, "地")
    if di is None:
        status, body = request(
            root,
            "POST",
            "/api/v1/admin/data/records",
            {"datasetId": "hanzi", "key": "地", "sourceId": source_id, "payload": hanzi_payload("地", "导入前版本（合成）", "unknown")},
            csrf,
        )
        di = expect_status("create 地", status, body, {201})

    csv_buffer = io.StringIO(newline="")
    writer = csv.writer(csv_buffer, lineterminator="\r\n")
    writer.writerow(["key", "char", "strokeSystems", "categories", "wuxing", "nameUsage", "notes"])
    writer.writerow(
        [
            "地",
            "地",
            json.dumps(
                [
                    {"system": "modern", "strokes": 6, "source": "合成笔画来源（现代规范）"},
                    {"system": "kangxi", "strokes": 6, "source": "合成笔画来源（康熙）"},
                ],
                ensure_ascii=False,
            ),
            json.dumps(["general"], ensure_ascii=False),
            json.dumps(
                [{"method": "shape", "element": "土", "school": "合成测试流派", "source": "合成测试来源", "status": "verified"}],
                ensure_ascii=False,
            ),
            "suitable",
            "导入批次更新（合成）",
        ]
    )
    writer.writerow(["甲", "甲", "[]", "[]", "[]", "unknown", "错误行（合成）"])
    csv_bytes = csv_buffer.getvalue().encode("utf-8")

    base_fields = {"datasetId": "hanzi", "format": "csv", "sourceId": source_id, "skipInvalidRows": "true"}
    raw, headers = multipart(base_fields, {"file": ("mingli-import.csv", csv_bytes, "text/csv")})
    status, body = request(root, "POST", "/api/v1/admin/data/imports/preview", csrf=csrf, raw=raw, headers=headers)
    preview = expect_status("preview import", status, body, {200})
    assert preview["errorRows"] == 1 and preview["validRows"] == 1, preview
    assert preview["canApply"] is True, preview
    preview_impact = preview.get("dataImpact")
    assert preview_impact is not None and preview_impact["dataset"]["key"] == "hanzi", preview
    assert preview_impact["autoRecompute"] is False and preview_impact["history"]["supported"] is False, preview_impact
    apply_fields = dict(base_fields)
    apply_fields["previewDigest"] = preview["previewDigest"]
    raw, headers = multipart(apply_fields, {"file": ("mingli-import.csv", csv_bytes, "text/csv")})
    status, body = request(root, "POST", "/api/v1/admin/data/imports", csrf=csrf, raw=raw, headers=headers)
    batch = expect_status("apply import", status, body, {201})
    status, body = request(root, "POST", f"/api/v1/admin/data/imports/{batch['id']}/rollback", csrf=csrf)
    rolled = expect_status("rollback import", status, body, {200})
    assert rolled["status"] == "rolled_back", rolled
    assert len(rolled["rollback"]["restored"]) == 1 and rolled["rollback"]["restored"][0]["key"] == "地", rolled["rollback"]
    assert len(rolled["rollback"]["skipped"]) == 0, rolled["rollback"]

    status, body = request(root, "GET", "/api/v1/admin/rules?query=Admin%20UI%20%E5%90%88%E6%88%90%E8%A7%84%E5%88%99&limit=20", csrf=csrf)
    rules = expect_status("list rules", status, body, {200})["items"]
    if not any(rule["name"] == "Admin UI 合成规则" for rule in rules):
        status, body = request(root, "GET", "/api/v1/admin/rules/algorithms", csrf=csrf)
        algorithms = expect_status("list algorithms", status, body, {200})["items"]
        sample_algorithm = next(item for item in algorithms if item["module"] == "sample")
        status, body = request(
            root,
            "POST",
            "/api/v1/admin/rules",
            {
                "ruleKey": "sample.formula",
                "name": "Admin UI 合成规则",
                "module": "sample",
                "version": "1.0.1",
                "algorithmVersion": sample_algorithm["version"],
                "scope": "sample",
                "description": "仅用于管理端验收的合成草稿，不是业务规则。",
                "params": {"formula": "result = value * 3 + 7", "note": "验收草稿"},
                "dataRefs": [],
                "affectedFields": ["result"],
                "changeNote": "管理端验收预置草稿",
            },
            csrf,
        )
        expect_status("create seed rule", status, body, {201, 409})
    print("SEED_OK: reviewer, authorized synthetic source, 明 approved, 地 + import/rollback, sample draft")
    return source_id


def main():
    source_id = seed_fixtures()
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        context = browser.new_context(viewport={"width": 1440, "height": 1000}, locale="zh-CN", accept_downloads=True)
        page = context.new_page()
        page.on("console", lambda m: console_errors.append(m.text) if m.type == "error" else None)
        page.on("pageerror", lambda e: console_errors.append(str(e)))

        page.goto(BASE, wait_until="domcontentloaded")
        login(page, ROOT_EMAIL, ROOT_PASSWORD)
        note("root login")

        # ---------------- Data page: records / sources / imports ----------------
        page.locator(".nav-item", has_text="基础资料").click()
        page.wait_for_selector('[data-testid="records-panel"]', timeout=15000)
        page.wait_for_selector('[data-testid="records-table"] tbody tr[data-record-id]', timeout=15000)
        records_text = page.locator('[data-testid="records-table"]').inner_text()
        assert "明" in records_text, records_text[:300]
        assert "已通过" in records_text, records_text[:300]
        # Source name was seeded over the API; the ASCII prefix is enough to identify it.
        assert "Admin UI" in records_text, records_text[:300]
        assert "已授权" in records_text, records_text[:300]
        impact_panel = page.locator('[data-testid="records-impact-panel"]')
        expect(impact_panel).to_contain_text("变更前影响分析", timeout=10000)
        expect(impact_panel).to_contain_text("自动重算：否")
        expect(impact_panel).to_contain_text("当前没有规则版本在 dataRefs 中引用该数据集")
        expect(impact_panel).to_contain_text("R1 计算引擎不消费基础资料")
        shot(page, "admin-ui-real-01-records.png")
        note("data records rendered", "明 / 已通过 / Admin UI 合成来源")

        # record detail
        page.locator('[data-testid="records-table"] tbody tr[data-record-id]', has_text="明").first.get_by_role("button", name="查看").click()
        page.wait_for_selector('[data-testid="record-detail"]', timeout=15000)
        payload = page.locator('[data-testid="record-payload"]').inner_text()
        assert '"char": "明"' in payload, payload[:200]
        assert "已授权" in page.locator('[data-testid="source-auth-badge"]').inner_text()
        assert page.locator('[data-testid="record-history"]').is_visible()
        shot(page, "admin-ui-real-02-record-detail.png")
        note("record detail rendered", "payload + authorized source badge + history")
        page.locator(".slideover__close").click()
        page.wait_for_selector('[data-testid="record-detail"]', state="detached", timeout=10000)

        # sources
        page.click('[data-testid="data-tab-sources"]')
        page.wait_for_selector('[data-testid="sources-table"]', timeout=15000)
        sources_text = page.locator('[data-testid="sources-table"]').inner_text()
        assert "Admin UI" in sources_text and "已授权" in sources_text, sources_text[:400]
        assert "CC BY 4.0 (synthetic)" in sources_text, sources_text[:400]
        shot(page, "admin-ui-real-03-sources.png")
        note("sources rendered", "Admin UI 合成来源 / 已授权 / license link")

        # imports and batch detail with rollback result
        page.click('[data-testid="data-tab-imports"]')
        page.wait_for_selector('[data-testid="batches-table"] tbody tr[data-batch-id]', timeout=15000)
        batches_text = page.locator('[data-testid="batches-table"]').inner_text()
        assert "mingli-import.csv" in batches_text, batches_text[:400]
        assert "已回滚" in batches_text, batches_text[:400]
        page.locator('[data-testid="batches-table"] tbody tr[data-batch-id]').first.get_by_role("button", name="详情").click()
        page.wait_for_selector('[data-testid="rollback-result"]', timeout=15000)
        rollback_text = page.locator('[data-testid="rollback-result"]').inner_text()
        assert "已恢复记录" in rollback_text and "地" in rollback_text, rollback_text
        rows_text = page.locator('[data-testid="batch-rows"]').inner_text()
        assert "已恢复" in rows_text and "已跳过" in rows_text, rows_text[:500]
        shot(page, "admin-ui-real-04-batch-rollback.png")
        note("batch rollback result rendered", rollback_text.replace("\n", " | ")[:160])
        page.locator(".slideover__close").click()
        page.wait_for_selector('[data-testid="rollback-result"]', state="detached", timeout=10000)

        # Header-only import templates (CSV/XLSX); an unfilled template is rejected.
        template_dir = tempfile.mkdtemp(prefix="mingli-admin-e2e-template-")
        try:
            page.select_option('[data-testid="import-dataset"]', "hanzi")
            with page.expect_download(timeout=20000) as template_csv_download:
                page.click('[data-testid="import-template-csv"]')
            template_csv_name = template_csv_download.value.suggested_filename
            template_csv_path = os.path.join(template_dir, template_csv_name)
            template_csv_download.value.save_as(template_csv_path)
            assert template_csv_name == "mingli-import-template-hanzi.csv", template_csv_name
            with open(template_csv_path, encoding="utf-8") as handle:
                template_csv_text = handle.read()
            assert template_csv_text.startswith("key,sourceId,char,"), template_csv_text[:120]
            assert len(template_csv_text.strip().splitlines()) == 1, template_csv_text[:200]

            with page.expect_download(timeout=20000) as template_xlsx_download:
                page.click('[data-testid="import-template-xlsx"]')
            template_xlsx_name = template_xlsx_download.value.suggested_filename
            template_xlsx_path = os.path.join(template_dir, template_xlsx_name)
            template_xlsx_download.value.save_as(template_xlsx_path)
            assert template_xlsx_name == "mingli-import-template-hanzi.xlsx", template_xlsx_name
            with zipfile.ZipFile(template_xlsx_path) as archive:
                template_sheets = archive.namelist()
                template_data_xml = archive.read("xl/worksheets/sheet1.xml").decode("utf-8")
                template_guide_xml = archive.read("xl/worksheets/sheet2.xml").decode("utf-8")
                template_workbook = archive.read("xl/workbook.xml").decode("utf-8")
                template_shared = (
                    archive.read("xl/sharedStrings.xml").decode("utf-8")
                    if "xl/sharedStrings.xml" in template_sheets
                    else ""
                )
            assert "xl/worksheets/sheet2.xml" in template_sheets
            assert "字段说明" in template_workbook, template_workbook[:300]
            assert template_data_xml.count("<row ") == 1, "XLSX data sheet must be header-only"
            guide_text = template_guide_xml + template_shared
            assert "必填" in guide_text and "高频常用字" in guide_text, guide_text[:300]
            assert "strokeSystems" in (template_data_xml + template_shared)
            note("import templates downloaded", "CSV header-only; XLSX data sheet header-only plus 字段说明 guide sheet")

            # An unfilled template has no data rows and must be refused with a clear error.
            page.set_input_files('[data-testid="import-file"]', template_csv_path)
            page.get_by_role("button", name="预览导入").click()
            page.wait_for_selector('[data-testid="import-preview-error"]', timeout=15000)
            template_error_text = page.locator('[data-testid="import-preview-error"]').inner_text()
            assert "没有数据行" in template_error_text, template_error_text[:300]
            assert page.locator('[data-testid="import-preview-result"]').count() == 0
            note("unfilled import template rejected", "header-only CSV preview -> 422 empty_file; no preview result or batch")
        finally:
            shutil.rmtree(template_dir, ignore_errors=True)

        # Full browser import: upload -> preview with data impact -> apply -> rollback.
        browser_import_dir = tempfile.mkdtemp(prefix="mingli-admin-e2e-")
        browser_import_path = os.path.join(browser_import_dir, "browser-import.csv")
        with open(browser_import_path, "w", encoding="utf-8", newline="") as handle:
            writer = csv.writer(handle, lineterminator="\r\n")
            writer.writerow(["key", "char", "strokeSystems", "categories", "wuxing", "nameUsage", "notes"])
            writer.writerow(
                [
                    "辰",
                    "辰",
                    json.dumps(
                        [
                            {"system": "modern", "strokes": 7, "source": "合成笔画来源（现代规范）"},
                            {"system": "kangxi", "strokes": 7, "source": "合成笔画来源（康熙）"},
                        ],
                        ensure_ascii=False,
                    ),
                    json.dumps(["general"], ensure_ascii=False),
                    json.dumps(
                        [{"method": "shape", "element": "土", "school": "合成测试流派", "source": "合成测试来源", "status": "verified"}],
                        ensure_ascii=False,
                    ),
                    "suitable",
                    "浏览器导入（合成）",
                ]
            )
        try:
            page.select_option('[data-testid="import-dataset"]', "hanzi")
            page.select_option('[data-testid="import-source"]', source_id)
            page.set_input_files('[data-testid="import-file"]', browser_import_path)
            page.get_by_role("button", name="预览导入").click()
            page.wait_for_selector('[data-testid="import-preview-result"]', timeout=15000)
            preview_impact = page.locator('[data-testid="import-data-impact"]')
            expect(preview_impact).to_contain_text("变更前规则影响", timeout=10000)
            expect(preview_impact).to_contain_text("自动重算：否")
            expect(preview_impact).to_contain_text("当前没有规则版本在 dataRefs 中引用该数据集")
            expect(preview_impact).to_contain_text("历史结果引用：暂不可统计")
            expect(preview_impact).to_contain_text("R1 计算引擎不消费基础资料")
            expect(page.locator('[data-testid="preview-summary"]')).to_contain_text("总行数")
            # Regression guard: the server serialises mapping keys in Go's sorted order,
            # so a fresh preview must not be marked stale merely because the file columns
            # are ordered differently.
            assert page.locator('[data-testid="import-stale-warning"]').count() == 0, "fresh preview was reported stale"
            assert page.locator('[data-testid="import-blocked"]').count() == 0, "fresh preview was blocked before apply"
            expect(page.locator(".toast")).to_have_count(0, timeout=12000)
            shot(page, "admin-ui-real-18-browser-import-preview.png")
            note("browser import preview with data impact", "uploaded browser-import.csv -> preview result + dataImpact before apply")
            page.get_by_role("button", name="确认导入").click()
            page.wait_for_selector('[data-testid="import-applied"]', timeout=15000)
            applied_text = page.locator('[data-testid="import-applied"]').inner_text()
            assert "导入已完成" in applied_text and "导入 1 行" in applied_text, applied_text
            page.click('[data-testid="import-applied-detail"]')
            page.wait_for_selector('[data-testid="batch-detail"]', timeout=15000)
            page.click('[data-testid="rollback-open"]')
            page.wait_for_selector('[data-testid="rollback-confirm"]', timeout=10000)
            page.click('[data-testid="rollback-confirm-button"]')
            page.wait_for_selector('[data-testid="rollback-result"]', timeout=15000)
            browser_rollback_text = page.locator('[data-testid="rollback-result"]').inner_text()
            assert "已停用（本批次新建）" in browser_rollback_text and "辰" in browser_rollback_text, browser_rollback_text
            expect(page.locator(".toast")).to_have_count(0, timeout=12000)
            shot(page, "admin-ui-real-19-browser-import-rollback.png")
            note("browser import applied and rolled back", "辰 imported by the browser, then retired with history kept")
            page.locator(".slideover__close").click()
            page.wait_for_selector('[data-testid="rollback-result"]', state="detached", timeout=10000)
        finally:
            shutil.rmtree(browser_import_dir, ignore_errors=True)

        # Browser import with an error row: blocked -> tick skip + change mapping ->
        # stale -> re-preview -> apply (1 applied, 1 skipped) -> rollback.
        error_import_dir = tempfile.mkdtemp(prefix="mingli-admin-e2e-errors-")
        error_import_path = os.path.join(error_import_dir, "browser-import-errors.csv")
        with open(error_import_path, "w", encoding="utf-8", newline="") as handle:
            writer = csv.writer(handle, lineterminator="\r\n")
            writer.writerow(["key", "char", "strokeSystems", "categories", "wuxing", "nameUsage", "notes", "extra"])
            writer.writerow(
                [
                    "宇",
                    "宇",
                    json.dumps(
                        [
                            {"system": "modern", "strokes": 6, "source": "合成笔画来源（现代规范）"},
                            {"system": "kangxi", "strokes": 6, "source": "合成笔画来源（康熙）"},
                        ],
                        ensure_ascii=False,
                    ),
                    json.dumps(["general"], ensure_ascii=False),
                    json.dumps(
                        [{"method": "shape", "element": "土", "school": "合成测试流派", "source": "合成测试来源", "status": "verified"}],
                        ensure_ascii=False,
                    ),
                    "suitable",
                    "浏览器导入错误行流程（合成）",
                    "未映射的附加列",
                ]
            )
            writer.writerow(["甲", "甲", "[]", "[]", "[]", "unknown", "错误行（合成）", "未映射的附加列"])

        try:
            page.select_option('[data-testid="import-dataset"]', "hanzi")
            page.select_option('[data-testid="import-source"]', source_id)
            page.set_input_files('[data-testid="import-file"]', error_import_path)
            page.get_by_role("button", name="预览导入").click()
            page.wait_for_selector('[data-testid="import-preview-result"]', timeout=15000)
            assert page.locator('[data-testid="import-stale-warning"]').count() == 0, "fresh error preview was reported stale"
            expect(page.locator('[data-testid="import-error-warning"]')).to_contain_text("存在 1 行错误", timeout=10000)
            assert page.locator('[data-testid="import-errors"] tbody tr').count() >= 1
            # The error-row report is generated in the browser from the displayed
            # preview; it must not create a batch or need a server round-trip.
            preview_error_rows = page.locator('[data-testid="import-errors"] tbody tr').count()
            error_report_dir = tempfile.mkdtemp(prefix="mingli-admin-e2e-error-report-")
            try:
                with page.expect_download(timeout=20000) as error_report_download:
                    page.click('[data-testid="import-errors-download"]')
                error_report_name = error_report_download.value.suggested_filename
                assert re.fullmatch(r"mingli-import-errors-hanzi-\d{8}T\d{6}Z\.csv", error_report_name), error_report_name
                error_report_path = os.path.join(error_report_dir, error_report_name)
                error_report_download.value.save_as(error_report_path)
                with open(error_report_path, encoding="utf-8", newline="") as report_handle:
                    error_report_rows = list(csv.reader(report_handle))
                assert error_report_rows[0] == ["row", "key", "column", "field", "code", "message"], error_report_rows[0]
                assert len(error_report_rows) - 1 == preview_error_rows, (len(error_report_rows) - 1, preview_error_rows)
                assert error_report_rows[1][0] == "2" and error_report_rows[1][1] == "甲", error_report_rows[1]
                assert error_report_rows[1][3] == "strokeSystems" and error_report_rows[1][4] != "", error_report_rows[1]
                assert "不能为空" in error_report_rows[1][5], error_report_rows[1]
                expect(page.locator(".toast")).to_have_count(0, timeout=12000)
                note(
                    "import error report download",
                    f"{error_report_name}: {preview_error_rows} error entries match the displayed error table; 6-column header",
                )
            finally:
                shutil.rmtree(error_report_dir, ignore_errors=True)
            page.click('[data-testid="import-apply"]')
            expect(page.locator('[data-testid="import-blocked"]')).to_contain_text("1 行错误", timeout=10000)
            assert page.locator('[data-testid="import-applied"]').count() == 0, "blocked import must not create a batch"
            note("browser import blocks error rows", "1 error row -> apply blocked; no batch created")

            # Ticking skip invalidates the preview; editing a mapping keeps it stale.
            page.check('[data-testid="import-skip"]')
            page.wait_for_selector('[data-testid="import-stale-warning"]', timeout=10000)
            # The unmapped "extra" source column is auto-ignored, not rejected.
            expect(page.locator('[data-testid="mapping-extra"]')).to_have_value("")
            page.select_option('[data-testid="mapping-notes"]', "")
            expect(page.locator('[data-testid="mapping-notes"]')).to_have_value("")
            page.click('[data-testid="import-apply"]')
            expect(page.locator('[data-testid="import-blocked"]')).to_contain_text("重新预览", timeout=10000)
            assert page.locator('[data-testid="import-applied"]').count() == 0, "stale preview must not create a batch"

            with page.expect_response(
                lambda response: "/api/v1/admin/data/imports/preview" in response.url,
                timeout=15000,
            ) as re_preview:
                page.get_by_role("button", name="重新预览").click()
            assert re_preview.value.status == 200, re_preview.value.status
            page.wait_for_selector('[data-testid="import-stale-warning"]', state="detached", timeout=10000)
            assert page.locator('[data-testid="import-blocked"]').count() == 0, "re-previewed import should be applicable"
            expect(page.locator('[data-testid="import-skip-notice"]')).to_contain_text("将跳过 1 行错误", timeout=10000)
            expect(page.locator('[data-testid="mapping-notes"]')).to_have_value("")
            assert page.locator('[data-testid="import-errors"] tbody tr').count() >= 1
            expect(page.locator(".toast")).to_have_count(0, timeout=12000)
            shot(page, "admin-ui-real-20-import-error-skip.png")
            page.click('[data-testid="import-apply"]')
            page.wait_for_selector('[data-testid="import-applied"]', timeout=15000)
            applied_text = page.locator('[data-testid="import-applied"]').inner_text()
            assert "导入 1 行" in applied_text and "跳过 1 行" in applied_text, applied_text
            page.click('[data-testid="import-applied-detail"]')
            page.wait_for_selector('[data-testid="batch-detail"]', timeout=15000)
            rows_text = page.locator('[data-testid="batch-rows"]').inner_text()
            assert "宇" in rows_text and "甲" in rows_text and "已写入" in rows_text and "已跳过" in rows_text, rows_text
            # Skipped rows keep their errors in the batch, so the report stays
            # downloadable after the preview itself is gone.
            skipped_report_dir = tempfile.mkdtemp(prefix="mingli-admin-e2e-skipped-report-")
            try:
                with page.expect_download(timeout=20000) as skipped_report_download:
                    page.click('[data-testid="batch-skipped-report"]')
                skipped_report_name = skipped_report_download.value.suggested_filename
                assert re.fullmatch(r"mingli-import-skipped-hanzi-\d{8}T\d{6}Z\.csv", skipped_report_name), skipped_report_name
                skipped_report_path = os.path.join(skipped_report_dir, skipped_report_name)
                skipped_report_download.value.save_as(skipped_report_path)
                with open(skipped_report_path, encoding="utf-8", newline="") as skipped_handle:
                    skipped_report_rows = list(csv.reader(skipped_handle))
                assert skipped_report_rows[0] == ["row", "key", "column", "field", "code", "message"], skipped_report_rows[0]
                assert len(skipped_report_rows) >= 2, skipped_report_rows
                assert all(row[0] == "2" and row[1] == "甲" for row in skipped_report_rows[1:]), skipped_report_rows
                assert skipped_report_rows[1][0] == "2" and skipped_report_rows[1][1] == "甲", skipped_report_rows[1]
                assert any(
                    row[3] == "strokeSystems" and row[4] != "" and "不能为空" in row[5]
                    for row in skipped_report_rows[1:]
                ), skipped_report_rows
                expect(page.locator(".toast")).to_have_count(0, timeout=12000)
                note(
                    "batch skipped-row report download",
                    f"{skipped_report_name}: {len(skipped_report_rows) - 1} persisted error entries for skipped row 2 (甲), including strokeSystems",
                )
            finally:
                shutil.rmtree(skipped_report_dir, ignore_errors=True)
            page.click('[data-testid="rollback-open"]')
            page.wait_for_selector('[data-testid="rollback-confirm"]', timeout=10000)
            page.click('[data-testid="rollback-confirm-button"]')
            page.wait_for_selector('[data-testid="rollback-result"]', timeout=15000)
            error_rollback_text = page.locator('[data-testid="rollback-result"]').inner_text()
            assert "已停用（本批次新建）" in error_rollback_text and "宇" in error_rollback_text, error_rollback_text
            expect(page.locator(".toast")).to_have_count(0, timeout=12000)
            note(
                "browser import skipped error row and rolled back",
                "skip + notes mapping ignored -> re-preview -> applied 1 / skipped 1 -> 宇 retired; extra column ignored",
            )
            page.locator(".slideover__close").click()
            page.wait_for_selector('[data-testid="rollback-result"]', state="detached", timeout=10000)
        finally:
            shutil.rmtree(error_import_dir, ignore_errors=True)

        # Browser export downloads (ADM-03): same-origin GET, active records only.
        page.click('[data-testid="data-tab-records"]')
        page.wait_for_selector('[data-testid="records-table"] tbody tr[data-record-id]', timeout=15000)
        export_dir = tempfile.mkdtemp(prefix="mingli-admin-e2e-export-")
        try:
            with page.expect_download(timeout=20000) as csv_download:
                page.click('[data-testid="export-csv"]')
            csv_name = csv_download.value.suggested_filename
            csv_path = os.path.join(export_dir, csv_name)
            csv_download.value.save_as(csv_path)
            with open(csv_path, encoding="utf-8") as handle:
                csv_text = handle.read()
            assert re.fullmatch(r"reference-hanzi-\d{8}T\d{6}Z\.csv", csv_name), csv_name
            assert csv_text.startswith("key,sourceId,char,"), csv_text[:160]
            assert "明" in csv_text and "地" in csv_text, csv_text[:300]
            assert "辰" not in csv_text and "宇" not in csv_text, csv_text[:300]

            with page.expect_download(timeout=20000) as json_download:
                page.click('[data-testid="export-json"]')
            json_name = json_download.value.suggested_filename
            json_path = os.path.join(export_dir, json_name)
            json_download.value.save_as(json_path)
            with open(json_path, encoding="utf-8") as handle:
                exported = json.load(handle)
            assert re.fullmatch(r"reference-hanzi-\d{8}T\d{6}Z\.json", json_name), json_name
            assert {item["key"] for item in exported} == {"明", "地"}, [item.get("key") for item in exported]
            assert all(item["_meta"]["active"] is True and item["_meta"]["datasetId"] == "hanzi" for item in exported)

            with page.expect_download(timeout=20000) as xlsx_download:
                page.click('[data-testid="export-xlsx"]')
            xlsx_name = xlsx_download.value.suggested_filename
            xlsx_path = os.path.join(export_dir, xlsx_name)
            xlsx_download.value.save_as(xlsx_path)
            assert re.fullmatch(r"reference-hanzi-\d{8}T\d{6}Z\.xlsx", xlsx_name), xlsx_name
            with zipfile.ZipFile(xlsx_path) as archive:
                workbook_text = archive.read("xl/worksheets/sheet1.xml").decode("utf-8")
                if "xl/sharedStrings.xml" in archive.namelist():
                    workbook_text += archive.read("xl/sharedStrings.xml").decode("utf-8")
            assert "明" in workbook_text and "地" in workbook_text, workbook_text[:300]
            assert "辰" not in workbook_text and "宇" not in workbook_text, workbook_text[:300]
            note(
                "browser export downloads",
                "reference-hanzi-*.csv/json/xlsx downloaded in the browser; only active 明/地 exported, inactive 辰/宇 excluded",
            )
        finally:
            shutil.rmtree(export_dir, ignore_errors=True)

        # Sources tab: per-source reference counts must follow record/import changes.
        page.click('[data-testid="data-tab-sources"]')
        page.wait_for_selector('[data-testid="sources-table"]', timeout=15000)
        primary_source_row = page.locator('[data-testid="sources-table"] tbody tr', has_text="Admin UI 合成来源").first
        expect(primary_source_row).to_contain_text("引用 4 条记录", timeout=10000)
        note("sources reference count refreshed after imports", "Admin UI 合成来源 shows 引用 4 条记录 after 明/地/辰/宇")

        # Source form: an authorized source needs licence evidence; then create and edit a second source.
        page.click('[data-testid="source-create"]')
        page.wait_for_selector('[data-testid="source-code"]', timeout=10000)
        page.fill('[data-testid="source-code"]', "ui-synthetic-second")
        page.fill('[data-testid="source-name"]', "Admin UI 二次合成来源")
        page.select_option('[data-testid="source-kind"]', "library")
        page.select_option('[data-testid="source-auth"]', "authorized")
        page.click('[data-testid="source-save"]')
        expect(page.get_by_text("授权状态为“已授权”时必须填写许可名称").first).to_be_visible(timeout=10000)
        expect(page.get_by_text("已授权来源必须填写许可链接，或在备注中写明授权依据").first).to_be_visible(timeout=10000)
        assert page.locator('[data-testid="source-form-error"]').count() == 0, "local source gate must not call the API"
        shot(page, "admin-ui-real-21-source-form-gate.png")
        page.fill('[data-testid="source-licenseName"]', "CC BY 4.0 (synthetic second)")
        page.fill('[data-testid="source-licenseUrl"]', "license.example.test")
        page.click('[data-testid="source-save"]')
        expect(page.get_by_text("许可链接需以 http:// 或 https:// 开头").first).to_be_visible(timeout=10000)
        page.fill('[data-testid="source-licenseUrl"]', "https://example.test/synthetic-license-2")
        page.fill('[data-testid="source-publisher"]', "R1 验收测试（合成）")
        page.fill('[data-testid="source-version"]', "synthetic-v2")
        page.fill('[data-testid="source-notes"]', "仅用于来源表单浏览器验收的合成来源")
        page.click('[data-testid="source-save"]')
        page.wait_for_selector('[data-testid="source-code"]', state="detached", timeout=15000)
        second_source_row = page.locator('[data-testid="sources-table"] tbody tr', has_text="Admin UI 二次合成来源")
        second_source_row.wait_for(state="visible", timeout=15000)
        second_source_text = second_source_row.inner_text()
        assert "ui-synthetic-second" in second_source_text, second_source_text
        assert "已授权" in second_source_text and "CC BY 4.0 (synthetic second)" in second_source_text, second_source_text
        assert "引用 0 条记录" in second_source_text and "synthetic-v2" in second_source_text, second_source_text

        second_source_row.get_by_role("button", name="编辑").click()
        page.wait_for_selector('[data-testid="source-code"]', timeout=10000)
        assert page.locator('[data-testid="source-code"]').is_disabled(), "source code must be immutable in edit"
        page.fill('[data-testid="source-licenseName"]', "CC BY 4.0 (synthetic second, updated)")
        page.fill('[data-testid="source-version"]', "synthetic-v2.1")
        page.click('[data-testid="source-save"]')
        page.wait_for_selector('[data-testid="source-code"]', state="detached", timeout=15000)
        expect(second_source_row).to_contain_text("CC BY 4.0 (synthetic second, updated)", timeout=10000)
        expect(second_source_row).to_contain_text("synthetic-v2.1")
        expect(second_source_row).to_contain_text("已授权")
        assert "ui-synthetic-second" in second_source_row.inner_text()
        note(
            "source form gates authorized and creates/edits through browser",
            "missing licence evidence and invalid URL blocked locally; ui-synthetic second created, code disabled on edit, licence/version updated",
        )

        # Record lifecycle: retire then reactivate 地 through the detail drawer.
        page.click('[data-testid="data-tab-records"]')
        page.wait_for_selector('[data-testid="records-table"] tbody tr[data-record-id]', timeout=15000)
        page.locator('[data-testid="records-table"] tbody tr[data-record-id]', has_text="地").first.get_by_role(
            "button", name="查看"
        ).click()
        page.wait_for_selector('[data-testid="record-detail"]', timeout=15000)
        # The version history shows field-level changes against the previous version.
        expect(page.locator('[data-testid="record-history"]')).to_contain_text("notes 修改", timeout=10000)
        expect(page.locator('[data-testid="record-history"]')).to_contain_text("查看字段变化值", timeout=10000)
        expect(page.locator(".detail-head__version")).to_have_text("v3", timeout=10000)
        page.click('[data-testid="record-retire"]')
        expect(page.locator(".detail-head__badges")).to_contain_text("已停用", timeout=10000)
        expect(page.locator(".detail-head__version")).to_have_text("v4", timeout=10000)
        expect(page.locator('[data-testid="record-reactivate"]')).to_be_visible()
        expect(page.locator(".toast")).to_have_count(0, timeout=12000)
        shot(page, "admin-ui-real-22-record-retired.png")
        page.click('[data-testid="record-reactivate"]')
        expect(page.locator(".detail-head__badges")).to_contain_text("已启用", timeout=10000)
        expect(page.locator(".detail-head__version")).to_have_text("v5", timeout=10000)
        expect(page.locator('[data-testid="record-retire"]')).to_be_visible()
        note("record retire and reactivate append immutable versions", "地 v3 -> v4 已停用 -> v5 已启用, history kept")
        page.locator(".slideover__close").click()
        page.wait_for_selector('[data-testid="record-detail"]', state="detached", timeout=10000)

        # JSON and XLSX import previews: format parsing, auto mapping and row checks.
        format_dir = tempfile.mkdtemp(prefix="mingli-admin-e2e-formats-")
        try:
            json_record = {
                "key": "云",
                "char": "云",
                "strokeSystems": [
                    {"system": "modern", "strokes": 4, "source": "合成笔画来源（现代规范）"},
                    {"system": "kangxi", "strokes": 4, "source": "合成笔画来源（康熙）"},
                ],
                "categories": ["general"],
                "wuxing": [
                    {"method": "shape", "element": "水", "school": "合成测试流派", "source": "合成测试来源", "status": "verified"}
                ],
                "nameUsage": "suitable",
                "notes": "JSON 格式预览（合成）",
            }
            json_path = os.path.join(format_dir, "browser-format.json")
            with open(json_path, "w", encoding="utf-8") as handle:
                json.dump([json_record], handle, ensure_ascii=False)

            workbook = openpyxl.Workbook()
            sheet = workbook.active
            sheet.title = "data"
            sheet.append(["key", "char", "strokeSystems", "categories", "wuxing", "nameUsage", "notes"])
            sheet.append(
                [
                    "星",
                    "星",
                    json.dumps(
                        [
                            {"system": "modern", "strokes": 9, "source": "合成笔画来源（现代规范）"},
                            {"system": "kangxi", "strokes": 9, "source": "合成笔画来源（康熙）"},
                        ],
                        ensure_ascii=False,
                    ),
                    json.dumps(["general"], ensure_ascii=False),
                    json.dumps(
                        [{"method": "shape", "element": "火", "school": "合成测试流派", "source": "合成测试来源", "status": "verified"}],
                        ensure_ascii=False,
                    ),
                    "suitable",
                    "XLSX 格式预览（合成）",
                ]
            )
            xlsx_path = os.path.join(format_dir, "browser-format.xlsx")
            workbook.save(xlsx_path)

            page.click('[data-testid="data-tab-imports"]')
            page.wait_for_selector('[data-testid="batches-table"] tbody tr[data-batch-id]', timeout=15000)
            page.select_option('[data-testid="import-dataset"]', "hanzi")
            page.select_option('[data-testid="import-source"]', source_id)

            page.set_input_files('[data-testid="import-file"]', json_path)
            page.get_by_role("button", name="预览导入").click()
            page.wait_for_selector('[data-testid="import-preview-result"]', timeout=15000)
            expect(page.locator('[data-testid="import-preview-result"]')).to_contain_text("browser-format.json", timeout=10000)
            expect(page.locator('[data-testid="preview-summary"]')).to_contain_text("总行数")
            expect(page.locator('[data-testid="import-rows"]')).to_contain_text("云", timeout=10000)
            expect(page.locator('[data-testid="mapping-key"]')).to_have_value("key")
            expect(page.locator('[data-testid="mapping-strokeSystems"]')).to_have_value("strokeSystems")
            expect(page.locator('[data-testid="import-error-warning"]')).to_have_count(0)
            expect(page.locator('[data-testid="import-data-impact"]')).to_contain_text("变更前规则影响")

            # A new file clears the preview, so the button reads 预览导入 again.
            page.set_input_files('[data-testid="import-file"]', xlsx_path)
            with page.expect_response(
                lambda response: "/api/v1/admin/data/imports/preview" in response.url,
                timeout=15000,
            ) as xlsx_preview:
                page.get_by_role("button", name="预览导入").click()
            assert xlsx_preview.value.status == 200, xlsx_preview.value.status
            expect(page.locator('[data-testid="import-preview-result"]')).to_contain_text("browser-format.xlsx", timeout=10000)
            expect(page.locator('[data-testid="preview-summary"]')).to_contain_text("总行数")
            expect(page.locator('[data-testid="import-rows"]')).to_contain_text("星", timeout=10000)
            expect(page.locator('[data-testid="mapping-key"]')).to_have_value("key")
            expect(page.locator('[data-testid="mapping-strokeSystems"]')).to_have_value("strokeSystems")
            expect(page.locator('[data-testid="import-error-warning"]')).to_have_count(0)
            expect(page.locator('[data-testid="import-data-impact"]')).to_contain_text("变更前规则影响")
            expect(page.locator('[data-testid="batches-table"] tbody tr[data-batch-id]')).to_have_count(3, timeout=10000)
            expect(page.locator(".toast")).to_have_count(0, timeout=12000)
            shot(page, "admin-ui-real-24-json-xlsx-import-preview.png")
            note(
                "JSON and XLSX import previews",
                "browser-format.json (云) and browser-format.xlsx (星) auto-mapped with 0 error rows; no batch created (previews only)",
            )
        finally:
            shutil.rmtree(format_dir, ignore_errors=True)

        # ---------------- Rules page: create -> submit -> validate -> self-review error ----------------
        page.locator(".nav-item", has_text="规则与验证").click()
        page.wait_for_selector('[data-testid="rules-list-panel"]', timeout=15000)
        page.wait_for_selector('[data-testid="rules-table"] tbody tr[data-rule-id]', timeout=15000)
        list_text = page.locator('[data-testid="rules-table"]').inner_text()
        assert "sample.formula" in list_text and "Admin UI 合成规则" in list_text, list_text[:500]
        expect(page.locator('[data-testid="rules-runtime-note"]')).to_contain_text("不会改变当前计算结果")
        shot(page, "admin-ui-real-05-rules-list.png")
        note("rules list rendered", "sample.formula real backend rows; R1 engine boundary note visible")

        page.click('[data-testid="rule-create"]')
        page.wait_for_selector('[data-testid="rule-ruleKey"]', timeout=10000)
        page.fill('[data-testid="rule-ruleKey"]', "sample.formula")
        page.fill('[data-testid="rule-name"]', RULE_NAME)
        page.select_option('[data-testid="rule-module"]', "sample")
        page.fill('[data-testid="rule-version"]', RULE_VERSION)
        page.fill('[data-testid="rule-scope"]', "sample")
        # Invalid params first: the inline error must block the request.
        page.fill('[data-testid="rule-params"]', "[]")
        page.click('[data-testid="rule-save"]')
        page.wait_for_selector('[data-testid="rule-params-error"]', timeout=10000)
        assert "JSON 对象" in page.locator('[data-testid="rule-params-error"]').inner_text()
        page.fill('[data-testid="rule-params"]', '{"multiplier": 4}')
        page.fill('[data-testid="rule-dataRefs"]', "sample")
        page.fill('[data-testid="rule-affectedFields"]', "sample.result")
        page.fill('[data-testid="rule-changeNote"]', "浏览器合成验证草稿")
        page.click('[data-testid="rule-save"]')
        row = page.locator('[data-testid="rules-table"] tbody tr', has_text=RULE_NAME)
        row.wait_for(state="visible", timeout=15000)
        assert RULE_VERSION in row.inner_text(), row.inner_text()
        shot(page, "admin-ui-real-06-rule-created.png")
        note("draft created through real API", f"{RULE_NAME} v{RULE_VERSION}")

        row.get_by_role("button", name="查看").click()
        page.wait_for_selector('[data-testid="rule-detail"]', timeout=15000)
        page.wait_for_selector('[data-testid="rule-submit"]', timeout=10000)
        expect(page.locator('[data-testid="rule-params-not-consumed"]')).to_contain_text("尚未读取上述参数")
        # The drawer compares the displayed version with its preceding semantic
        # version within the same ruleKey (1.0.4 vs the seeded 1.0.1 draft).
        page.wait_for_selector('[data-testid="rule-version-diff-previous"]', timeout=15000)
        assert "上一版本 v1.0.1" in page.locator('[data-testid="rule-version-diff-previous"]').inner_text()
        param_diff_text = page.locator('[data-testid="rule-param-diff"]').inner_text()
        assert "multiplier" in param_diff_text and "新增" in param_diff_text, param_diff_text
        assert "formula" in param_diff_text and "移除" in param_diff_text, param_diff_text
        meta_diff_text = page.locator('[data-testid="rule-meta-diff"]').inner_text()
        assert "名称" in meta_diff_text and "引用数据集" in meta_diff_text, meta_diff_text
        expect(page.locator(".toast")).to_have_count(0, timeout=12000)
        page.locator('[data-testid="rule-version-diff"]').scroll_into_view_if_needed()
        page.wait_for_timeout(250)
        shot(page, "admin-ui-real-26-rule-version-diff.png")
        note(
            "rule version diff shown",
            "1.0.4 vs previous 1.0.1: multiplier added, formula/note removed, governance fields changed",
        )
        page.click('[data-testid="rule-submit"]')
        page.wait_for_selector('[data-testid="rule-run-validation"]', timeout=15000)
        note("draft submitted", "status in_review")

        # gate closed before validation
        gate = page.locator('[data-testid="validation-gate"]')
        expect(gate).to_contain_text("尚未满足发布门禁", timeout=10000)
        assert page.locator('[data-testid="rule-approve"]').is_disabled()
        shot(page, "admin-ui-real-07-in-review-gate-closed.png")

        page.click('[data-testid="rule-run-validation"]')
        page.wait_for_selector('[data-testid="validation-cases"]', timeout=20000)
        expect(gate).to_contain_text("验证门禁已满足", timeout=15000)
        cases_text = page.locator('[data-testid="validation-cases"]').inner_text()
        assert "S-01" in cases_text and "通过" in cases_text, cases_text[:400]
        assert not page.locator('[data-testid="rule-approve"]').is_disabled()
        shot(page, "admin-ui-real-08-validation-passed.png")
        note("validation run from detail", "3/3 passed; gate open; cases shown")

        # approve without note -> inline validation; with note -> backend self-review 403 surfaced
        page.click('[data-testid="rule-approve"]')
        page.wait_for_selector('[data-testid="rule-review-note-error"]', timeout=10000)
        assert "审核备注" in page.locator('[data-testid="rule-review-note-error"]').inner_text()
        page.fill('[data-testid="rule-review-note"]', "浏览器端自审测试")
        page.click('[data-testid="rule-approve"]')
        page.wait_for_selector('[data-testid="rule-action-error"]', timeout=15000)
        err_text = page.locator('[data-testid="rule-action-error"]').inner_text()
        assert "403" not in err_text or "forbidden" in err_text or "审核" in err_text, err_text
        assert "创建人" in err_text or "提交人" in err_text or "审核" in err_text, err_text
        shot(page, "admin-ui-real-09-self-review-error.png")
        note("self-review rejected by backend and surfaced", err_text.replace("\n", " | ")[:180])
        page.locator(".slideover__close").click()
        page.wait_for_selector('[data-testid="rule-detail"]', state="detached", timeout=10000)

        # ---------------- Second admin approves ----------------
        page.click(".sidebar-logout")
        page.wait_for_selector('[data-testid="login-email"]', timeout=15000)
        login(page, REVIEWER_EMAIL, REVIEWER_PASSWORD)
        page.locator(".nav-item", has_text="规则与验证").click()
        page.wait_for_selector('[data-testid="rules-list-panel"]', timeout=15000)
        row2 = page.locator('[data-testid="rules-table"] tbody tr', has_text=RULE_NAME)
        row2.wait_for(state="visible", timeout=15000)
        assert "待审核" in row2.inner_text(), row2.inner_text()
        row2.get_by_role("button", name="查看").click()
        page.wait_for_selector('[data-testid="rule-detail"]', timeout=15000)
        page.wait_for_selector('[data-testid="rule-run-validation"]', timeout=15000)
        gate2 = page.locator('[data-testid="validation-gate"]')
        expect(gate2).to_contain_text("验证门禁已满足", timeout=15000)
        assert not page.locator('[data-testid="rule-approve"]').is_disabled()
        page.fill('[data-testid="rule-review-note"]', "第二位管理员浏览器验证通过，准予发布")
        page.click('[data-testid="rule-approve"]')
        expect(page.locator('[data-testid="rule-detail"]')).to_contain_text("已发布", timeout=20000)
        page.wait_for_selector('[data-testid="retire-open"]', timeout=15000)
        note("second admin approved through UI", "status published")

        # impact analysis on the published rule
        page.click('[data-testid="rule-impact-toggle"]')
        page.wait_for_selector('[data-testid="impact-panel"]', timeout=15000)
        page.wait_for_selector('[data-testid="impact-note"]', timeout=15000)
        impact_text = page.locator('[data-testid="impact-panel"]').inner_text()
        assert "历史结果只读" in impact_text, impact_text[:300]
        assert "false（不自动重算）" in impact_text, impact_text[:300]
        assert "同 ruleKey 当前发布版本" in impact_text, impact_text[:300]
        assert "本版本引用" in impact_text and "同 ruleKey 全部版本引用" in impact_text, impact_text[:400]
        shot(page, "admin-ui-real-10-published-impact.png")
        note("impact analysis rendered on published rule", "autoRecompute=false + history counts + currentPublished")

        # Retire the published version, then draft a rollback from the retired one.
        page.click('[data-testid="retire-open"]')
        page.wait_for_selector('[data-testid="retire-confirm-box"]', timeout=10000)
        page.click('[data-testid="retire-confirm"]')
        page.wait_for_selector('[data-testid="retire-note-error"]', timeout=10000)
        assert "停用备注" in page.locator('[data-testid="retire-note-error"]').inner_text()
        page.fill('[data-testid="retire-note"]', "浏览器验证停用已发布版本（合成）")
        page.click('[data-testid="retire-confirm"]')
        expect(page.locator('[data-testid="rule-detail"]')).to_contain_text("已停用", timeout=15000)
        assert page.locator('[data-testid="retire-box"]').count() == 0, "retired version must not offer retire again"
        expect(page.locator('[data-testid="rule-lifecycle"]')).to_contain_text(
            "浏览器验证停用已发布版本（合成）", timeout=10000
        )
        expect(page.locator('[data-testid="rule-rollback-box"]')).to_be_visible()
        note("rule retired through browser", "published 1.0.4 -> 已停用; retire note required; rollback box still available")

        page.click('[data-testid="rollback-open"]')
        page.wait_for_selector('[data-testid="rollback-confirm-box"]', timeout=10000)
        page.click('[data-testid="rollback-confirm"]')
        page.wait_for_selector('[data-testid="rollback-note-error"]', timeout=10000)
        assert "回滚备注" in page.locator('[data-testid="rollback-note-error"]').inner_text()
        page.fill('[data-testid="rollback-note"]', "浏览器验证：基于已停用 v1.0.4 起草回滚草稿（合成）")
        page.click('[data-testid="rollback-confirm"]')
        page.wait_for_selector('[data-testid="rule-detail"]', state="detached", timeout=15000)
        page.wait_for_selector('[data-testid="rules-table"] tbody tr[data-rule-id]', timeout=15000)
        new_draft_row = page.locator('[data-testid="rules-table"] tbody tr', has_text=RULE_NAME).filter(has_text="1.0.5")
        new_draft_row.wait_for(state="visible", timeout=15000)
        assert "草稿" in new_draft_row.inner_text(), new_draft_row.inner_text()
        retired_row = page.locator('[data-testid="rules-table"] tbody tr', has_text=RULE_NAME).filter(has_text="1.0.4")
        assert "已停用" in retired_row.inner_text(), retired_row.inner_text()

        new_draft_row.get_by_role("button", name="查看").click()
        page.wait_for_selector('[data-testid="rule-detail"]', timeout=15000)
        page.wait_for_selector('[data-testid="rule-version-diff-previous"]', timeout=15000)
        assert "上一版本 v1.0.4" in page.locator('[data-testid="rule-version-diff-previous"]').inner_text()
        expect(page.locator('[data-testid="rule-version-diff-same"]')).to_contain_text(
            "参数与治理字段与上一版本相同", timeout=10000
        )
        params_text = page.locator('[data-testid="rule-params-view"]').inner_text()
        assert "multiplier" in params_text and "4" in params_text, params_text[:200]
        expect(page.locator('[data-testid="rule-detail"]')).to_contain_text("草稿", timeout=10000)
        expect(page.locator(".toast")).to_have_count(0, timeout=12000)
        shot(page, "admin-ui-real-23-rule-rollback-draft.png")
        note(
            "rollback draft created from retired version",
            "1.0.5 draft copies multiplier=4 and stays unpublished; 1.0.4 remains 已停用",
        )
        page.locator(".slideover__close").click()
        page.wait_for_selector('[data-testid="rule-detail"]', state="detached", timeout=10000)

        # ---------------- Validation centre ----------------
        page.click('[data-testid="rules-tab-validations"]')
        page.wait_for_selector('[data-testid="validation-categories"]', timeout=15000)
        page.wait_for_selector('[data-testid="runs-table"] tbody tr[data-run-id]', timeout=15000)
        cats = page.locator('[data-testid="validation-categories"]').inner_text()
        assert "可运行" in cats and "规划中" in cats and "八字排盘" in cats, cats[:400]
        algos = page.locator('[data-testid="algorithms-list"]').inner_text()
        assert "github.com/6tail/lunar-go@v1.4.9" in algos, algos[:400]
        assert "result = value * 3 + 7" in algos, algos[:400]
        expect(page.locator('[data-testid="validation-runtime-note"]')).to_contain_text("尚未参与计算")
        runs_text = page.locator('[data-testid="runs-table"]').inner_text()
        assert "通过" in runs_text and "sample" in runs_text, runs_text[:400]
        page.wait_for_selector('[data-testid="run-cases"]', timeout=15000)
        result_text = page.locator('[data-testid="run-result"]').inner_text()
        assert "S-01" in result_text and "expected" not in result_text.lower()[:0], result_text[:300]
        shot(page, "admin-ui-real-11-validation-center.png")
        note("validation centre rendered", "algorithms + categories + run history + case results + R1 boundary note")

        # Run the calendar golden suite from the validation centre. This covers C-09
        # (canonical winter solstice name and local dates) through the real UI/API/DB.
        page.select_option('[data-testid="run-category"]', "calendar")
        expect(page.locator('[data-testid="run-algorithmVersion"]')).to_have_value("0.1.0", timeout=10000)
        with page.expect_response(
            lambda response: "/api/v1/admin/rules/validations/run" in response.url
            and response.request.method == "POST",
            timeout=20000,
        ) as calendar_run_response:
            page.click('[data-testid="run-submit"]')
        assert calendar_run_response.value.status == 201, calendar_run_response.value.status
        expect(page.locator('[data-testid="run-result"]')).to_contain_text("通过 9/9", timeout=20000)
        expect(page.locator('[data-testid="run-cases"] tbody tr')).to_have_count(9, timeout=15000)
        c09_row = page.locator('[data-testid="run-cases"] tbody tr', has_text="C-09")
        expect(c09_row).to_contain_text("冬至规范名称与当地日期", timeout=10000)
        expect(c09_row).to_contain_text("冬至", timeout=10000)
        expect(page.locator(".toast")).to_have_count(0, timeout=10000)
        # The run-case table scrolls inside a max-height container, so capture a
        # viewport overview plus the C-09 row itself (rather than a full-page
        # screenshot that would clip rows C-05..C-09).
        page.locator('[data-testid="run-result"]').scroll_into_view_if_needed()
        page.wait_for_timeout(300)
        page.screenshot(path=os.path.join(SHOT_DIR, "r1-admin-ui-real-16-calendar-validation.png"), full_page=False)
        c09_row.scroll_into_view_if_needed()
        page.wait_for_timeout(200)
        c09_row.screenshot(path=os.path.join(SHOT_DIR, "r1-admin-ui-real-17-calendar-c09.png"))
        note("calendar golden suite run from UI", "9/9 passed; C-09 canonical winter solstice name and local dates shown")

        # ---------------- Audit log filters (ADM-12) ----------------
        page.locator(".nav-item", has_text="审计日志").click()
        page.get_by_role("heading", name="审计日志", exact=True).wait_for()
        page.wait_for_selector('[data-testid="audit-filter-form"]', timeout=15000)
        page.wait_for_selector('.audit-table tbody tr[data-audit-action="data.record.reviewed"]', timeout=15000)
        expect(page.locator('.audit-table tr[data-audit-action="data.record.reviewed"]').first).to_contain_text("审核资料记录")
        expect(page.locator('.audit-table tr[data-audit-action="rule.published"]').first).to_contain_text("发布规则版本")
        expect(page.locator('.audit-table tr[data-audit-action="data.record.reviewed"]').first).to_contain_text("资料记录")
        note("audit labels include R1 data and rule actions", "data.record.reviewed -> 审核资料记录; rule.published -> 发布规则版本")

        page.fill('[data-testid="audit-filter-action"]', "rule.")
        page.select_option('[data-testid="audit-filter-resource"]', "rule_version")
        page.select_option('[data-testid="audit-filter-result"]', "success")
        page.fill('[data-testid="audit-filter-actor"]', "reviewer2@example.test")
        page.fill('[data-testid="audit-filter-from"]', AUDIT_RANGE_FROM)
        page.fill('[data-testid="audit-filter-to"]', AUDIT_RANGE_TO)
        with page.expect_response(
            lambda response: "/api/v1/admin/audit-logs" in response.url and "action=rule." in response.url,
            timeout=15000,
        ) as filter_response:
            page.click('[data-testid="audit-apply-filters"]')
        assert filter_response.value.status == 200, filter_response.value.status
        page.wait_for_selector('[data-testid="audit-filter-summary"]', timeout=15000)
        expect(page.locator('[data-testid="audit-total"]')).to_contain_text("筛选后共", timeout=15000)
        summary = page.locator('[data-testid="audit-filter-summary"]').inner_text()
        assert "动作含“rule.”" in summary and "资源：规则版本" in summary, summary
        assert "结果：成功" in summary and "操作者含“reviewer2@example.test”" in summary, summary
        assert f"日期：{AUDIT_RANGE_FROM} 至 {AUDIT_RANGE_TO}" in summary, summary
        expect(page.locator('.audit-table tr[data-audit-action]:not([data-audit-action^="rule."])')).to_have_count(0, timeout=15000)
        page.wait_for_selector('.audit-table tbody tr[data-audit-action="rule.published"]', timeout=15000)
        assert page.locator('.audit-table tr[data-audit-action]').count() >= 1
        assert page.locator('.audit-table tr[data-audit-action]:not([data-audit-action^="rule."])').count() == 0
        assert page.locator('.audit-table tr[data-audit-action="data.record.reviewed"]').count() == 0
        # Let transient publish/login toasts auto-dismiss so the audit evidence is unobstructed.
        expect(page.locator(".toast")).to_have_count(0, timeout=10000)
        shot(page, "admin-ui-real-14-audit-filters.png")
        note(
            "audit filters applied through UI",
            f"action=rule. + resource=rule_version + result=success + actor=reviewer2 + local dates {AUDIT_RANGE_FROM}..{AUDIT_RANGE_TO}; only matching rows returned",
        )

        # Local validation rejects malformed action input without discarding the current rows.
        page.fill('[data-testid="audit-filter-action"]', "bad action")
        page.click('[data-testid="audit-apply-filters"]')
        page.wait_for_selector('[data-testid="audit-filter-error"]', timeout=10000)
        assert "动作代码仅支持" in page.locator('[data-testid="audit-filter-error"]').inner_text()
        assert page.locator('.audit-table tr[data-audit-action="rule.published"]').count() >= 1
        note("invalid audit filter rejected locally", "malformed action kept previous filtered rows")

        page.click('[data-testid="audit-reset-filters"]')
        page.wait_for_selector('[data-testid="audit-filter-summary"]', state="detached", timeout=15000)
        page.wait_for_selector('.audit-table tbody tr[data-audit-action="data.record.reviewed"]', timeout=15000)
        expect(page.locator('[data-testid="audit-total"]')).to_contain_text("共", timeout=15000)
        assert page.locator('.audit-table tr[data-audit-action^="rule."]').count() >= 1
        note("audit filters reset", "unfiltered rows include data and rule actions again")

        # The filter bar collapses to full-width controls at 390px without body overflow.
        page.set_viewport_size({"width": 390, "height": 900})
        page.wait_for_timeout(300)
        overflow = page.evaluate("document.documentElement.scrollWidth - window.innerWidth")
        assert overflow <= 1, f"audit mobile horizontal overflow: {overflow}px"
        mobile_action = page.locator('[data-testid="audit-filter-action"]')
        mobile_resource = page.locator('[data-testid="audit-filter-resource"]')
        assert mobile_action.is_visible() and mobile_resource.is_visible()
        shot(page, "admin-ui-real-15-audit-filters-mobile.png")
        note("audit filter bar responsive at 390px", f"scrollWidth - innerWidth = {overflow}px")

        # Trace one request: the request ID shown in the table must find every
        # audit row written by that request, even when typed in upper case.
        page.set_viewport_size({"width": 1440, "height": 1000})
        page.wait_for_timeout(200)
        unfiltered_total_text = page.locator('[data-testid="audit-total"]').inner_text()
        unfiltered_match = re.search(r"共\s*([0-9,]+)\s*条", unfiltered_total_text)
        assert unfiltered_match is not None, unfiltered_total_text
        unfiltered_total = int(unfiltered_match.group(1).replace(",", ""))
        row_request_ids = [
            text.strip()
            for text in page.locator('.audit-table tbody tr[data-audit-action] code.request-id').all_inner_texts()
        ]
        target_request_id = next((text for text in row_request_ids if text not in ("", "—")), "")
        assert target_request_id != "", row_request_ids[:5]
        page.fill('[data-testid="audit-filter-requestId"]', target_request_id.upper())
        with page.expect_response(
            lambda response: "/api/v1/admin/audit-logs" in response.url and "requestId=" in response.url,
            timeout=15000,
        ) as request_filter_response:
            page.click('[data-testid="audit-apply-filters"]')
        assert request_filter_response.value.status == 200, request_filter_response.value.status
        page.wait_for_selector('[data-testid="audit-filter-summary"]', timeout=15000)
        expect(page.locator('[data-testid="audit-total"]')).to_contain_text("筛选后共", timeout=15000)
        request_summary = page.locator('[data-testid="audit-filter-summary"]').inner_text()
        assert f"请求编号：{target_request_id}" in request_summary, request_summary
        assert "动作含" not in request_summary and "日期：" not in request_summary, request_summary
        filtered_total_text = page.locator('[data-testid="audit-total"]').inner_text()
        filtered_match = re.search(r"筛选后共\s*([0-9,]+)\s*条", filtered_total_text)
        assert filtered_match is not None, filtered_total_text
        filtered_total = int(filtered_match.group(1).replace(",", ""))
        assert 1 <= filtered_total < unfiltered_total, (filtered_total, unfiltered_total)
        shown_request_ids = [
            text.strip()
            for text in page.locator('.audit-table tbody tr[data-audit-action] code.request-id').all_inner_texts()
        ]
        assert len(shown_request_ids) == filtered_total, (shown_request_ids, filtered_total)
        assert all(text.lower() == target_request_id.lower() for text in shown_request_ids), shown_request_ids
        shot(page, "admin-ui-real-25-audit-request-id.png")
        note(
            "audit requestId filter",
            f"requestId {target_request_id} (entered upper-case) returned {filtered_total} of {unfiltered_total} rows; every shown row shares it",
        )

        page.click('[data-testid="audit-reset-filters"]')
        page.wait_for_selector('[data-testid="audit-filter-summary"]', state="detached", timeout=15000)
        page.wait_for_selector('.audit-table tbody tr[data-audit-action="data.record.reviewed"]', timeout=15000)
        expect(page.locator('[data-testid="audit-total"]')).to_contain_text("共", timeout=15000)
        assert page.locator('[data-testid="audit-filter-requestId"]').input_value() == ""
        note("audit requestId filter reset", "request ID filter cleared and unfiltered rows restored")

        # Export the unfiltered audit CSV after all filtered-view assertions so the
        # export's own audit.exported row cannot shift earlier list contents.
        page.set_viewport_size({"width": 1440, "height": 1000})
        page.wait_for_timeout(200)
        total_text = page.locator('[data-testid="audit-total"]').inner_text()
        total_match = re.search(r"共\s*([0-9,]+)\s*条", total_text)
        assert total_match is not None, total_text
        displayed_total = int(total_match.group(1).replace(",", ""))
        audit_dir = tempfile.mkdtemp(prefix="mingli-admin-e2e-audit-")
        try:
            with page.expect_download(timeout=20000) as audit_download:
                page.click('[data-testid="audit-export"]')
            audit_name = audit_download.value.suggested_filename
            audit_path = os.path.join(audit_dir, audit_name)
            audit_download.value.save_as(audit_path)
            with open(audit_path, "rb") as binary_handle:
                audit_file_sha256 = hashlib.sha256(binary_handle.read()).hexdigest()
            audit_file_bytes = os.path.getsize(audit_path)
            assert re.fullmatch(r"mingli-audit-logs-\d{8}T\d{6}Z\.csv", audit_name), audit_name
            with open(audit_path, encoding="utf-8", newline="") as handle:
                audit_rows = list(csv.reader(handle))
            assert audit_rows[0] == [
                "id", "created_at", "action", "actor_user_id", "actor_email",
                "resource_type", "resource_id", "result", "request_id", "ip", "details_json",
            ], audit_rows[0]
            assert len(audit_rows) - 1 == displayed_total, (len(audit_rows), displayed_total)
            exported_actions = {row[2] for row in audit_rows[1:]}
            assert "data.record.reviewed" in exported_actions and "rule.published" in exported_actions
            expect(page.locator(".toast")).to_have_count(0, timeout=12000)
            note(
                "audit CSV export",
                f"{audit_name}: {displayed_total} data rows match the displayed unfiltered total; 11-column header",
            )
        finally:
            shutil.rmtree(audit_dir, ignore_errors=True)

        # The digest recorded in the audit.exported event must match the exact
        # bytes the operator downloaded, so exported evidence can be verified.
        page.fill('[data-testid="audit-filter-action"]', "audit.exported")
        with page.expect_response(
            lambda response: "/api/v1/admin/audit-logs" in response.url and "action=audit.exported" in response.url,
            timeout=15000,
        ) as exported_filter_response:
            page.click('[data-testid="audit-apply-filters"]')
        assert exported_filter_response.value.status == 200, exported_filter_response.value.status
        page.wait_for_selector('[data-testid="audit-filter-summary"]', timeout=15000)
        expect(page.locator('[data-testid="audit-total"]')).to_contain_text("筛选后共", timeout=15000)
        export_row = page.locator('.audit-table tr[data-audit-action="audit.exported"]').first
        export_row.wait_for(state="visible", timeout=15000)
        export_row.locator("button.details-toggle").click()
        page.wait_for_selector(".audit-table tr.details-row .audit-details", timeout=15000)
        export_details_text = page.locator(".audit-table tr.details-row .audit-details").first.inner_text()
        assert '"sha256": "' + audit_file_sha256 + '"' in export_details_text, export_details_text[:400]
        assert '"rows": ' + str(displayed_total) in export_details_text, export_details_text[:400]
        assert '"bytes": ' + str(audit_file_bytes) in export_details_text, export_details_text[:400]
        shot(page, "admin-ui-real-27-audit-export-integrity.png")
        note(
            "audit export integrity digest",
            f"SHA-256 {audit_file_sha256[:16]}… matches audit.exported details; rows={displayed_total}, bytes={audit_file_bytes}",
        )

        browser.close()

    # The unfilled-template preview intentionally triggers exactly one 422. Keep
    # that allowance narrow: any other 422 count is still reported as unexpected.
    template_422_count = sum(1 for item in console_errors if "status of 422" in item)
    unexpected = [
        item
        for item in console_errors
        if "status of 401" not in item and "status of 403" not in item and "status of 422" not in item
    ]
    if template_422_count != 1:
        unexpected.append(
            f"expected exactly one 422 console message from the unfilled import template preview, got {template_422_count}"
        )
    output = {
        "ok": len(unexpected) == 0,
        "base": BASE,
        "steps": results,
        "consoleErrors": console_errors,
        "expectedConsoleErrors": {
            "401": "initial admin session probe before login",
            "403": "intentional self-review attempt rejected by backend",
            "422": "intentional preview of an unfilled import template rejected as empty_file (exactly one expected)",
        },
        "unexpectedConsoleErrors": unexpected,
    }
    with open(RESULT_PATH, "w", encoding="utf-8") as handle:
        json.dump(output, handle, ensure_ascii=False, indent=2)
    print("RESULT " + json.dumps(output, ensure_ascii=False))
    return 0 if output["ok"] else 1


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception as exc:  # noqa: BLE001
        traceback.print_exc()
        print("RESULT " + json.dumps({"ok": False, "error": str(exc), "steps": results, "consoleErrors": console_errors}, ensure_ascii=False))
        sys.exit(1)
