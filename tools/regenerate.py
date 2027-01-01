#!/usr/bin/env python3
"""Stage all outputs before replacing generated files; --check never modifies them."""
import argparse
import json
import os
import pathlib
import shutil
import subprocess
import tempfile

args = argparse.ArgumentParser()
args.add_argument("--check", action="store_true")
opts = args.parse_args()
root = pathlib.Path(__file__).resolve().parent.parent
os.chdir(root)
temp_root = pathlib.Path("/tmp/opencode")
temp_root.mkdir(exist_ok=True)
with tempfile.TemporaryDirectory(prefix="asn1-generate-", dir=temp_root) as tmp:
    stage = pathlib.Path(tmp)
    parser = stage / "asn1.go"
    subprocess.run(["go", "run", "github.com/mna/pigeon@v1.3.0", "-o", str(parser), "parser/asn1.peg"], check=True)
    binary = stage / "asn1c"
    parser_overlay = stage / "parser-overlay.json"
    parser_overlay.write_text(json.dumps({"Replace": {str(root / "parser/asn1.go"): str(parser)}}))
    subprocess.run(["go", "build", "-overlay", str(parser_overlay), "-o", str(binary), "./cmd/asn1c"], check=True)
    outputs = {root / "parser/asn1.go": parser}
    diagnostics = {}
    for pkg, spec, encoding in [("rrc_4g", "36331-j50", "uper"), ("rrc_5g", "38331-h20", "uper"), ("ngap", "38413-h30", "aper"), ("s1ap", "36413-j20", "aper"), ("f1ap", "38473-j50", "aper"), ("xnap", "38423-j50", "aper"), ("e1ap", "37483-j50", "aper"), ("lpp", "37355-j40", "uper"), ("nrppa", "38455-j30", "aper")]:
        dest = stage / pkg
        ast_dest = stage / f"{spec}.json"
        # These specifications still contain generic formal parameters/private IEs.
        # Unsupported paths fail closed at runtime, and are listed below.
        subprocess.run([str(binary), "-allow-unsupported", "-encoding", encoding, "-pkg", pkg, "-o", str(dest), "-ast", str(ast_dest), "asn1files/" + spec + ".asn1"], check=True)
        outputs[root / "gen/ast" / f"{spec}.json"] = ast_dest
        for file in sorted(dest.glob("*.go")):
            outputs[root / "gen/go" / pkg / file.name] = file
            lines = [line.strip() for line in file.read_text().splitlines() if any(s in line for s in ["not implemented", "not yet implemented", "not resolved", "not generated"])]
            if lines:
                diagnostics[f"{pkg}/{file.name}"] = lines
    report = stage / "capabilities.json"
    report.write_text(json.dumps(diagnostics, indent=2) + "\n")
    outputs[root / "gen/go/capabilities.json"] = report

    # Generate the Zig backend into the same staging area.
    zig_diagnostics = {}
    specs = [("rrc_4g", "36331-j50", "uper"), ("rrc_5g", "38331-h20", "uper"),
             ("ngap", "38413-h30", "aper"), ("s1ap", "36413-j20", "aper"),
             ("f1ap", "38473-j50", "aper"), ("xnap", "38423-j50", "aper"),
             ("e1ap", "37483-j50", "aper"), ("lpp", "37355-j40", "uper"),
             ("nrppa", "38455-j30", "aper")]
    for pkg, spec, encoding in specs:
        dest = stage / "zig" / pkg
        caps_dest = stage / f"zig-{pkg}-capabilities.json"
        subprocess.run([str(binary), "-lang", "zig", "-allow-unsupported", "-encoding", encoding,
                        "-pkg", pkg, "-o", str(dest), "-capabilities", str(caps_dest),
                        "asn1files/" + spec + ".asn1"], check=True)
        caps = json.loads(caps_dest.read_text()) if caps_dest.exists() else {}
        for file_name, messages in caps.items():
            zig_diagnostics[f"{pkg}/{file_name}"] = messages
        for file in sorted(dest.glob("*.zig")):
            outputs[root / "gen/zig" / pkg / file.name] = file
    zig_report = stage / "zig-capabilities.json"
    zig_report.write_text(json.dumps(zig_diagnostics, indent=2) + "\n")
    outputs[root / "gen/zig/capabilities.json"] = zig_report

    # Verify staged Zig packages and protocol tests before touching the tree.
    zig_ws = stage / "zig-workspace"
    (zig_ws / "gen/zig").mkdir(parents=True)
    shutil.copytree(root / "runtime/goruntime", zig_ws / "runtime/goruntime")
    shutil.copytree(root / "runtime/zigruntime", zig_ws / "runtime/zigruntime")
    shutil.copytree(root / "utils/zig", zig_ws / "utils/zig")
    shutil.copytree(root / "test/zig", zig_ws / "test/zig")
    shutil.copy2(root / "build.zig", zig_ws / "build.zig")
    shutil.copy2(root / "build.zig.zon", zig_ws / "build.zig.zon")
    for pkg, _, _ in specs:
        shutil.copytree(stage / "zig" / pkg, zig_ws / "gen/zig" / pkg)
    subprocess.run(["zig", "build", "test", "-Doptimize=ReleaseSafe"], cwd=zig_ws, check=True)

    overlay = stage / "overlay.json"
    overlay.write_text(json.dumps({"Replace": {str(dst): str(src) for dst, src in outputs.items() if dst.suffix == ".go"}}))
    created_dirs = []
    seen_dirs = set()
    for dst in outputs:
        if not dst.parent.exists() and dst.parent not in seen_dirs:
            dst.parent.mkdir(parents=True)
            seen_dirs.add(dst.parent)
            created_dirs.append(dst.parent)

    def cleanup_created_dirs():
        for directory in reversed(created_dirs):
            try:
                directory.rmdir()
            except OSError:
                pass

    try:
        subprocess.run(["go", "test", "-overlay", str(overlay), "./gen/go/...", "./test/go/...", "./utils/go/ngaputils"], check=True)
    except BaseException:
        cleanup_created_dirs()
        raise
    changed = [dst for dst, src in outputs.items() if not dst.exists() or dst.read_bytes() != src.read_bytes()]
    expected = set(outputs)
    stale = [p for p in list((root / "gen/go").glob("*/*.go")) + list((root / "gen/zig").glob("*/*.zig")) if p not in expected]
    if stale:
        cleanup_created_dirs()
        raise SystemExit("发现旧文件，请审查后手动处理：" + str(stale))
    if opts.check:
        cleanup_created_dirs()
        if changed:
            raise SystemExit("生成漂移：\n" + "\n".join(str(p.relative_to(root)) for p in changed))
        print("生成一致性检查通过：解析器及 9 套 codec 无漂移")
    else:
        # The staged generation and compile checks succeeded before any replacement.
        for dst in changed:
            dst.parent.mkdir(parents=True, exist_ok=True)
            with tempfile.NamedTemporaryFile(dir=dst.parent, prefix=".asn1-", delete=False) as stream:
                stream.write(outputs[dst].read_bytes())
                pending = stream.name
            os.chmod(pending, 0o644)
            os.replace(pending, dst)
        print(f"生成完成：更新 {len(changed)} 个文件；未支持路径见 gen/go/capabilities.json 与 gen/zig/capabilities.json")
