#!/usr/bin/env python3
# scripts/doc_key_files.py
# Generate Rust module file lists from source headers.
"""Maintain the final Key files section of Rust module documentation."""

import argparse
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
HEADING = "//! # Key files"
ENTRY = "//! - "


def header_description(path, first, second):
    if first.strip() == f"// {path.relative_to(ROOT)}" and second.startswith("// "):
        return second[3:].strip()
    return ""


def render_docs(path, text):
    children = sorted(p for p in path.parent.iterdir() if not p.is_symlink())
    names = [p.name for p in children if p.is_file() and p.suffix == ".rs" and p != path]
    names += [p.name + "/" for p in children if (p / "mod.rs").is_file() and not (p / "mod.rs").is_symlink()]

    newline = "\r\n" if "\r\n" in text else "\n"
    lines = text.splitlines(keepends=True)
    first = 0
    if len(lines) >= 2 and header_description(path, lines[0], lines[1]):
        first = 2
        while first < len(lines) and not lines[first].strip():
            first += 1
    end = first
    while end < len(lines) and lines[end].startswith("//!"):
        end += 1
    docs = [line.rstrip("\r\n") for line in lines[first:end]]
    entries = {}
    if HEADING in docs:
        start = docs.index(HEADING)
        for line in docs[start + 1:]:
            if line == "//!":
                continue
            if not line.startswith(ENTRY):
                raise ValueError(f"{path}: unexpected documentation after {HEADING}")
            entries[line[len(ENTRY):].split(" ", 1)[0].rstrip(":")] = line
        docs = docs[:start]
    elif not names:
        return text

    if docs and docs[-1] != "//!":
        docs.append("//!")
    docs.extend([HEADING, "//!"])
    for name in names:
        source = path.parent / name
        if name.endswith("/"):
            source = source / "mod.rs"
        with source.open(encoding="utf-8") as file:
            description = header_description(source, file.readline(), file.readline())
        docs.append(ENTRY + name + " " + description if description else entries.get(name, ENTRY + name))
    if not names:
        docs.append(ENTRY + "none")
    if end < len(lines) and lines[end].strip():
        docs.append("")
    return "".join(lines[:first]) + newline.join(docs) + newline + "".join(lines[end:])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="report stale lists without writing")
    check = parser.parse_args().check
    stale = False
    for src in [ROOT / "src", *sorted(ROOT.glob("crates/*/src"))]:
        if src.resolve() != src:
            continue
        for path in sorted(src.rglob("*.rs")):
            if path.name not in {"mod.rs", "lib.rs"} or path.is_symlink():
                continue
            text = path.read_bytes().decode("utf-8")
            updated = render_docs(path, text)
            if updated != text:
                stale = True
                if not check:
                    path.write_bytes(updated.encode("utf-8"))
                print(f"{'stale' if check else 'updated'} {path.relative_to(ROOT)}")
    if check and stale:
        parser.exit(1, "Run task fmt to refresh Key files.\n")


if __name__ == "__main__":
    main()
