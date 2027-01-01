#!/usr/bin/env python3
"""Extract normative ASN.1 definitions from 3GPP .docx specs."""

import argparse
import pathlib
import xml.etree.ElementTree as ET
import zipfile

from download_3gpp_docs import DEFAULT_DOCS_DIR, SPECS, download_spec

ROOT = pathlib.Path(__file__).resolve().parent.parent
DEFAULT_OUTPUT_DIR = ROOT / "asn1files"
WORD_NS = "{http://schemas.openxmlformats.org/wordprocessingml/2006/main}"


def paragraph_text(paragraph):
    """Return paragraph text, including tab and line-break elements."""
    parts = []

    def walk(node):
        for child in node:
            if child is not paragraph and child.tag == WORD_NS + "p":
                continue
            if child.tag == WORD_NS + "pPr":
                continue
            if child.tag == WORD_NS + "t":
                parts.append(child.text or "")
            elif child.tag == WORD_NS + "tab":
                parts.append("\t")
            elif child.tag in (WORD_NS + "br", WORD_NS + "cr"):
                parts.append("\n")
            else:
                walk(child)

    walk(paragraph)
    return "".join(parts).replace("\xa0", " ")


def read_docx_lines(docx_path):
    with zipfile.ZipFile(docx_path) as archive:
        xml = archive.read("word/document.xml")
    root = ET.fromstring(xml)
    body = root.find(WORD_NS + "body")
    if body is None:
        raise ValueError(f"{docx_path} 中缺少 word/document.xml 正文")
    return [paragraph_text(p) for p in body.iter(WORD_NS + "p")]


def extract_asn1(lines):
    """Keep only normative blocks delimited by -- ASN1START / -- ASN1STOP."""
    output_lines = []
    in_asn1 = False
    is_example = False

    for line in lines:
        stripped = line.strip()

        if stripped.startswith("-- ASN1START"):
            in_asn1 = True
            if "/example/" in stripped or "/bad example/" in stripped:
                is_example = True
            else:
                is_example = False
                output_lines.append(line)
            continue

        if stripped.startswith("-- ASN1STOP"):
            if in_asn1 and not is_example:
                output_lines.append(line)
            in_asn1 = False
            is_example = False
            continue

        if in_asn1 and not is_example:
            output_lines.append(line)

    return "\n".join(output_lines) + "\n"


def extract_spec(spec, docs_dir=DEFAULT_DOCS_DIR, output_dir=DEFAULT_OUTPUT_DIR):
    docs_dir = pathlib.Path(docs_dir)
    output_dir = pathlib.Path(output_dir)
    docx_path = docs_dir / f"{spec}.docx"
    if not docx_path.exists():
        download_spec(spec, docs_dir)
    output_path = output_dir / f"{spec}.asn1"
    output_dir.mkdir(parents=True, exist_ok=True)
    asn1 = extract_asn1(read_docx_lines(docx_path))
    output_path.write_text(asn1, encoding="utf-8")
    print(f"已从 {docx_path} 提取 ASN.1 到 {output_path}（{len(asn1.splitlines())} 行）")
    return output_path


def main():
    parser = argparse.ArgumentParser(
        description="直接从 3GPP Word 文档提取 ASN.1 到 asn1files/"
    )
    parser.add_argument(
        "specs",
        nargs="*",
        choices=SPECS,
        help="要提取的规范版本（默认全部）",
    )
    parser.add_argument(
        "--docs-dir",
        type=pathlib.Path,
        default=DEFAULT_DOCS_DIR,
        help=f"Word 文档目录（默认：{DEFAULT_DOCS_DIR}）",
    )
    parser.add_argument(
        "-o",
        "--output-dir",
        type=pathlib.Path,
        default=DEFAULT_OUTPUT_DIR,
        help=f"ASN.1 输出目录（默认：{DEFAULT_OUTPUT_DIR}）",
    )
    args = parser.parse_args()
    for spec in args.specs or SPECS:
        extract_spec(spec, args.docs_dir, args.output_dir)


if __name__ == "__main__":
    main()
