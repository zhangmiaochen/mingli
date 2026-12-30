from __future__ import annotations

import hashlib
import json
import sys
import zipfile
from pathlib import Path

from docx import Document
from docx.oxml.ns import qn
from docx.table import Table
from docx.text.paragraph import Paragraph


def iter_blocks(parent):
    if hasattr(parent, "element"):
        container = parent.element.body
        p_cls, t_cls = Paragraph, Table
    else:
        container = parent._element
        p_cls = lambda el: type(parent)(el, parent)  # noqa: E731
        t_cls = None

    for child in container.iterchildren():
        if child.tag == qn("w:p"):
            yield Paragraph(child, parent)
        elif child.tag == qn("w:tbl"):
            yield Table(child, parent)
        elif child.tag == qn("w:sdt"):
            sdt_content = child.find(qn("w:sdtContent"))
            if sdt_content is not None:
                for sub in sdt_content.iterchildren():
                    if sub.tag == qn("w:p"):
                        yield Paragraph(sub, parent)
                    elif sub.tag == qn("w:tbl"):
                        yield Table(sub, parent)


def main() -> None:
    src = Path(sys.argv[1])
    out_dir = Path(sys.argv[2])
    out_dir.mkdir(parents=True, exist_ok=True)
    doc = Document(src)

    lines: list[str] = []
    structure: list[dict] = []
    p_no = 0
    t_no = 0
    for block in iter_blocks(doc):
        if isinstance(block, Paragraph):
            p_no += 1
            text = block.text.strip()
            if not text:
                continue
            style = block.style.name if block.style is not None else ""
            lines.append(f"[P{p_no:03d}|{style}] {text}")
            structure.append({"type": "paragraph", "index": p_no, "style": style, "text": text})
        else:
            t_no += 1
            lines.append(f"\n[TABLE {t_no:02d}] rows={len(block.rows)} cols={len(block.columns)}")
            rows = []
            for row in block.rows:
                cells = []
                seen: set[int] = set()
                for cell in row.cells:
                    key = id(cell._tc)
                    if key in seen:
                        continue
                    seen.add(key)
                    cells.append(cell.text.replace("\n", " / ").strip())
                rows.append(cells)
                lines.append(" || ".join(cells))
            lines.append("[/TABLE]\n")
            structure.append({"type": "table", "index": t_no, "rows": rows})

    text_out = "\n".join(lines)
    (out_dir / "prd_extracted.txt").write_text(text_out, encoding="utf-8")
    (out_dir / "prd_structure.json").write_text(
        json.dumps(structure, ensure_ascii=False, indent=2), encoding="utf-8"
    )

    extras: list[str] = []
    for section in doc.sections:
        for label, part in (
            ("header", section.header),
            ("footer", section.footer),
            ("first_page_header", section.first_page_header),
            ("first_page_footer", section.first_page_footer),
        ):
            for p in part.paragraphs:
                if p.text.strip():
                    extras.append(f"[{label}] {p.text.strip()}")
    (out_dir / "prd_headers_footers.txt").write_text("\n".join(extras), encoding="utf-8")

    with zipfile.ZipFile(src) as zf:
        names = zf.namelist()
        inventory = []
        for name in names:
            if name.startswith("word/"):
                blob = zf.read(name)
                inventory.append(
                    f"{name}\t{len(blob)}\tsha256={hashlib.sha256(blob).hexdigest()[:16]}"
                )
        (out_dir / "prd_package_inventory.txt").write_text("\n".join(inventory), encoding="utf-8")
        comments = zf.read("word/comments.xml").decode("utf-8") if "word/comments.xml" in names else ""
        (out_dir / "prd_comments_xml.txt").write_text(comments, encoding="utf-8")

    print(f"source={src}")
    print(f"sha256={hashlib.sha256(src.read_bytes()).hexdigest()}")
    print(f"paragraphs_indexed={p_no} tables={t_no} text_chars={len(text_out)}")
    print(f"headers_footers={len(extras)}")
    print(f"output={out_dir}")


if __name__ == "__main__":
    main()
