#!/usr/bin/env python3
"""Download 3GPP specification archives and extract their Word documents."""

import argparse
import io
import os
import pathlib
import tempfile
import urllib.request
import zipfile

ROOT = pathlib.Path(__file__).resolve().parent.parent
DEFAULT_DOCS_DIR = ROOT / "tools" / "docs"
ARCHIVE_BASE = "https://www.3gpp.org/ftp/Specs/archive"

SPECS = ("36331-j50", "36413-j20", "38331-h20", "38413-h30", "38473-j50", "38423-j50", "37483-j50", "37355-j40", "38455-j30")


def spec_url(spec):
    number, version = spec.split("-", 1)
    series = number[:2]
    folder = f"{number[:2]}.{number[2:]}"
    return f"{ARCHIVE_BASE}/{series}_series/{folder}/{spec}.zip"


def download_spec(spec, docs_dir, force=False):
    """Download one spec zip and save its .docx document into docs_dir."""
    docs_dir = pathlib.Path(docs_dir)
    docs_dir.mkdir(parents=True, exist_ok=True)
    dest = docs_dir / f"{spec}.docx"
    if dest.exists() and not force:
        print(f"跳过已存在文档：{dest}")
        return dest

    url = spec_url(spec)
    print(f"下载 {url}")
    request = urllib.request.Request(url, headers={"User-Agent": "Asn1Codec/1.0"})
    with urllib.request.urlopen(request, timeout=120) as response:
        archive = response.read()

    with zipfile.ZipFile(io.BytesIO(archive)) as zf:
        docx_names = [
            name
            for name in zf.namelist()
            if not name.endswith("/") and name.lower().endswith(".docx")
        ]
        if not docx_names:
            raise RuntimeError(f"{url} 中未找到 .docx 文档")
        preferred = f"{spec}.docx"
        docx_name = preferred if preferred in docx_names else docx_names[0]
        document = zf.read(docx_name)

    with tempfile.NamedTemporaryFile(
        dir=docs_dir, prefix=f".{spec}-", suffix=".docx", delete=False
    ) as stream:
        stream.write(document)
        pending = stream.name
    try:
        os.chmod(pending, 0o644)
        os.replace(pending, dest)
    except BaseException:
        pathlib.Path(pending).unlink(missing_ok=True)
        raise
    print(f"已保存 {docx_name} -> {dest}")
    return dest


def download_all(docs_dir=DEFAULT_DOCS_DIR, specs=SPECS, force=False):
    return [download_spec(spec, docs_dir, force=force) for spec in specs]


def main():
    parser = argparse.ArgumentParser(
        description="从 3GPP 下载 36331-j50、36413-j20、38331-h20、38413-h30、38473-j50、38423-j50、37483-j50、37355-j40、38455-j30 规范文档"
    )
    parser.add_argument(
        "specs",
        nargs="*",
        choices=SPECS,
        help="要下载的规范版本（默认全部）",
    )
    parser.add_argument(
        "-o",
        "--output-dir",
        type=pathlib.Path,
        default=DEFAULT_DOCS_DIR,
        help=f"文档输出目录（默认：{DEFAULT_DOCS_DIR}）",
    )
    parser.add_argument(
        "-f", "--force", action="store_true", help="覆盖已存在的文档"
    )
    args = parser.parse_args()
    download_all(args.output_dir, args.specs or SPECS, force=args.force)


if __name__ == "__main__":
    main()
