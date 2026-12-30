from __future__ import annotations

import re
import sys
from pathlib import Path

from docx import Document
from docx.enum.section import WD_SECTION
from docx.enum.table import WD_ALIGN_VERTICAL, WD_TABLE_ALIGNMENT
from docx.enum.text import WD_ALIGN_PARAGRAPH, WD_BREAK, WD_LINE_SPACING
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.shared import Cm, Pt, RGBColor


BODY_FONT = "Microsoft YaHei"
MONO_FONT = "Consolas"
NAVY = RGBColor(0x1F, 0x3A, 0x5F)
SLATE = RGBColor(0x3F, 0x4F, 0x62)
GREY = RGBColor(0x6B, 0x75, 0x80)
USABLE_WIDTH_CM = 17.6


def set_run_font(run, name=BODY_FONT, size=10, bold=None, color=None, mono=False):
    font_name = MONO_FONT if mono else name
    run.font.name = font_name
    rpr = run._element.get_or_add_rPr()
    rfonts = rpr.rFonts
    if rfonts is None:
        rfonts = OxmlElement("w:rFonts")
        rpr.insert(0, rfonts)
    rfonts.set(qn("w:ascii"), font_name)
    rfonts.set(qn("w:hAnsi"), font_name)
    rfonts.set(qn("w:eastAsia"), name)
    run.font.size = Pt(size)
    if bold is not None:
        run.bold = bold
    if color is not None:
        run.font.color.rgb = color
    lang = OxmlElement("w:lang")
    lang.set(qn("w:val"), "en-US")
    lang.set(qn("w:eastAsia"), "zh-CN")
    rpr.append(lang)


def add_inline(paragraph, text, size=10, color=None, base_bold=False):
    pattern = re.compile(r"(\*\*[^*]+\*\*|`[^`]+`)")
    pos = 0
    for match in pattern.finditer(text):
        if match.start() > pos:
            run = paragraph.add_run(text[pos : match.start()])
            set_run_font(run, size=size, bold=base_bold, color=color)
        token = match.group(0)
        if token.startswith("**"):
            run = paragraph.add_run(token[2:-2])
            set_run_font(run, size=size, bold=True, color=color)
        else:
            run = paragraph.add_run(token[1:-1])
            set_run_font(run, size=size - 0.7, bold=base_bold, color=color, mono=True)
        pos = match.end()
    if pos < len(text):
        run = paragraph.add_run(text[pos:])
        set_run_font(run, size=size, bold=base_bold, color=color)


def shade_cell(cell, fill):
    tc_pr = cell._tc.get_or_add_tcPr()
    shd = tc_pr.find(qn("w:shd"))
    if shd is None:
        shd = OxmlElement("w:shd")
        tc_pr.append(shd)
    shd.set(qn("w:fill"), fill)
    shd.set(qn("w:val"), "clear")


def set_cell_margins(cell, top=70, bottom=70, left=90, right=90):
    tc = cell._tc
    tc_pr = tc.get_or_add_tcPr()
    tc_mar = tc_pr.first_child_found_in("w:tcMar")
    if tc_mar is None:
        tc_mar = OxmlElement("w:tcMar")
        tc_pr.append(tc_mar)
    for edge, value in (("top", top), ("bottom", bottom), ("left", left), ("right", right)):
        node = tc_mar.find(qn(f"w:{edge}"))
        if node is None:
            node = OxmlElement(f"w:{edge}")
            tc_mar.append(node)
        node.set(qn("w:w"), str(value))
        node.set(qn("w:type"), "dxa")


def set_repeat_table_header(row):
    tr_pr = row._tr.get_or_add_trPr()
    tbl_header = OxmlElement("w:tblHeader")
    tbl_header.set(qn("w:val"), "true")
    tr_pr.append(tbl_header)


def set_table_borders(table, color="A7B6C7", size=4):
    tbl_pr = table._tbl.tblPr
    borders = tbl_pr.find(qn("w:tblBorders"))
    if borders is None:
        borders = OxmlElement("w:tblBorders")
        tbl_pr.append(borders)
    for edge in ("top", "left", "bottom", "right", "insideH", "insideV"):
        node = borders.find(qn(f"w:{edge}"))
        if node is None:
            node = OxmlElement(f"w:{edge}")
            borders.append(node)
        node.set(qn("w:val"), "single")
        node.set(qn("w:sz"), str(size))
        node.set(qn("w:space"), "0")
        node.set(qn("w:color"), color)


def set_cant_split(row):
    tr_pr = row._tr.get_or_add_trPr()
    if tr_pr.find(qn("w:cantSplit")) is None:
        tr_pr.append(OxmlElement("w:cantSplit"))


def widths_for(headers):
    n = len(headers)
    h = [x.strip() for x in headers]
    if n == 2:
        return [4.1, 13.5]
    if n == 3:
        if h[0] == "编号":
            return [1.6, 8.3, 7.7]
        if h[0] in {"岗位", "工作项"}:
            return [3.3, 3.4, 10.9]
        if h[0] == "层级":
            return [2.8, 10.8, 4.0]
        return [3.2, 4.0, 10.4]
    if n == 4:
        if h[1] == "需求与验收要点":
            return [1.8, 9.9, 2.55, 3.35]
        if h[0] == "编号" and h[1] in {"事项", "建议"}:
            return [1.25, 3.2, 6.2, 6.95]
        if h[0] == "编号" and ("风险" in h[1] or "原文张力" in h[1] or "待确认内容" in h[2] or "缺口" in h[1]):
            return [1.25, 4.9, 3.5, 7.95]
        if h[0] == "编号" and "建议" in h[1]:
            return [1.3, 6.5, 3.8, 6.0]
        return [4.4, 4.4, 4.4, 4.4]
    if n == 5:
        if h[0] == "编号":
            return [1.5, 5.1, 1.9, 2.9, 6.2]
        return [1.6, 1.3, 2.1, 3.0, 9.6]
    if n == 6:
        return [1.35, 5.0, 1.7, 1.9, 1.85, 5.8]
    if n == 8:
        return [1.5, 2.0, 3.3, 2.9, 2.3, 1.9, 1.8, 1.9]
    return [USABLE_WIDTH_CM / n] * n


def add_table(doc, rows):
    headers = rows[0]
    data = rows[1:]
    ncols = len(headers)
    table = doc.add_table(rows=1, cols=ncols)
    table.alignment = WD_TABLE_ALIGNMENT.CENTER
    table.autofit = False
    tbl_pr = table._tbl.tblPr
    layout = OxmlElement("w:tblLayout")
    layout.set(qn("w:type"), "fixed")
    tbl_pr.append(layout)
    widths = widths_for(headers)
    tbl_w = tbl_pr.find(qn("w:tblW"))
    if tbl_w is None:
        tbl_w = OxmlElement("w:tblW")
        tbl_pr.append(tbl_w)
    tbl_w.set(qn("w:w"), str(round(sum(widths) / 2.54 * 1440)))
    tbl_w.set(qn("w:type"), "dxa")
    for col, width in zip(table.columns, widths):
        col.width = Cm(width)
    font_size = 8.3 if ncols >= 6 else 8.6

    hdr = table.rows[0]
    set_repeat_table_header(hdr)
    set_cant_split(hdr)
    for idx, text in enumerate(headers):
        cell = hdr.cells[idx]
        cell.width = Cm(widths[idx])
        shade_cell(cell, "1F3A5F")
        set_cell_margins(cell)
        cell.vertical_alignment = WD_ALIGN_VERTICAL.CENTER
        p = cell.paragraphs[0]
        p.paragraph_format.space_before = Pt(0)
        p.paragraph_format.space_after = Pt(0)
        p.paragraph_format.line_spacing = 1.05
        add_inline(p, text, size=font_size, color=RGBColor(0xFF, 0xFF, 0xFF), base_bold=True)

    zebra = ["FFFFFF", "F1F5F9"]
    for ridx, row in enumerate(data):
        if len(row) < ncols:
            row = row + [""] * (ncols - len(row))
        tr = table.add_row()
        tr.height = Cm(0.5)
        set_cant_split(tr)
        for idx, text in enumerate(row[:ncols]):
            cell = tr.cells[idx]
            cell.width = Cm(widths[idx])
            shade_cell(cell, zebra[ridx % 2])
            set_cell_margins(cell)
            cell.vertical_alignment = WD_ALIGN_VERTICAL.CENTER
            p = cell.paragraphs[0]
            p.paragraph_format.space_before = Pt(0)
            p.paragraph_format.space_after = Pt(0)
            p.paragraph_format.line_spacing = 1.1
            if idx == 0 and ncols >= 4:
                add_inline(p, text, size=font_size, color=NAVY, base_bold=True)
            else:
                add_inline(p, text, size=font_size)
    set_table_borders(table)
    spacer = doc.add_paragraph()
    spacer.paragraph_format.space_before = Pt(0)
    spacer.paragraph_format.space_after = Pt(0)
    spacer.paragraph_format.line_spacing = Pt(4)
    return table


def add_page_number(paragraph):
    paragraph.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = paragraph.add_run("第 ")
    set_run_font(run, size=8, color=GREY)
    fld_begin = OxmlElement("w:fldChar")
    fld_begin.set(qn("w:fldCharType"), "begin")
    instr = OxmlElement("w:instrText")
    instr.set(qn("xml:space"), "preserve")
    instr.text = " PAGE "
    fld_end = OxmlElement("w:fldChar")
    fld_end.set(qn("w:fldCharType"), "end")
    run._r.append(fld_begin)
    run._r.append(instr)
    run._r.append(fld_end)
    run2 = paragraph.add_run(" 页")
    set_run_font(run2, size=8, color=GREY)


def add_bottom_border(paragraph, color="C8D2DD"):
    p_pr = paragraph._p.get_or_add_pPr()
    p_bdr = p_pr.find(qn("w:pBdr"))
    if p_bdr is None:
        p_bdr = OxmlElement("w:pBdr")
        p_pr.append(p_bdr)
    bottom = OxmlElement("w:bottom")
    bottom.set(qn("w:val"), "single")
    bottom.set(qn("w:sz"), "4")
    bottom.set(qn("w:space"), "2")
    bottom.set(qn("w:color"), color)
    p_bdr.append(bottom)


def configure_styles(doc):
    styles = doc.styles
    normal = styles["Normal"]
    normal.font.name = BODY_FONT
    normal.font.size = Pt(10)
    normal.element.rPr.rFonts.set(qn("w:eastAsia"), BODY_FONT)
    normal.paragraph_format.line_spacing = 1.35
    normal.paragraph_format.space_after = Pt(4)

    for name, size, color, before, after in (
        ("Heading 1", 23, NAVY, 0, 10),
        ("Heading 2", 14.5, NAVY, 16, 6),
        ("Heading 3", 11.5, SLATE, 10, 4),
    ):
        style = styles[name]
        style.font.name = BODY_FONT
        style.font.size = Pt(size)
        style.font.bold = True
        style.font.color.rgb = color
        style.element.rPr.rFonts.set(qn("w:eastAsia"), BODY_FONT)
        style.paragraph_format.space_before = Pt(before)
        style.paragraph_format.space_after = Pt(after)
        style.paragraph_format.keep_with_next = True
        style.paragraph_format.line_spacing = 1.15


def setup_section(doc, header_text):
    section = doc.sections[0]
    section.page_width = Cm(21.0)
    section.page_height = Cm(29.7)
    section.left_margin = Cm(1.7)
    section.right_margin = Cm(1.7)
    section.top_margin = Cm(1.9)
    section.bottom_margin = Cm(1.8)
    section.header_distance = Cm(0.85)
    section.footer_distance = Cm(0.75)
    section.different_first_page_header_footer = True

    header = section.header
    header.is_linked_to_previous = False
    hp = header.paragraphs[0]
    hp.alignment = WD_ALIGN_PARAGRAPH.RIGHT
    hp.paragraph_format.space_after = Pt(0)
    run = hp.add_run(header_text)
    set_run_font(run, size=8, color=GREY)
    add_bottom_border(hp)

    footer = section.footer
    footer.is_linked_to_previous = False
    add_page_number(footer.paragraphs[0])

    first_header = section.first_page_header
    first_header.is_linked_to_previous = False
    if first_header.paragraphs[0].text == "":
        first_header.paragraphs[0].paragraph_format.space_after = Pt(0)
    first_footer = section.first_page_footer
    first_footer.is_linked_to_previous = False


def parse_table(lines, start):
    rows = []
    i = start
    while i < len(lines) and lines[i].strip().startswith("|"):
        raw = lines[i].strip()
        if re.fullmatch(r"\|[\s:\-|]+\|", raw):
            i += 1
            continue
        cells = [c.strip() for c in raw.strip("|").split("|")]
        rows.append(cells)
        i += 1
    return rows, i


def build(markdown_path: Path, out_path: Path, header_text: str, footer_label: str):
    lines = markdown_path.read_text(encoding="utf-8").splitlines()
    doc = Document()
    configure_styles(doc)
    setup_section(doc, header_text)
    doc.core_properties.title = markdown_path.stem
    doc.core_properties.subject = "综合命理与占星平台开发需求与计划"
    doc.core_properties.author = "项目组"
    doc.core_properties.keywords = "Vue 3, Wails 3, 需求规格, 开发计划"

    i = 0
    first_h2 = True
    title_done = False
    while i < len(lines):
        line = lines[i].rstrip()
        stripped = line.strip()
        if not stripped:
            i += 1
            continue
        if stripped.startswith("# "):
            text = stripped[2:].strip()
            if not title_done:
                p = doc.add_paragraph(style="Heading 1")
                p.paragraph_format.space_before = Pt(34)
                p.paragraph_format.space_after = Pt(8)
                add_inline(p, text, size=23, color=NAVY, base_bold=True)
                sub = doc.add_paragraph()
                sub.paragraph_format.space_after = Pt(22)
                run = sub.add_run(footer_label)
                set_run_font(run, size=10.5, color=GREY)
                title_done = True
            else:
                p = doc.add_paragraph(style="Heading 1")
                add_inline(p, text, size=23, color=NAVY, base_bold=True)
            i += 1
            continue
        if stripped.startswith("## "):
            if first_h2 and title_done:
                doc.add_page_break()
                first_h2 = False
            p = doc.add_paragraph(style="Heading 2")
            add_inline(p, stripped[3:].strip(), size=14.5, color=NAVY, base_bold=True)
            add_bottom_border(p, "D7E0EA")
            i += 1
            continue
        if stripped.startswith("### "):
            p = doc.add_paragraph(style="Heading 3")
            add_inline(p, stripped[4:].strip(), size=11.5, color=SLATE, base_bold=True)
            i += 1
            continue
        if stripped.startswith("|"):
            rows, i = parse_table(lines, i)
            if rows:
                add_table(doc, rows)
            continue
        if stripped.startswith("- "):
            text = stripped[2:].strip()
            checked = False
            if text.startswith("[ ] "):
                text = "☐ " + text[4:]
                checked = True
            p = doc.add_paragraph()
            p.paragraph_format.left_indent = Cm(0.6)
            p.paragraph_format.first_line_indent = Cm(-0.38)
            p.paragraph_format.space_after = Pt(3)
            if not checked:
                run = p.add_run("• ")
                set_run_font(run, size=10, color=NAVY, bold=True)
            add_inline(p, text, size=10)
            i += 1
            continue
        ordered = re.match(r"^(\d+)\.\s+(.*)$", stripped)
        if ordered:
            num, text = ordered.group(1), ordered.group(2)
            p = doc.add_paragraph()
            p.paragraph_format.left_indent = Cm(0.68)
            p.paragraph_format.first_line_indent = Cm(-0.48)
            p.paragraph_format.space_after = Pt(3)
            run = p.add_run(f"{num}. ")
            set_run_font(run, size=10, color=NAVY, bold=True)
            add_inline(p, text, size=10)
            i += 1
            continue

        parts = [stripped]
        i += 1
        while i < len(lines):
            nxt = lines[i].strip()
            if (
                not nxt
                or nxt.startswith(("#", "|", "- "))
                or re.match(r"^\d+\.\s+", nxt)
            ):
                break
            parts.append(nxt)
            i += 1
        p = doc.add_paragraph()
        p.paragraph_format.space_after = Pt(5)
        add_inline(p, "".join(parts), size=10)

    out_path.parent.mkdir(parents=True, exist_ok=True)
    doc.save(out_path)
    print(f"built {out_path} ({out_path.stat().st_size} bytes, {len(doc.paragraphs)} paragraphs, {len(doc.tables)} tables)")


def main():
    root = Path(__file__).resolve().parents[1]
    jobs = [
        (
            root / "综合命理与占星平台_开发需求规格_V1.0.md",
            root / "综合命理与占星平台_开发需求规格_V1.0.docx",
            "综合命理与占星平台｜开发需求规格 V1.0",
            "需求评审稿 · 2026-12-30",
        ),
        (
            root / "综合命理与占星平台_开发计划_V1.0.md",
            root / "综合命理与占星平台_开发计划_V1.0.docx",
            "综合命理与占星平台｜开发计划 V1.0",
            "计划评审稿 · 2026-12-30",
        ),
    ]
    for src, dst, header, label in jobs:
        build(src, dst, header, label)


if __name__ == "__main__":
    main()
