#!/usr/bin/env python3
# Usage: python3 scripts/docstore.py COMMAND [ARGS...] [--json]
#
# Standalone Markdown docs & search (chunked SQLite FTS5/BM25):
#   add PATH [--title TITLE] [--area AREA]              Index a Markdown file (re-running updates it)
#   drop PATH                                           Remove a standalone doc from the store (keeps file)
#   list [--type TYPE] [--area AREA]                    List stored documents and chunk counts
#   search WORDS... [--area A] [--type T] [--archive] [--limit N]
#                                                       Search chunks ranked by BM25
#   show PATH [--chunk N] [--context K]                 Print a document, or chunk N with K neighbors
#   reindex                                             Re-chunk all stored docs after config changes
#
# Work document families (MAIN = family number like 01, or main spec path):
#   init                                                Create store, export folder, ids.json, area folders
#   new spec --title TITLE --area AREA [--master]       Create a new spec family
#   new parts MAIN                                      Assign P1/P2... numbers and create sub-spec files
#   new section MAIN --name NAME [--part N]             Add an optional section to a spec or plan
#   new plan MAIN                                       Create plan files for an approved spec
#   new review MAIN [--part N] [--from COMMIT] [--split] Create review report(s) for commits
#   new summary MAIN [--parts]                          Create facts and decisions summaries
#   next MAIN --prefix PREFIX [--part N]                Preview the next free ID (REQ, TASK, FIND, ...)
#   tasks MAIN TASK...                                  Show tasks with the spec rows and tests they prove
#   requirements MAIN                                   Copy the spec rows that each plan phase proves into the plan
#   check [MAIN]                                        Verify links, headers, IDs, copied spec rows, and store sync
#   sync MAIN                                           Save edited family docs into the store and export
#   archive MAIN [--confirm]                            Archive family docs into the store (dry-run without --confirm)
#   export                                              Write all family docs to export_dir and ids.json
#   import                                              Rebuild store from ids.json and export_dir

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import sqlite3
import subprocess
import sys
import tempfile
import tomllib
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[1]
WORK = Path('docs/work')
FOLDERS = ('spec', 'plans', 'reviews', 'summary')
SPEC_IDS = 'REQ V M T INV HZ SC H G D'.split()
PREFIXES = SPEC_IDS + 'TASK REVIEW FIND DEC'.split()
ID = re.compile(r'(?<![\w/-])(?:(\d{2,})/)?(' + '|'.join(PREFIXES) + r')-(\d+(?:\.\d+)*)(?!\w|\.\d)')
TYPES = 'SPEC SPEC-SUB PLAN PLAN-SUB REVIEW DIAGRAM FACTS FACTS-SUB DECISIONS DOC'.split()
SPEC_SECTIONS = ('contract', 'stateflow', 'hardened', 'surface')
# The spec ID that each plan section needs.
PLAN_SECTIONS = dict(migration='M', user_check='G')
# The Requirements block of a plan phase, which docstore writes.
REQUIREMENTS = re.compile(r'(?ms)^### Requirements\n.*?(?=^- \[|^#)')
SCHEMA = [
    'DROP TABLE IF EXISTS words',
    'CREATE TABLE IF NOT EXISTS families (number INTEGER PRIMARY KEY, metadata TEXT NOT NULL)',
    'CREATE TABLE IF NOT EXISTS parts (family INTEGER REFERENCES families, number INTEGER, '
    'metadata TEXT NOT NULL, PRIMARY KEY(family, number))',
    'CREATE TABLE IF NOT EXISTS ids (family INTEGER REFERENCES families, id TEXT, '
    'owner TEXT, retired INTEGER, PRIMARY KEY(family, id))',
    'CREATE TABLE IF NOT EXISTS documents (path TEXT PRIMARY KEY, family INTEGER REFERENCES families, '
    "type TEXT NOT NULL, archived INTEGER NOT NULL, title TEXT NOT NULL DEFAULT '', "
    "area TEXT NOT NULL DEFAULT '', content TEXT NOT NULL)",
    'CREATE TABLE IF NOT EXISTS chunks (id INTEGER PRIMARY KEY, '
    'path TEXT NOT NULL REFERENCES documents(path) ON DELETE CASCADE, '
    'chunk_index INTEGER NOT NULL, title TEXT NOT NULL, heading TEXT NOT NULL, '
    'start_line INTEGER NOT NULL, end_line INTEGER NOT NULL, content TEXT NOT NULL, '
    'UNIQUE(path, chunk_index))',
    'CREATE INDEX IF NOT EXISTS chunks_path ON chunks(path, chunk_index)',
    "CREATE VIRTUAL TABLE IF NOT EXISTS chunks_fts USING fts5(title, heading, content, "
    "content='chunks', content_rowid='id', tokenize='porter unicode61')",
    'CREATE TRIGGER IF NOT EXISTS chunks_ai AFTER INSERT ON chunks BEGIN '
    'INSERT INTO chunks_fts(rowid, title, heading, content) VALUES (new.id, new.title, new.heading, new.content); END',
    'CREATE TRIGGER IF NOT EXISTS chunks_ad AFTER DELETE ON chunks BEGIN '
    "INSERT INTO chunks_fts(chunks_fts, rowid, title, heading, content) "
    "VALUES ('delete', old.id, old.title, old.heading, old.content); END",
    'CREATE TRIGGER IF NOT EXISTS chunks_au AFTER UPDATE ON chunks BEGIN '
    "INSERT INTO chunks_fts(chunks_fts, rowid, title, heading, content) "
    "VALUES ('delete', old.id, old.title, old.heading, old.content); "
    'INSERT INTO chunks_fts(rowid, title, heading, content) VALUES (new.id, new.title, new.heading, new.content); END',
]
FENCE_OPEN = re.compile(r'^((?:>\s*)*\s*)(`{3,}|~{3,})(.*)$')
HEADING = re.compile(r'^(#{1,6})\s+(.+?)\s*#*\s*$')
TABLE_SEP = re.compile(r'^\s*\|?(?:\s*:?-+:?\s*\|)+\s*(?::?-+:?\s*\|?)?\s*$')
LIST_ITEM = re.compile(r'^\s*(?:[-*+]|\d+[.)])\s+')


def is_fence_open(line):
    match = FENCE_OPEN.match(line)
    if not match:
        return None
    prefix, fence, info = match.groups()
    if fence[0] == '`' and '`' in info:
        return None
    return prefix, fence[0], len(fence), prefix.count('>')


def is_fence_close(line, char, length, quote_depth):
    text = line
    for _ in range(quote_depth):
        match = re.match(r'^>\s?(.*)$', text)
        if not match:
            return False
        text = match.group(1)
    return bool(re.match(r'^\s*' + re.escape(char) + r'{' + str(length) + r',}\s*$', text))


def split_text_window(text, start_line, end_line, max_chars, overlap_chars):
    if len(text) <= max_chars:
        return [('prose', start_line, end_line, text)]
    out = []
    pos = 0
    total = len(text)
    while pos < total:
        end = min(pos + max_chars, total)
        if end < total:
            cut = text.rfind('\n', pos, end)
            if cut <= pos:
                cut = text.rfind('. ', pos, end)
                if cut > pos:
                    cut += 1
            if cut <= pos:
                cut = text.rfind(' ', pos, end)
            if cut > pos:
                end = cut
        piece = text[pos:end].strip()
        if piece:
            sl = start_line + text[:pos].count('\n')
            el = min(start_line + text[:end].count('\n'), end_line)
            out.append(('prose', sl, el, piece))
        if end >= total:
            break
        nxt = max(end - overlap_chars, pos + 1)
        if nxt > pos:
            sp = text.find(' ', nxt, end)
            if sp != -1:
                nxt = sp + 1
        pos = nxt
    return out


def split_code_block(items, max_chars, overlap_chars):
    full = '\n'.join(t for _, t in items)
    if len(full) <= max_chars or len(items) <= 2:
        return [('code', items[0][0], items[-1][0], full)]
    open_ln, open_line = items[0]
    close_ln, close_line = items[-1]
    inner = items[1:-1]
    budget = max(max_chars - len(open_line) - len(close_line) - 2, 100)
    out = []
    i = 0
    while i < len(inner):
        buf = []
        size = 0
        j = i
        while j < len(inner):
            add = len(inner[j][1]) + (1 if buf else 0)
            if buf and size + add > budget:
                break
            buf.append(inner[j])
            size += add
            j += 1
        body = '\n'.join([open_line, *(t for _, t in buf), close_line])
        sl = open_ln if i == 0 else buf[0][0]
        el = close_ln if j == len(inner) else buf[-1][0]
        out.append(('code', sl, el, body))
        if j >= len(inner):
            break
        back = 0
        ov = 0
        while back < len(buf) - 1 and ov + len(buf[-1 - back][1]) + 1 <= overlap_chars:
            ov += len(buf[-1 - back][1]) + 1
            back += 1
        i = j - back
    return out


def split_table(items, max_chars):
    full = '\n'.join(t for _, t in items)
    if len(full) <= max_chars or len(items) <= 2:
        return [('table', items[0][0], items[-1][0], full)]
    hdr = items[:2]
    hdr_text = '\n'.join(t for _, t in hdr)
    out = []
    buf = []
    size = len(hdr_text)
    for row in items[2:]:
        add = 1 + len(row[1])
        if buf and size + add > max_chars:
            text = hdr_text + '\n' + '\n'.join(t for _, t in buf)
            sl = hdr[0][0] if not out else buf[0][0]
            out.append(('table', sl, buf[-1][0], text))
            buf = [row]
            size = len(hdr_text) + add
        else:
            buf.append(row)
            size += add
    if buf:
        text = hdr_text + '\n' + '\n'.join(t for _, t in buf)
        sl = hdr[0][0] if not out else buf[0][0]
        out.append(('table', sl, buf[-1][0], text))
    return out


def split_blockquote(items, max_chars, overlap_chars):
    full = '\n'.join(t for _, t in items)
    if len(full) <= max_chars:
        return [('quote', items[0][0], items[-1][0], full)]
    subs = []
    cur = []
    fence = None
    for item in items:
        _, line = item
        if fence:
            cur.append(item)
            if is_fence_close(line, *fence):
                subs.append(('qcode', cur))
                cur = []
                fence = None
            continue
        opened = is_fence_open(line)
        if opened:
            if cur:
                subs.append(('qprose', cur))
                cur = []
            fence = opened[1:]
            cur = [item]
            continue
        if re.match(r'^>\s*$', line):
            if cur:
                subs.append(('qprose', cur))
                cur = []
            continue
        if re.match(r'^>\s*\[tab\]', line) and cur:
            subs.append(('qprose', cur))
            cur = [item]
            continue
        cur.append(item)
    if cur:
        subs.append(('qcode' if fence else 'qprose', cur))
    out = []
    buf = []
    for kind, sub in subs:
        text = '\n'.join(t for _, t in sub)
        if len(text) > max_chars:
            if buf:
                out.append(('quote', buf[0][0], buf[-1][0], '\n'.join(t for _, t in buf)))
                buf = []
            if kind == 'qcode':
                out.extend(split_code_block(sub, max_chars, overlap_chars))
            else:
                out.extend(split_text_window(text, sub[0][0], sub[-1][0], max_chars, overlap_chars))
            continue
        cand = '\n>\n'.join(['\n'.join(t for _, t in buf), text]) if buf else text
        if buf and len(cand) > max_chars:
            out.append(('quote', buf[0][0], buf[-1][0], '\n'.join(t for _, t in buf)))
            buf = list(sub)
        else:
            if buf:
                buf.append((sub[0][0], '>'))
            buf.extend(sub)
    if buf:
        out.append(('quote', buf[0][0], buf[-1][0], '\n'.join(t for _, t in buf)))
    return out


def parse_blocks(section_lines, max_chars, overlap_chars):
    blocks = []
    i = 0
    total = len(section_lines)
    while i < total:
        _, line = section_lines[i]
        if not line.strip():
            i += 1
            continue
        if not line.startswith('>'):
            opened = is_fence_open(line)
            if opened:
                block = [section_lines[i]]
                i += 1
                while i < total:
                    block.append(section_lines[i])
                    if is_fence_close(section_lines[i][1], *opened[1:]):
                        i += 1
                        break
                    i += 1
                blocks.extend(split_code_block(block, max_chars, overlap_chars))
                continue
        if line.startswith('>'):
            block = []
            fence = None
            while i < total:
                _, cur_line = section_lines[i]
                if fence:
                    block.append(section_lines[i])
                    if is_fence_close(cur_line, *fence):
                        fence = None
                    i += 1
                    continue
                if not cur_line.startswith('>'):
                    break
                opened = is_fence_open(cur_line)
                if opened:
                    fence = opened[1:]
                block.append(section_lines[i])
                i += 1
            blocks.extend(split_blockquote(block, max_chars, overlap_chars))
            continue
        if '|' in line and i + 1 < total and TABLE_SEP.match(section_lines[i + 1][1]):
            block = [section_lines[i], section_lines[i + 1]]
            i += 2
            while (i < total and section_lines[i][1].strip() and '|' in section_lines[i][1]
                   and not is_fence_open(section_lines[i][1])):
                block.append(section_lines[i])
                i += 1
            blocks.extend(split_table(block, max_chars))
            continue
        if LIST_ITEM.match(line):
            items = []
            cur_item = [section_lines[i]]
            i += 1
            while i < total:
                _, cur_line = section_lines[i]
                if not cur_line.strip() or cur_line.startswith('>') or is_fence_open(cur_line):
                    break
                if '|' in cur_line and i + 1 < total and TABLE_SEP.match(section_lines[i + 1][1]):
                    break
                if LIST_ITEM.match(cur_line):
                    items.append(cur_item)
                    cur_item = [section_lines[i]]
                else:
                    cur_item.append(section_lines[i])
                i += 1
            items.append(cur_item)
            buf = []
            size = 0
            for item in items:
                it_text = '\n'.join(t for _, t in item)
                if len(it_text) > max_chars:
                    if buf:
                        blocks.append(('prose', buf[0][0][0], buf[-1][-1][0],
                                       '\n'.join(t for g in buf for _, t in g)))
                        buf, size = [], 0
                    blocks.extend(split_text_window(it_text, item[0][0], item[-1][0], max_chars, overlap_chars))
                    continue
                add = len(it_text) + (1 if buf else 0)
                if buf and size + add > max_chars:
                    blocks.append(('prose', buf[0][0][0], buf[-1][-1][0],
                                   '\n'.join(t for g in buf for _, t in g)))
                    buf = [item]
                    size = len(it_text)
                else:
                    buf.append(item)
                    size += add
            if buf:
                blocks.append(('prose', buf[0][0][0], buf[-1][-1][0],
                               '\n'.join(t for g in buf for _, t in g)))
            continue
        block = [section_lines[i]]
        i += 1
        while i < total:
            _, cur_line = section_lines[i]
            if (not cur_line.strip() or cur_line.startswith('>')
                    or is_fence_open(cur_line) or LIST_ITEM.match(cur_line)):
                break
            if '|' in cur_line and i + 1 < total and TABLE_SEP.match(section_lines[i + 1][1]):
                break
            block.append(section_lines[i])
            i += 1
        text = '\n'.join(t for _, t in block)
        blocks.extend(split_text_window(text, block[0][0], block[-1][0], max_chars, overlap_chars))
    return blocks


def chunk_markdown(text, max_chars=1600, overlap_chars=200):
    lines = text.splitlines()
    offset = 0
    if lines and lines[0] == '---' and '---' in lines[1:]:
        end_fm = lines.index('---', 1)
        if all(':' in l or not l.strip() or l[0].isspace() for l in lines[1:end_fm]):
            offset = end_fm + 1
    body = [(offset + i + 1, l) for i, l in enumerate(lines[offset:])]
    sections = []
    stack = []
    cur_heading = ''
    cur_lines = []
    fence = None
    for ln, line in body:
        if fence:
            cur_lines.append((ln, line))
            if is_fence_close(line, *fence):
                fence = None
            continue
        opened = is_fence_open(line)
        if opened:
            fence = opened[1:]
            cur_lines.append((ln, line))
            continue
        hm = HEADING.match(line)
        if hm:
            if cur_lines:
                sections.append((cur_heading, cur_lines))
            level = len(hm.group(1))
            title = hm.group(2).strip()
            while stack and stack[-1][0] >= level:
                stack.pop()
            stack.append((level, title))
            cur_heading = ' > '.join(t for _, t in stack)
            cur_lines = [(ln, line)]
            continue
        cur_lines.append((ln, line))
    if cur_lines:
        sections.append((cur_heading, cur_lines))

    chunks = []
    for heading, sec_lines in sections:
        if sec_lines and HEADING.match(sec_lines[0][1]) and not any(l.strip() for _, l in sec_lines[1:]):
            continue
        pieces = parse_blocks(sec_lines, max_chars, overlap_chars)
        if not pieces:
            continue
        buf = []
        buf_len = 0
        for kind, sl, el, ptext in pieces:
            add = len(ptext) + (2 if buf else 0)
            if buf and buf_len + add > max_chars and not (len(buf) == 1 and HEADING.match(buf[0][3])):
                chunks.append((heading, buf[0][1], buf[-1][2], '\n\n'.join(x[3] for x in buf)))
                prev_kind, prev_sl, prev_el, prev_text = buf[-1]
                buf = []
                buf_len = 0
                if overlap_chars > 0 and prev_kind == 'prose':
                    ov_text = prev_text[-overlap_chars:]
                    if len(prev_text) > overlap_chars:
                        sp = ov_text.find(' ')
                        if 0 <= sp < len(ov_text) - 1:
                            ov_text = ov_text[sp + 1:]
                    ov_text = ov_text.strip()
                    if ov_text and len(ov_text) + 2 + len(ptext) <= max_chars:
                        ov_sl = max(prev_sl, prev_el - ov_text.count('\n'))
                        buf = [('overlap', ov_sl, prev_el, ov_text)]
                        buf_len = len(ov_text)
            buf.append((kind, sl, el, ptext))
            buf_len = sum(len(x[3]) for x in buf) + 2 * (len(buf) - 1)
        if buf:
            chunks.append((heading, buf[0][1], buf[-1][2], '\n\n'.join(x[3] for x in buf)))
    if not chunks and text.strip():
        chunks.append(('', 1, len(lines), text.strip()))
    return chunks


def markdown_headings(text):
    headings = []
    fence = None
    for line in text.splitlines():
        if fence:
            if is_fence_close(line, *fence):
                fence = None
            continue
        opened = is_fence_open(line)
        if opened:
            fence = opened[1:]
            continue
        hm = HEADING.match(line)
        if hm:
            headings.append(hm.group(2).strip())
    return headings


def extract_title(text, fallback):
    lines = text.splitlines()
    if lines and lines[0] == '---' and '---' in lines[1:]:
        end_fm = lines.index('---', 1)
        for line in lines[1:end_fm]:
            key, sep, value = line.partition(': ')
            if sep and key.strip() == 'title' and value.strip():
                return value.strip()
    headings = markdown_headings(text)
    return headings[0] if headings else fallback


def normalize_doc_path(raw):
    path = Path(raw).expanduser()
    resolved = (path if path.is_absolute() else (Path.cwd() / path)).resolve()
    root = ROOT.resolve()
    try:
        return str(resolved.relative_to(root)), resolved
    except ValueError:
        return str(resolved), resolved


def index_document(db, path, title, content):
    db.execute('DELETE FROM chunks WHERE path=?', (path,))
    rows = chunk_markdown(content, config['chunk_max_chars'], config['chunk_overlap_chars'])
    db.executemany(
        'INSERT INTO chunks (path, chunk_index, title, heading, start_line, end_line, content) '
        'VALUES (?,?,?,?,?,?,?)',
        [(path, idx, title, heading, start_line, end_line, body)
         for idx, (heading, start_line, end_line, body) in enumerate(rows)],
    )
    return len(rows)


def require(ok, message):
    if not ok:
        raise ValueError(message)


def git(*args):
    result = subprocess.run(['git', *args], cwd=ROOT, capture_output=True, text=True)
    require(not result.returncode, 'Git failed: ' + result.stderr.strip() + '; check the repository and commit.')
    return result.stdout.strip()


def digest(data):
    return hashlib.sha256(data).hexdigest()


def safe(base, name):
    rel = Path(name)
    path = base / rel
    require(not rel.is_absolute() and '..' not in rel.parts and str(rel) == name
            and path.resolve() == base.resolve() / rel, f'Unsafe path: {name}; use a relative path without symlinks.')
    return path


def atomic(path, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False) as tmp:
        try:
            tmp.write(data)
            tmp.close()
            os.replace(tmp.name, path)
        finally:
            Path(tmp.name).unlink(missing_ok=True)


class Changes:
    # Keep the previous bytes until SQLite commits, including during archive removal.
    def __init__(self):
        self.before = {}

    def write(self, path, data, *, create=False):
        if create:
            require(not path.exists(), f'{path} exists; choose a different name.')
        old = path.read_bytes() if path.exists() else None
        if data == old and (data is None or path.stat().st_mode & 0o777 == 0o600):
            return
        self.before.setdefault(path, old)
        if data is None:
            path.unlink()
        else:
            atomic(path, data)

    def rollback(self):
        for path, old in reversed(self.before.items()):
            if old is None:
                path.unlink(missing_ok=True)
            else:
                atomic(path, old)


def slug(title):
    value = re.sub(r'[\W_]+', '_', title.lower()).strip('_')
    require(value, 'Empty slug; use letters or digits.')
    return value


def validate_title(title, area):
    require(1 <= len(title.split()) <= 4 and title == title.strip() and len(title.splitlines()) == 1,
            'Invalid header title; use 1 to 4 words on one line.')
    require(area in config['areas'], 'Invalid header area; choose an area in docstore.toml.')


def header(text):
    lines = text.splitlines()
    require(lines and lines[0] == '---' and '---' in lines[1:], 'missing header; restore the frontmatter')
    fields = {}
    for line in lines[1:lines.index('---', 1)]:
        key, sep, value = line.partition(': ')
        require(sep and value.strip() and key not in fields, f'bad header line: {line}; use key: value once')
        fields[key] = value
    return fields


def part_rows(text):
    section = re.search(r'(?ms)^## Sub-Specs\s*\n(.*?)(?=^## |\Z)', text)
    require(section, 'Missing Sub-Specs; restore the master table.')
    for line in section[1].splitlines():
        if not re.match(r'^\|\s*P(?:\?|\d)', line):
            continue
        row = [s.strip() for s in line.strip('|').split('|')]
        require(len(row) == 5 and re.fullmatch(r'P(?:\?|[1-9]\d*)', row[0]),
                f'Invalid part row; use five columns: {line}')
        yield line, row


def dependencies(value):
    return [] if value.lower() in ('none', '-', '') else [v.strip() for v in value.split(',')]


def read_state(db):
    families = {}
    for n, meta in db.execute('SELECT * FROM families ORDER BY number'):
        families[n] = Family(n, json.loads(meta))
    for n, part, meta in db.execute('SELECT * FROM parts ORDER BY number'):
        families[n].parts[part] = json.loads(meta)
    for n, key, owner, retired in db.execute('SELECT * FROM ids'):
        families[n].ids[key] = dict(owner=owner, retired=bool(retired))
    for path, n, kind, archived, content in db.execute(
            'SELECT path, family, type, archived, content FROM documents WHERE family IS NOT NULL ORDER BY path'):
        families[n].docs[path] = dict(type=kind, archived=bool(archived), content=content)
    return families


class Family:
    def __init__(self, number, meta):
        self.n = number
        self.nn = f'{number:02}'
        self.meta = meta
        self.stem = self.nn + '_' + meta['slug']
        self.base = WORK / meta['area']
        self.main = str(self.base / 'spec' / (self.stem + '.md'))
        self.parts = {}
        self.ids = {}
        self.docs = {}

    def fields(self, kind):
        return dict(title=self.meta['title'], area=self.meta['area'], type=kind,
                    family=self.nn)

    def active(self):
        return {p: part for p, part in self.parts.items() if not part['retired']}

    def part_file(self, p):
        return f'{p:02}_' + self.parts[p]['name'] + '.md'

    def scope(self, p):
        if p is not None:
            require(p in self.active(), 'Unknown part; use an active part number.')
        return f'{p or 0}.' if self.meta['master'] else ''

    def next_id(self, prefix, p):
        scope = '' if prefix == 'DEC' else self.scope(p)
        if prefix == 'FIND':
            reviews = [int(k.split('.')[-1].split('-')[-1]) for k, v in self.ids.items()
                       if k.startswith('REVIEW-' + scope) and not v['retired']]
            require(reviews, 'No review; create a review first.')
            scope += str(max(reviews)) + '.'
        start = prefix + '-' + scope
        return start + str(1 + max((int(k[len(start):]) for k in self.ids
                                    if k.startswith(start) and k[len(start):].isdigit()), default=0))

    def classify(self, path):
        rel = Path(path).relative_to(self.base)
        name = rel.name
        stem = re.escape(self.stem)
        if len(rel.parts) == 4 and rel.parts[:3] == ('spec', self.stem, 'diagrams'):
            return 'DIAGRAM', None, None
        for folder, kind in [('spec', 'SPEC'), ('plans', 'PLAN')]:
            if str(rel) == f'{folder}/{self.stem}.md':
                return kind, None, None
            if rel.parent == Path(folder) / self.stem:
                for p in self.active():
                    if name == self.part_file(p):
                        return kind + '-SUB', p, None
        if rel.parent == Path('summary'):
            for kind in ('FACTS', 'DECISIONS'):
                if name == self.stem + '_' + kind.lower() + '.md':
                    return kind, None, None
            for p in self.active():
                if name == self.stem + '_facts_' + self.part_file(p):
                    return 'FACTS-SUB', p, None
        match = re.fullmatch(r'reviews/' + stem + r'_review_(?:(\d+)_)?([1-9]\d*)\.md', str(rel))
        if match:
            p = int(match[1]) if match[1] else None
            require(bool(match[1]) == self.meta['master'], 'Invalid review path; restore the review number.')
            return 'REVIEW', p or None, 'REVIEW-' + self.scope(p or None) + match[2]
        raise ValueError(f'Unexpected file or part: {path}; restore its original path.')

    def validate_doc(self, path, text, kind, p, review):
        if kind == 'DIAGRAM':
            require(not text.startswith('---\n'), 'diagram has a header; remove it')
            return
        fields = header(text)
        expected = self.fields(kind)
        if kind.endswith('-SUB'):
            expected['part'] = f'P{p}'
        if kind.startswith('SPEC'):
            status = fields.get('status')
            require(status in ('draft', 'approved'), 'wrong header status; use draft or approved')
            expected['status'] = status
            if status == 'approved':
                require(not re.search(r'\{[^{}\n]+\}', text), 'placeholder in approved spec; fill it in')
        if review:
            expected['review'] = review
            require(re.search(r'^# ' + re.escape(review) + ':', text, re.M), 'restore the review heading')
        if kind.startswith('FACTS') or kind == 'DECISIONS':
            expected.update(source=self.stem, commit=fields.get('commit'))
            require(re.fullmatch('[a-f0-9]{40,64}', fields.get('commit', '')), 'invalid header commit; use a full hash')
        require(fields == expected, f'header mismatch; use {expected}')
        if path == self.main:
            require(('## Sub-Specs' in text) == self.meta['master'], 'restore the original spec mode')

    def validate_parts(self, text):
        rows = {}
        for _, (key, link, _, needs, status) in part_rows(text):
            require(key != 'P?', 'Pending part; run new parts.')
            p = int(key[1:])
            require(p not in rows and p in self.active(), f'Duplicate, retired or unknown part {key}; use new parts.')
            name = self.part_file(p)
            require(link == f'[{name}]({self.stem}/{name})', f'Wrong part link; restore {name}.')
            rows[p] = (dependencies(needs), status.strip('`'))
        ready = set()
        while len(ready) < len(rows):
            more = {f'P{p}' for p, (needs, _) in rows.items() if set(needs) <= ready} - ready
            require(more, 'Unknown or circular Requires; use existing independent parts.')
            ready.update(more)
        return rows

    def save(self, db):
        db.execute('INSERT INTO families VALUES (?,?) ON CONFLICT(number) DO UPDATE SET metadata=excluded.metadata',
                   (self.n, json.dumps(self.meta)))
        db.execute('DELETE FROM parts WHERE family=?', (self.n,))
        db.execute('DELETE FROM ids WHERE family=?', (self.n,))
        db.execute('DELETE FROM chunks WHERE path IN (SELECT path FROM documents WHERE family=?)', (self.n,))
        db.execute('DELETE FROM documents WHERE family=?', (self.n,))
        db.executemany('INSERT INTO parts VALUES (?,?,?)',
                       [(self.n, p, json.dumps(v)) for p, v in self.parts.items()])
        db.executemany('INSERT INTO ids VALUES (?,?,?,?)',
                       [(self.n, k, v['owner'], v['retired']) for k, v in self.ids.items()])
        for path, d in self.docs.items():
            db.execute('INSERT INTO documents (path, family, type, archived, title, area, content) '
                       'VALUES (?,?,?,?,?,?,?)',
                       (path, self.n, d['type'], d['archived'], self.meta['title'], self.meta['area'], d['content']))
            index_document(db, path, self.meta['title'], d['content'])

    def reconcile(self, sync=False, pending=False):
        problems = []
        disk = {}
        for folder in FOLDERS:
            base = self.base / folder
            if not (ROOT / base).exists():
                continue
            for file in (ROOT / base).rglob('*.md'):
                name = file.relative_to(ROOT / base).parts[0]
                # A report that was written by hand has no `_review_` in its name, and is not stored.
                manual = folder == 'reviews' and not name.startswith(self.stem + '_review_')
                if name.startswith(self.nn + '_') and not manual:
                    path = str(file.relative_to(ROOT))
                    disk[path] = safe(ROOT, path).read_bytes().decode()
        for path, doc in self.docs.items():
            if doc['archived']:
                if path in disk:
                    problems.append(f'{path}: archived file restored; remove the extra copy')
                disk[path] = doc['content']
            elif path not in disk and not sync:
                problems.append(f'{path}: only in store; restore or sync')
        if self.meta['retired'] and disk:
            problems.append(f'{self.main}: retired family; use new spec')
        if sync and not disk:
            self.meta['retired'] = True
        elif not self.meta['retired'] and self.main not in disk:
            problems.append(f'{self.main}: missing main spec; restore it')
        if self.meta['master'] and self.main in disk:
            text = disk[self.main]
            if pending:
                for line, row in part_rows(text):
                    if row[0] == 'P?':
                        text = text.replace(line + '\n', '', 1)
                disk[self.main] = text
            try:
                rows = self.validate_parts(text)
                for p in self.active():
                    path = str(self.base / 'spec' / self.stem / self.part_file(p))
                    if p not in rows and sync and path not in disk:
                        self.parts[p]['retired'] = True
                    elif p not in rows or path not in disk:
                        problems.append(f'{path}: part P{p} mismatch; restore row and file or remove both and sync')
            except ValueError as exc:
                problems.append(f'{self.main}: {exc}')
        if self.meta['retired']:
            for part in self.parts.values():
                part['retired'] = True
        if sync and self.main in disk:
            fields = header(disk[self.main])
            validate_title(fields.get('title', ''), fields.get('area'))
            self.meta['title'] = fields['title']
        docs = {}
        for path, data in disk.items():
            old = self.docs.get(path)
            if not sync and not old:
                problems.append(f'{path}: only in documents; sync or remove')
            elif not sync and data != old['content']:
                problems.append(f'{path}: content differs; review and sync')
            try:
                kind, p, review = self.classify(path)
                self.validate_doc(path, data, kind, p, review)
                docs[path] = dict(type=kind, archived=bool(old and old['archived']), content=data)
            except ValueError as exc:
                problems.append(f'{path}: {exc}')
        if sync:
            self.docs = docs
        else:
            problems += self.drift(docs, 'approved')
        return problems + self.audit(docs, sync)

    def audit(self, docs, sync, links=True):
        errors = []
        owners = {}
        refs = set()
        for path, doc in docs.items():
            kind, p, review = self.classify(path)
            text = re.sub(r'<!--.*?-->', '', doc['content'], flags=re.S)
            if review:
                owners[review] = path
            for link in re.findall(r'\]\(([^)\s]+)\)', text) if links else ():
                if '{' in link or urlsplit(link).scheme or link.startswith('/'):
                    continue
                target = (ROOT / path).parent / unquote(urlsplit(link).path)
                if not urlsplit(link).path:
                    target = ROOT / path
                rel = os.path.relpath(target, ROOT)
                broken = rel not in docs and not target.is_file()
                fragment = unquote(urlsplit(link).fragment)
                if not broken and fragment and target.suffix == '.md':
                    source = docs[rel]['content'] if rel in docs else target.read_text()
                    headings = markdown_headings(source)
                    broken = fragment not in {re.sub(r'[^\w -]', '', h.lower()).replace(' ', '-')
                                              for h in headings}
                if broken:
                    errors.append(f'{path}: broken link {link}; fix the target')
            for line in text.splitlines():
                for match in ID.finditer(line):
                    num, prefix, suffix = match.groups()
                    key = f'{prefix}-{suffix}'
                    before = line[:match.start()].strip()
                    definition = (
                        (kind.startswith('SPEC') and prefix in SPEC_IDS and before == '|')
                        or (kind.startswith('PLAN') and prefix == 'TASK' and re.fullmatch(r'- \[[ xX]\] \*\*', before))
                        or (review and prefix == 'FIND' and before == '###')
                        or (kind == 'DECISIONS' and prefix == 'DEC' and before in ('- **', '###')))
                    if not definition or num:
                        refs.add((path, int(num or self.n), key))
                        continue
                    scope = '' if prefix == 'DEC' else self.scope(p)
                    if prefix == 'FIND':
                        scope = review.split('-')[1] + '.'
                    if not re.fullmatch(re.escape(scope) + '[1-9][0-9]*', suffix):
                        errors.append(f'{path}: wrong ID {key}; use {prefix}-{scope}N')
                    if key in owners:
                        errors.append(f'{path}: duplicate {key}; keep one definition in {owners[key]}')
                    owners[key] = path
        for key, path in owners.items():
            old = self.ids.get(key)
            if old and (old['retired'] or old['owner'] != path):
                errors.append(f'{path}: retired or moved {key}; allocate a new ID')
            elif sync:
                self.ids[key] = dict(owner=path, retired=False)
            elif not old:
                errors.append(f'{path}: {key} only in documents; sync')
        for key, old in self.ids.items():
            if key not in owners and not old['retired']:
                if sync:
                    old['retired'] = True
                else:
                    errors.append(f'{old["owner"]}: missing {key}; restore or sync')
        for path, n, key in sorted(refs):
            if n == self.n:
                valid = key in owners
            else:
                valid = n in families and not families[n].ids.get(key, {}).get('retired', True)
            if not valid:
                errors.append(f'{path}: undefined {key}; define it or fix the reference')
        return errors

    def drift(self, docs, status=None):
        # A draft spec is still changing, so only an approved spec makes a differing copy an error.
        problems = []
        specs = {path: d['content'] for path, d in docs.items() if d['type'].startswith('SPEC')}
        for path, doc in docs.items():
            if not doc['type'].startswith('PLAN') or doc['archived']:
                continue
            own = {self.main, path.replace('/plans/', '/spec/', 1)} & specs.keys()
            if status and any(header(specs[k]).get('status') != status for k in own):
                continue
            wanted = self.with_requirements(path, doc['content'], specs)
            if wanted == doc['content']:
                continue
            old, new = ({line for block in re.findall(REQUIREMENTS, text) for line in block.splitlines()}
                        for text in (doc['content'], wanted))
            # The first ID in a row is its own. The other lines only name rows.
            changed = sorted({m[0] for line in old ^ new
                              for m in list(ID.finditer(line))[:1 if line.startswith('|') else None]})
            problems.append(f'{path}: {", ".join(changed) or "Requirements"} differs from the spec; '
                            f'read the change, then run requirements {self.nn}')
        return problems

    def with_requirements(self, path, text, specs):
        # Puts the spec rows of each phase under its Requirements heading. A row is only in the first phase that needs it.
        shown = {}

        def move(match, source):
            # A link in the spec starts in another folder than the plan.
            url = urlsplit(match[1])
            if url.scheme or match[1].startswith('/'):
                return match[0]
            target = (Path(source).parent / url.path) if url.path else Path(source)
            link = os.path.relpath(ROOT / target, (ROOT / path).parent)
            return f']({link}{"#" + url.fragment if url.fragment else ""})'

        def fill(phase):
            lines = re.findall(r'(?m)^  - Proves: (.*)$', phase[0])
            keys_in = list(dict.fromkeys(f'{m[2]}-{m[3]}' for m in ID.finditer(', '.join(lines)) if not m[1]))
            first = re.search(r'(?m)^- \[[ xX]\] \*\*TASK-', phase[0])
            if not first:
                return phase[0]
            parts = []
            for source, spec in specs.items():
                for _, head, line, rows in spec_tables(spec):
                    rows = [row for row in rows if (key := row.split('|')[1].strip()) in keys_in and key not in shown]
                    if rows:
                        parts.append(head + line + ''.join(
                            re.sub(r'\]\(([^)\s]+)\)', lambda m: move(m, source), row) for row in rows))
            above = [f'{key} in {shown[key]}' for key in keys_in if key in shown]
            if above:
                parts.append(f'Shown earlier: {", ".join(above)}.\n')
            shown.update({key: phase[1] for key in keys_in if key not in shown})
            body = '### Requirements\n\n' + '\n'.join(parts or ['None.\n']) + '\n'
            if re.search(REQUIREMENTS, phase[0]):
                return re.sub(REQUIREMENTS, lambda _: body, phase[0], count=1)
            return phase[0][:first.start()] + body + phase[0][first.start():]

        return re.sub(r'(?ms)^## (Phase \d+): .*?(?=^## |\Z)', fill, text)

    def current(self, kind):
        # Reads the files, because a document that is being filled in is not synced yet.
        texts = {}
        for path, doc in self.docs.items():
            if doc['type'].split('-')[0] == kind:
                file = safe(ROOT, path)
                texts[path] = file.read_text() if not doc['archived'] and file.exists() else doc['content']
        return texts

    def requirements(self, changes):
        output = []
        for path, text in self.current('PLAN').items():
            if self.docs[path]['archived']:
                continue
            wanted = self.with_requirements(path, text, self.current('SPEC'))
            if wanted != text:
                changes.write(safe(ROOT, path), wanted.encode())
                output.append(path)
        return output or ['No change']

    def tasks(self, wanted):
        texts = {kind: {path: re.sub(r'<!--.*?-->', '', text, flags=re.S) + '\n'
                        for path, text in self.current(kind).items()} for kind in ('PLAN', 'SPEC')}
        output, found, proves = [], set(), set()
        for path, text in texts['PLAN'].items():
            blocks = [m for m in re.finditer(r'(?m)^- \[[ xX]\] \*\*(TASK-[\d.]+):.*\n(?:  .*\n)*', text)
                      if m[1] in wanted]
            for block in blocks:
                found.add(block[1])
                line = re.search(r'(?m)^  - Proves: (.*)$', block[0])
                proves.update(f'{m[2]}-{m[3]}' for m in ID.finditer(line[1] if line else '') if not m[1])
            if blocks:
                output.append(f'# {path}\n\n' + ''.join(m[0] for m in blocks))
                for section, head, line, rows in spec_tables(text):
                    rows = [row for row in rows if {m[0] for m in ID.finditer(row.split('|')[-2])} & set(wanted)]
                    if section == 'File Coverage' and rows:
                        output.append(f'## {section}\n\n' + head + line + ''.join(rows))
        missing = [key for key in wanted if key not in found]
        require(not missing, f'Unknown {", ".join(missing)}; use task IDs from the plans.')
        for path, text in texts['SPEC'].items():
            tables = []
            for section, head, line, rows in spec_tables(text):
                # A row is found by its own ID. In the test tables it is found by the IDs that it proves.
                if section not in ('Tests', 'Shared Tests'):
                    keys_in = [{row.split('|')[1].strip()} for row in rows]
                else:
                    keys_in = [{m[0] for m in ID.finditer(row.split('|')[3])} for row in rows]
                rows = [row for row, found_keys in zip(rows, keys_in) if found_keys & proves]
                if rows:
                    tables.append(f'## {section}\n\n' + head + line + ''.join(rows))
            if tables:
                output.append(f'# {path}\n\n' + '\n'.join(tables))
        return output

    def render(self, template, path, changes, p=None, review=None, commits=None):
        path = str(path)
        require(path not in self.docs, f'{path} already exists; use the existing document.')
        kind, _, _ = self.classify(path)
        text = (ROOT / 'docs/templates' / (template + '.md')).read_text()
        if text.startswith('---\n'):
            text = text.split('---\n', 2)[2].lstrip()
        text = re.sub(r'^<!-- Copy to .*?-->\s*', '', text, flags=re.S)
        if kind == 'PLAN-SUB':
            # One template serves both modes. It is written for a single plan, which is one folder higher.
            text = text.replace(' <!-- sub -->', '').replace('{NN}: {Title}', '{NN}.P1: {Part title}')
            text = text.replace('[NN_slug.md](../spec/NN_slug.md)', '[PP_part.md](../spec/NN_slug/PP_part.md)')
            text = text.replace('](../', '](../../')
            text = re.sub(r'\b([A-Z]+)-(\d+)\b(?!\.)', rf'\g<1>-{p}.\2', text)
        elif kind == 'PLAN':
            text = re.sub(r'(?m)^.* <!-- sub -->\n', '', text)
        # A standalone template copy may not include the repository's rules.
        def rule_link(match):
            if (ROOT / path).parent.joinpath(match[2]).is_file():
                return match[0]
            return match[1]
        text = re.sub(r'\[([^\]]+)\]\(([^)]*\.claude/rules/[^)]+)\)', rule_link, text)
        text = text.replace('NN_slug', self.stem).replace('{NN}', self.nn)
        text = text.replace('{Title}', self.meta['title']).replace('{feature}', self.meta['area'])
        if kind.endswith('-SUB'):
            text = text.replace('PP_part.md', self.part_file(p)).replace('{Part title}', self.parts[p]['title'])
            text = re.sub(r'\bP1\b', f'P{p}', text)
            text = re.sub(r'\b([A-Z]+)-1\.', rf'\g<1>-{p}.', text)
        if template.endswith('spec_master'):
            text = re.sub(r'(?m)^\| P[12] \|.*\n', '', text)
        if template.endswith('plan_master'):
            rows = self.validate_parts(self.docs[self.main]['content'])
            waves = {}
            while len(waves) < len(rows):
                for part, (needs, _) in rows.items():
                    if set(needs) <= waves.keys():
                        waves[f'P{part}'] = 1 + max((waves[k] for k in needs), default=0)
            lines = []
            for part, (needs, _) in rows.items():
                name = self.part_file(part)
                link = f'[{name}]({self.stem}/{name})' if self.ready(part, rows) else name
                lines.append(f'| Wave {waves[f"P{part}"]} | P{part} | {", ".join(needs) or "None"} | {link} |')
            text = re.sub(r'(?m)(^\| Wave [12] \|.*\n)+', lambda _: '\n'.join(lines) + '\n', text)
        if review:
            suffix = review.split('-')[1]
            text = text.replace('REVIEW-1', review).replace('FIND-1.', f'FIND-{suffix}.')
            text = text.replace('{last_reviewed_commit}', commits[0]).replace('{new_commit}', commits[1])
            text = re.sub(r'\b(REQ|TASK)-(\d+)', lambda m: m[1] + '-' + self.scope(p) + m[2], text)
            if p:
                text = text.replace(f'[{self.stem}.md]', f'[{self.part_file(p)}]').replace(
                    f'/{self.stem}.md)', f'/{self.stem}/{self.part_file(p)})')
        # Template examples may refer to rows that the author removed.
        if kind in ('PLAN', 'PLAN-SUB', 'REVIEW', 'SPEC-SUB'):
            def example(match):
                key = match[0]
                if match[2] in ('FIND', 'REVIEW') or (kind.startswith('PLAN') and match[2] == 'TASK'
                                                      and f'**{key}:' in text):
                    return key
                if kind == 'SPEC-SUB' and f'\n| {key} |' in text:
                    return key
                if key in self.ids and not self.ids[key]['retired']:
                    return key
                return '{' + match[2] + ' reference}'
            text = ID.sub(example, text)
        if kind.startswith('PLAN'):
            text = self.with_requirements(path, text, self.current('SPEC'))
        if kind != 'DIAGRAM':
            fields = self.fields(kind)
            if kind.startswith('SPEC'):
                fields['status'] = 'draft'
            if kind.endswith('-SUB'):
                fields['part'] = f'P{p}'
            if review:
                fields['review'] = review
            if kind.startswith('FACTS') or kind == 'DECISIONS':
                fields.update(source=self.stem, commit=git('rev-parse', 'HEAD'))
            text = '---\n' + ''.join(f'{k}: {v}\n' for k, v in fields.items()) + '---\n\n' + text
        changes.write(safe(ROOT, path), text.encode(), create=True)
        return path

    def add_parts(self, changes):
        file = safe(ROOT, self.main)
        text = file.read_text()
        pending = []
        names = {part['name']: f'P{p}' for p, part in self.active().items()}
        for line, row in part_rows(text):
            if row[0] != 'P?':
                continue
            name = slug(row[1])
            require(name not in names, f'Duplicate part {name}; use a different short name.')
            p = max(self.parts, default=0) + 1
            self.parts[p] = dict(name=name, title=row[1], retired=False)
            names[name] = f'P{p}'
            pending.append((line, row, p))
        require(pending, 'No P? row; add one to Sub-Specs.')
        paths = []
        for line, row, p in pending:
            name = self.part_file(p)
            row[0] = f'P{p}'
            row[1] = f'[{name}]({self.stem}/{name})'
            row[3] = ', '.join(names.get(slug(k), k) for k in dependencies(row[3])) or 'None'
            text = text.replace(line, '| ' + ' | '.join(row) + ' |', 1)
            paths.append(self.render('specs/final/spec_sub', file.relative_to(ROOT).with_suffix('') / name, changes, p))
        self.validate_parts(text)
        changes.write(file, text.encode())
        return [self.main] + paths

    def add_section(self, name, p, changes):
        planning = name in PLAN_SECTIONS
        scope = self.scope(p)
        require(p or not self.meta['master'] or name == 'user_check', 'Master; supply --part N.')
        rel = f'{self.stem}/{self.part_file(p)}' if p else self.stem + '.md'
        path = str(self.base / ('plans' if planning else 'spec') / rel)
        require(path in self.docs, 'No plan; run new plan first.')
        text = self.docs[path]['content'].rstrip('\n') + '\n'
        spec = self.docs[str(self.base / 'spec' / rel)]['content']
        template = (ROOT / 'docs/templates' / ('plans' if planning else 'specs/final') / 'sections'
                    / (name + '.md')).read_text()

        def block(marker):
            found = re.search(f'<!-- {marker} START -->(.*?)<!-- {marker} END -->', template, re.S)
            require(found, f'Missing {marker} markers; restore the {name} section template.')
            return found[1].strip() + '\n'

        body = block('PLAN' if planning else 'SPEC')
        rows = re.findall(r'(?m)^For `([^`]+)`[^\n]*:\n\n\|.*\n\|[-|]+\|\n((?:\|.*\n)+)', template)
        gate = None
        if name == 'user_check':
            gates = re.findall(r'(?m)^\| (G-[\d.]+) \|.*\| User:', spec)
            gate = next((g for g in gates if f'## User Check: {g}\n' not in text), None)
            require(gate, 'No User: gate without a check; add the gate to the spec first.')

            def fill(value):
                return value.replace('G-6', gate)
        elif planning:
            prefix = PLAN_SECTIONS[name]
            require(any(k.startswith(f'{prefix}-{scope}') and not v['retired'] for k, v in self.ids.items()),
                    f'No {prefix} ID in the spec; add its section to the spec first.')
            start, first = re.fullmatch(r'(.*\D)(\d+)', self.next_id('TASK', p)).groups()
            phase = 1 + max(map(int, re.findall(r'(?m)^## Phase (\d+):', text)), default=0)

            def example(match):
                # Gate numbers depend on which sections the spec has, so the example number can be another gate.
                key = f'{match[2]}-{scope}{match[3]}'
                known = match[2] != 'G' and key in self.ids and not self.ids[key]['retired']
                return key if known else '{' + match[2] + ' reference}'

            def fill(value):
                value = ID.sub(example, value).replace('{N}', str(phase))
                return re.sub(r'TASK-\{n(?:\+(\d+))?\}', lambda m: f'{start}{int(first) + int(m[1] or 0)}', value)
        else:
            require(header(spec)['status'] == 'draft', 'Approved spec; ask the user to set it to draft and sync.')
            used = {}
            for _, prefix, number in ID.findall(body + ''.join(r for _, r in rows)):
                used.setdefault(prefix, set()).add(int(number))
            new = {}
            for prefix, numbers in used.items():
                start, first = re.fullmatch(r'(.*\D)(\d+)', self.next_id(prefix, p)).groups()
                new.update({f'{prefix}-{n}': f'{start}{int(first) + i}' for i, n in enumerate(sorted(numbers))})

            def fill(value):
                return ID.sub(lambda m: new[m[0]], value)
        body = fill(body)

        def headings(value):
            return set(re.findall(r'(?m)^## (?:Phase \d+: )?(.+)$', value))
        require(not headings(body) & headings(text), f'Section {name} already exists; edit it in {path}.')

        before = '## File List' if not planning else '## Final Gates' if gate else '## Phase '
        places = [m.start() for m in re.finditer('(?m)^' + before, text)]
        require(places, f'Missing {before.strip()}; restore the heading.')
        pos = places[0]
        text = text[:pos] + body + '\n' + text[pos:]
        for heading, lines in rows:
            section = re.search(rf'(?ms)^## {re.escape(heading)}\n.*?(?=^## |\Z)', text)
            table = list(re.finditer(r'(?m)^\|.*\n', section[0])) if section else []
            require(table, f'Missing {heading} table; restore it.')
            if gate and f'| {gate} |' in section[0]:
                continue
            pos = section.start() + table[-1].end()
            text = text[:pos] + fill(lines) + text[pos:]
        paths = [path]
        if planning:
            text = self.with_requirements(path, text, self.current('SPEC'))
        else:
            file = (f'{p:02}_' if p else '') + name + '.md'
            diagram = str(self.base / 'spec' / self.stem / 'diagrams' / file)
            link = f'[{file}]({"" if p else self.stem + "/"}diagrams/{file})'
            text, count = re.subn(r'(?m)^- \*\*Diagram:\*\*.*$', lambda m: f'{m[0]}, {link}', text, count=1)
            require(count, 'Missing Diagram line; restore it at the top of the spec.')
            title = f'# {self.nn}{f".P{p}" if p else ""}: {self.parts[p]["title"] if p else self.meta["title"]} {name}'
            changes.write(safe(ROOT, diagram), f'{title}\n\n{block("DIAGRAM")}'.encode(), create=True)
            paths.append(diagram)
        changes.write(safe(ROOT, path), text.encode())
        return paths

    @staticmethod
    def ready(p, rows):
        return all(rows[int(name[1:])][1] == 'pass' for name in rows[p][0])

    def generate(self, args, changes):
        master = self.meta['master']
        mode = 'master' if master else 'single'
        def make(template, path, p=None, **kw):
            return self.render(template, self.base / path, changes, p, **kw)
        stem = self.stem
        if args.kind == 'spec':
            return [make('specs/final/spec_' + mode, f'spec/{stem}.md'),
                    make('specs/final/diagram', f'spec/{stem}/diagrams/flow.md')]
        if args.kind == 'parts':
            require(master, 'Not a master; use a master spec.')
            return self.add_parts(changes)
        if args.kind == 'section':
            return self.add_section(args.name, args.part, changes)
        if args.kind == 'plan':
            spec = self.docs[self.main]['content']
            require(header(spec)['status'] == 'approved', 'Ask the user to approve the spec and sync.')
            require(not re.search(r'(?m)^\| D-.*\| `blocking`', spec), 'Resolve blocking decisions before planning.')
            paths = []
            plan = f'plans/{stem}.md'
            if str(self.base / plan) not in self.docs:
                paths.append(make('plans/plan_master' if master else 'plans/plan', plan))
            if master:
                rows = self.validate_parts(spec)
                for p in rows:
                    sub = f'plans/{stem}/{self.part_file(p)}'
                    if self.ready(p, rows) and str(self.base / sub) not in self.docs:
                        paths.append(make('plans/plan', sub, p))
            return paths or [str(self.base / plan)]
        if args.kind == 'review':
            require(not git('status', '--porcelain'), 'Dirty worktree; commit or stash changes first.')
            key = self.next_id('REVIEW', args.part)
            scope = self.scope(args.part)
            previous = self.meta['reviewed'].get(scope)
            require(previous or args.start, 'First review; supply --from COMMIT.')
            require(not previous or not args.start, 'Remove --from; use the previous review endpoint.')
            start = previous or git('rev-parse', '--verify', '--end-of-options', args.start + '^{commit}')
            end = git('rev-parse', 'HEAD')
            git('merge-base', '--is-ancestor', start, end)
            self.meta['reviewed'][scope] = end
            start_key, number = re.fullmatch(r'(.*\D)(\d+)', key).groups()
            reviews = [f'{start_key}{int(number) + i}' for i in range(2 if args.split else 1)]
            return [make('reviews/review', f'reviews/{stem}_review_{key.split("-")[1].replace(".", "_")}.md', args.part,
                         review=key, commits=(start, end)) for key in reviews]
        paths = [make('summarizer/' + name, f'summary/{stem}_{name}.md') for name in ('facts', 'decisions')]
        if args.parts:
            for p in self.active():
                paths.append(make('summarizer/facts', f'summary/{stem}_facts_{self.part_file(p)}', p))
        return paths


def export_all(changes):
    manifest = {}
    for family in families.values():
        docs = {}
        for path, doc in family.docs.items():
            data = doc['content'].encode()
            changes.write(safe(export_dir, path), data)
            docs[path] = dict(type=doc['type'], archived=doc['archived'], sha256=digest(data))
        manifest[family.nn] = dict(metadata=family.meta, parts=family.parts, ids=family.ids, documents=docs)
    changes.write(ids_file, (json.dumps(manifest, indent=2, sort_keys=True, ensure_ascii=False) + '\n').encode())


def keys(value, names):
    require(isinstance(value, dict) and set(value) == set(names.split()), f'Invalid fields; expected {names}.')


def import_all(db):
    require(not families, 'Store already has content; import into an empty store.')
    manifest = json.loads(ids_file.read_bytes())
    for nn, entry in manifest.items():
        keys(entry, 'metadata parts ids documents')
        meta = entry['metadata']
        keys(meta, 'title area slug master retired reviewed')
        validate_title(meta['title'], meta['area'])
        f = Family(int(nn), meta)
        require(f.n > 0 and nn == f.nn and slug(meta['slug']) == meta['slug'], 'Invalid family; restore ids.json.')
        families[f.n] = f
        for num, part in entry['parts'].items():
            keys(part, 'name title retired')
            require(int(num) > 0 and str(int(num)) == num and slug(part['title']) == part['name'],
                    'Invalid part; restore ids.json.')
            f.parts[int(num)] = part
        for key, info in entry['ids'].items():
            keys(info, 'owner retired')
            safe(ROOT, info['owner'])
            require(ID.fullmatch(key), 'Invalid ID; restore ids.json.')
            f.ids[key] = info
        for path, doc in entry['documents'].items():
            keys(doc, 'type archived sha256')
            file = safe(export_dir, path)
            require(path.endswith('.md') and f.classify(path)[0] == doc['type'], f'Invalid path: {path}; restore ids.json.')
            data = file.read_bytes()
            require(digest(data) == doc['sha256'], f'Hash mismatch: {path}; restore the exported file.')
            f.docs[path] = dict(type=doc['type'], archived=doc['archived'], content=data.decode())
    for f in families.values():
        for path, doc in f.docs.items():
            f.validate_doc(path, doc['content'], *f.classify(path))
        require(f.meta['retired'] == (not f.docs) and (not f.docs or f.main in f.docs),
                'Incomplete family; restore the export.')
        if f.meta['master'] and f.docs:
            require(set(f.validate_parts(f.docs[f.main]['content'])) == set(f.active()),
                    'Parts mismatch; restore the export.')
        checked(f.audit(f.docs, False, links=False))
        f.save(db)


def select_family(value):
    if value.isdecimal() and int(value) in families:
        return families[int(value)]
    path = os.path.relpath(value, ROOT)
    for f in families.values():
        if path == f.main:
            return f
        if path in f.docs:
            raise ValueError(f'Not a main spec; use {f.main}.')
    raise ValueError('Unknown family; use the family number or main spec path.')


def search(db, args):
    require(args.limit > 0, 'Invalid limit; use a positive integer.')
    words = ' '.join(args.words)
    if not re.search(r'\w', words):
        return []
    query = ' AND '.join('"' + word.replace('"', '""') + '"' for word in args.words)
    rows = db.execute("""
        SELECT d.family, c.title, COALESCE(json_extract(f.metadata,'$.area'), d.area), d.type, c.path,
               c.chunk_index, c.heading, c.start_line, c.end_line,
               snippet(chunks_fts, 2, char(31), char(30), '…', 16),
               snippet(chunks_fts, -1, '[', ']', '…', 16), d.archived
        FROM chunks_fts
        JOIN chunks c ON c.id = chunks_fts.rowid
        JOIN documents d ON d.path = c.path
        LEFT JOIN families f ON f.number = d.family
        WHERE chunks_fts MATCH ? AND (d.type IN ('FACTS','FACTS-SUB','DECISIONS','DOC') OR (? AND d.archived))
        AND (? IS NULL OR d.type=?) AND (? IS NULL OR COALESCE(json_extract(f.metadata,'$.area'), d.area)=?)
        ORDER BY bm25(chunks_fts, 3.0, 2.0, 1.0), c.path, c.chunk_index LIMIT ?
    """, (query, args.archive, args.type, args.type, args.area, args.area, args.limit))
    return [dict(family=(f'{n:02}' if n is not None else '-'), title=title, area=area, type=kind, path=path,
                 chunk=chunk_index, heading=heading, start_line=start_line, end_line=end_line,
                 snippet=(body_snip.replace('\x1f', '[').replace('\x1e', ']') if '\x1f' in body_snip else any_snip),
                 archived=bool(archived))
            for n, title, area, kind, path, chunk_index, heading, start_line, end_line,
            body_snip, any_snip, archived in rows]


def add_document(db, args):
    stored_path, file_path = normalize_doc_path(args.path)
    require(file_path.is_file(), f'File not found: {args.path}; supply an existing Markdown file.')
    existing = db.execute('SELECT family FROM documents WHERE path=?', (stored_path,)).fetchone()
    require(not existing or existing[0] is None,
            f'{stored_path}: managed family document; use sync instead of add.')
    area = args.area or ''
    if area:
        require(bool(re.fullmatch(r'[\w][\w-]*', area)), 'Invalid area; use letters, digits, _ or -.')
    content = file_path.read_bytes().decode()
    title = args.title.strip() if args.title else extract_title(content, file_path.stem)
    require(title and len(title.splitlines()) == 1, 'Invalid title; use a single non-empty line.')
    db.execute(
        'INSERT INTO documents (path, family, type, archived, title, area, content) VALUES (?,NULL,?,0,?,?,?) '
        'ON CONFLICT(path) DO UPDATE SET title=excluded.title, area=excluded.area, content=excluded.content',
        (stored_path, 'DOC', title, area, content),
    )
    count = index_document(db, stored_path, title, content)
    return [dict(path=stored_path, title=title, area=area, type='DOC', chunks=count)]


def drop_document(db, args):
    stored_path, _ = normalize_doc_path(args.path)
    row = db.execute('SELECT path, family FROM documents WHERE path=? OR path=?',
                     (args.path, stored_path)).fetchone()
    require(row, 'Unknown document; use a stored path from list.')
    require(row[1] is None, f'{row[0]}: managed family document; cannot drop with drop.')
    db.execute('DELETE FROM chunks WHERE path=?', (row[0],))
    db.execute('DELETE FROM documents WHERE path=?', (row[0],))
    return [row[0]]


def list_documents(db, args):
    rows = db.execute("""
        SELECT d.family, d.title, COALESCE(json_extract(f.metadata,'$.area'), d.area), d.type, d.path,
               d.archived, COUNT(c.id)
        FROM documents d
        LEFT JOIN families f ON f.number = d.family
        LEFT JOIN chunks c ON c.path = d.path
        WHERE (? IS NULL OR d.type=?)
          AND (? IS NULL OR COALESCE(json_extract(f.metadata,'$.area'), d.area)=?)
        GROUP BY d.path
        ORDER BY d.type, d.path
    """, (args.type, args.type, args.area, args.area))
    return [dict(family=(f'{n:02}' if n is not None else '-'), title=title, area=area, type=kind,
                 path=path, chunks=count, archived=bool(archived))
            for n, title, area, kind, path, archived, count in rows]


def show_document(db, args):
    stored_path, _ = normalize_doc_path(args.path)
    row = db.execute('SELECT path, content FROM documents WHERE path=? OR path=?',
                     (args.path, stored_path)).fetchone()
    require(row, 'Unknown document; use a stored path.')
    path, content = row
    if args.chunk is None:
        require(args.context == 0, 'Remove --context; use it together with --chunk.')
        return [content]
    require(args.chunk >= 0, 'Invalid chunk; use 0 or higher.')
    require(args.context >= 0, 'Invalid context; use 0 or higher.')
    exists = db.execute('SELECT 1 FROM chunks WHERE path=? AND chunk_index=?', (path, args.chunk)).fetchone()
    require(exists, f'Unknown chunk {args.chunk}; check search results for valid chunk numbers.')
    low = max(0, args.chunk - args.context)
    high = args.chunk + args.context
    parts = [r[0] for r in db.execute(
        'SELECT content FROM chunks WHERE path=? AND chunk_index BETWEEN ? AND ? ORDER BY chunk_index',
        (path, low, high),
    )]
    return ['\n\n'.join(parts) + '\n']


def reindex_all(db):
    paths = []
    for path, title, content in db.execute('SELECT path, title, content FROM documents ORDER BY path').fetchall():
        index_document(db, path, title, content)
        paths.append(path)
    return paths


def checked(errors):
    require(not errors, '\n'.join(errors))


def orphan_files():
    problems = []
    for file in (ROOT / WORK).glob('*/*/**/*.md'):
        area, folder, name, *_ = file.relative_to(ROOT / WORK).parts
        if folder in FOLDERS and not any(
                f.meta['area'] == area and name.startswith(f.nn + '_') for f in families.values()):
            problems.append(f'{file}: only in documents; restore the matching export')
    return problems


def spec_tables(text):
    # Yields the heading, the two header lines and the rows of each table in a spec or plan.
    text = re.sub(r'<!--.*?-->', '', text, flags=re.S) + '\n'
    for section in re.finditer(r'(?ms)^## (.+?)\n(.*?)(?=^## |\Z)', text):
        for table in re.findall(r'(?m)(?:^\|.*\n)+', section[2]):
            head, line, *rows = table.splitlines(keepends=True)
            yield section[1], head, line, rows


def warn_unfilled(family):
    # Real facts can use braces in inline code, such as a route with {id}, so this never fails a command.
    for path, doc in family.docs.items():
        prose = re.sub(r'`[^`\n]*`', '', doc['content'])
        if doc['type'].startswith(('FACTS', 'DECISIONS')) and re.search(r'\{[^{}\n]+\}', prose):
            print(f'Warning: {path}: placeholder in summary; fill it in', file=sys.stderr)


def warn_drift(family, status=None):
    # check already fails for an approved spec. sync only warns, because it never changes a plan.
    known = family.drift(family.docs, status) if status else []
    for problem in family.drift(family.docs):
        if problem not in known:
            print(f'Warning: {problem}', file=sys.stderr)


def handle(db, args, changes):
    cmd = args.command
    if cmd in ('new', 'archive', 'export'):
        checked(orphan_files())
    if cmd == 'init':
        export_dir.mkdir(parents=True, exist_ok=True)
        require(export_dir.stat().st_mode & 0o777 == 0o700,
                f'Export folder permissions are not private; set {export_dir} to 0700.')
        for area in config['areas']:
            for folder in FOLDERS:
                safe(ROOT, str(WORK / area / folder)).mkdir(parents=True, exist_ok=True)
        if not ids_file.exists():
            export_all(changes)
        return [str(ids_file.relative_to(ROOT)), str(export_dir), *(str(WORK / a) for a in config['areas'])]
    if cmd == 'add':
        return add_document(db, args)
    if cmd == 'drop':
        return drop_document(db, args)
    if cmd == 'list':
        return list_documents(db, args)
    if cmd == 'search':
        return search(db, args)
    if cmd == 'show':
        return show_document(db, args)
    if cmd == 'reindex':
        return reindex_all(db)
    if cmd == 'import':
        import_all(db)
    if cmd in ('import', 'export'):
        if cmd == 'export':
            for family in families.values():
                checked(family.reconcile())
        export_all(changes)
        return [str(ids_file.relative_to(ROOT)), str(export_dir)]
    creating = cmd == 'new' and args.kind == 'spec'
    if cmd == 'check' and not args.main:
        errors = orphan_files() + [error for family in families.values() for error in family.reconcile()]
        for family in families.values():
            warn_unfilled(family)
            warn_drift(family, 'approved')
        return errors
    if creating:
        validate_title(args.title, args.area)
        for family in families.values():
            checked(family.reconcile())
        f = Family(max(families, default=0) + 1, dict(title=args.title, area=args.area,
                   slug=slug(args.title), master=args.master, retired=False, reviewed={}))
        families[f.n] = f
    else:
        f = select_family(args.main)
        if cmd == 'check':
            errors = f.reconcile()
            warn_unfilled(f)
            warn_drift(f, 'approved')
            return errors
        if cmd == 'next':
            return [f.next_id(args.prefix, args.part)]
        if cmd == 'tasks':
            return f.tasks(args.tasks)
        if cmd == 'requirements':
            return f.requirements(changes)
        require(not f.meta['retired'], 'Retired family; create a new spec.')
        if cmd in ('new', 'archive'):
            for other in families.values():
                if other is not f:
                    checked(other.reconcile())
        checked(f.reconcile(sync=cmd == 'sync', pending=cmd == 'new' and args.kind == 'parts'))
    remove = []
    if cmd == 'new':
        require(not any(d['archived'] for d in f.docs.values()), 'Archived family; create a new spec.')
        output = f.generate(args, changes)
        checked(f.reconcile(sync=True))
    elif cmd == 'archive':
        require({'FACTS', 'DECISIONS'} <= {d['type'] for d in f.docs.values()}, 'Create facts and decisions first.')
        remove = [p for p, d in f.docs.items() if not d['archived'] and not d['type'].startswith(('FACTS','DECISIONS'))]
        require(remove, 'Already archived; use show.')
        require(not git('status', '--porcelain', '--', *remove), 'Uncommitted documents; commit them before archive.')
        git('ls-files', '--error-unmatch', '--', *remove)
        warn_unfilled(f)
        if not args.confirm:
            return remove
        for path in remove:
            f.docs[path]['archived'] = True
        output = remove
    else:
        output = list(f.docs) or [f.main]
        warn_drift(f)
    f.save(db)
    export_all(changes)
    for path in remove:
        stored = db.execute('SELECT content FROM documents WHERE path=?', (path,)).fetchone()[0]
        require(digest(stored.encode()) == digest(safe(export_dir, path).read_bytes())
                == digest(safe(ROOT, path).read_bytes()), f'Archive hash mismatch: {path}; check the originals.')
    for path in remove:
        changes.write(safe(ROOT, path), None)
    return output


def arguments(argv):
    parser = argparse.ArgumentParser(description='Store work documents. MAIN is a family number or main spec path.')
    parser.add_argument('--json', action='store_true', help='print JSON (also accepted after the command)')
    commands = parser.add_subparsers(dest='command', required=True)
    new = commands.add_parser('new', help='create a spec, parts, section, plan, review, or summary').add_subparsers(
        dest='kind', required=True)
    spec = new.add_parser('spec', help='create a new spec family')
    spec.add_argument('--title', required=True, help='1 to 4 word title for the family')
    spec.add_argument('--area', required=True, help='configured area from docstore.toml')
    spec.add_argument('--master', action='store_true', help='create a multi-part master spec')
    for name, desc in (
        ('parts', 'create sub-spec files for P? rows'),
        ('section', 'add an optional section to a spec or plan'),
        ('plan', 'create plan files for an approved spec'),
        ('review', 'create review report(s) for commits'),
        ('summary', 'create facts and decisions summary files'),
    ):
        sub = new.add_parser(name, help=desc)
        sub.add_argument('main', help='family number (e.g. 01) or main spec path')
        if name == 'section':
            sub.add_argument('--name', choices=[*SPEC_SECTIONS, *PLAN_SECTIONS], required=True)
            sub.add_argument('--part', type=int, help='part number for a master family')
        if name == 'review':
            sub.add_argument('--part', type=int, help='part number for a master family')
            sub.add_argument('--from', dest='start', help='starting commit for the first review')
            sub.add_argument('--split', action='store_true', help='create two reports for the same commits')
        if name == 'summary':
            sub.add_argument('--parts', action='store_true', help='also create per-part facts files')
    nxt = commands.add_parser('next', help='preview the next free ID for a prefix')
    nxt.add_argument('main', help='family number or main spec path')
    nxt.add_argument('--prefix', choices=PREFIXES, required=True, help='ID prefix (e.g. REQ, TASK, FIND)')
    nxt.add_argument('--part', type=int, help='part number for a master family')
    tasks = commands.add_parser('tasks', help='print tasks with the spec rows and tests that they prove')
    tasks.add_argument('main', help='family number or main spec path')
    tasks.add_argument('tasks', nargs='+', metavar='TASK')
    commands.add_parser('requirements', help='copy the spec rows that each plan phase proves').add_argument(
        'main', help='family number or main spec path')
    commands.add_parser('check', help='verify headers, IDs, links, copied spec rows, and store sync').add_argument(
        'main', nargs='?', help='optional family number or main spec path')
    commands.add_parser('sync', help='save edited family documents into the store').add_argument(
        'main', help='family number or main spec path')
    archive = commands.add_parser('archive', help='archive family docs into the store (dry-run without --confirm)')
    archive.add_argument('main', help='family number or main spec path')
    archive.add_argument('--confirm', action='store_true', help='remove archived source files from docs/work')
    add = commands.add_parser('add', help='chunk and index a standalone Markdown file (re-running updates it)')
    add.add_argument('path', help='path to a Markdown file (inside or outside the repo)')
    add.add_argument('--title', help='display title (defaults to frontmatter title, first # heading, or filename)')
    add.add_argument('--area', help='optional topic/area tag for filtering search (e.g. claude-code)')
    commands.add_parser('drop', help='remove a standalone Markdown doc from the store (keeps file)').add_argument(
        'path', help='stored path to remove')
    ls = commands.add_parser('list', help='list stored documents and chunk counts')
    ls.add_argument('--type', choices=TYPES, help='filter by document type (e.g. DOC, FACTS, SPEC)')
    ls.add_argument('--area', help='filter by area tag')
    find = commands.add_parser('search', help='search indexed chunks ranked by BM25')
    find.add_argument('words', nargs='+', help='search terms (all words must match)')
    find.add_argument('--type', choices=TYPES, help='filter by document type (e.g. DOC, FACTS, DECISIONS)')
    find.add_argument('--area', help='filter by area tag (e.g. claude-code, database)')
    find.add_argument('--archive', action='store_true', help='also include archived spec/plan/review docs')
    find.add_argument('--limit', type=int, default=10, help='maximum number of chunk hits (default: 10)')
    show = commands.add_parser('show', help='print a stored document, or a specific chunk with neighbors')
    show.add_argument('path', help='stored path (from list or search)')
    show.add_argument('--chunk', type=int, help='0-based chunk number from search output')
    show.add_argument('--context', type=int, default=0, help='neighboring chunks to include before/after --chunk')
    commands.add_parser('reindex', help='rebuild search chunks and FTS5 index from stored documents')
    commands.add_parser('init', help='prepare the store, export folder, ids.json, and area folders')
    commands.add_parser('export', help='write family documents to export_dir and docs/work/ids.json')
    commands.add_parser('import', help='rebuild the store from docs/work/ids.json and export_dir')
    return parser.parse_args([v for v in argv if v != '--json'])


def run(args):
    global config, families, ids_file, export_dir
    os.umask(0o077)
    config = tomllib.loads(Path(__file__).with_suffix('.toml').read_text())
    keys(config, 'database export_dir ids_file areas chunk_max_chars chunk_overlap_chars')
    require(all(isinstance(config[k], str) and config[k].strip() for k in ('database', 'export_dir', 'ids_file')),
            'Invalid paths; set database, export_dir and ids_file in docstore.toml.')
    max_chars, overlap_chars = config['chunk_max_chars'], config['chunk_overlap_chars']
    require(type(max_chars) is int and max_chars >= 100,
            'Invalid chunk_max_chars; use an integer >= 100 in docstore.toml.')
    require(type(overlap_chars) is int and 0 <= overlap_chars < max_chars,
            'Invalid chunk_overlap_chars; use an integer from 0 to chunk_max_chars - 1 in docstore.toml.')
    areas = config['areas']
    require(isinstance(areas, list) and areas and
            all(isinstance(a, str) and re.fullmatch(r'[\w][\w-]*', a) for a in areas)
            and len(areas) == len(set(areas)), 'Invalid areas; use unique folder names in docstore.toml.')
    main = Path(git('worktree', 'list', '--porcelain', '-z').split('\0')[0].removeprefix('worktree '))
    if args.command in ('init', 'new'):
        require(main == ROOT, f'Linked worktree; run {args.command} in {main}.')
    database = main / config['database']
    ids_file = safe(ROOT, config['ids_file'])
    export_dir = main / Path(config['export_dir'].replace('{repo}', main.name)).expanduser()
    readonly = args.command in ('check', 'next', 'tasks', 'requirements', 'show', 'search', 'list', 'export') or (
        args.command == 'archive' and not args.confirm)
    if readonly and not database.exists():
        require(not ids_file.exists(), 'Missing store; run import first.')
        db = sqlite3.connect(':memory:')
    else:
        if not readonly:
            database.parent.mkdir(parents=True, exist_ok=True)
            if not database.exists() and ids_file.exists() and args.command != 'import':
                raise ValueError('Existing manifest; run import first.')
        db = sqlite3.connect(database.as_uri() + ('?mode=ro' if readonly else '?mode=rwc'), uri=True, timeout=30)
        if not readonly:
            database.chmod(0o600)
    changes = Changes()
    try:
        db.execute('PRAGMA foreign_keys=ON')
        db.execute('BEGIN' if readonly else 'BEGIN IMMEDIATE')
        if not readonly or not db.execute("SELECT 1 FROM sqlite_master WHERE name='families'").fetchone():
            for sql in SCHEMA:
                db.execute(sql)
        doc_cols = {r[1] for r in db.execute('PRAGMA table_info(documents)')}
        require({'path', 'family', 'type', 'archived', 'title', 'area', 'content'} <= doc_cols
                and db.execute("SELECT 1 FROM sqlite_master WHERE name='chunks'").fetchone()
                and db.execute("SELECT 1 FROM sqlite_master WHERE name='chunks_fts'").fetchone(),
                'Outdated store schema; remove the database file and run import.')
        families = read_state(db)
        if args.command not in ('import', 'check', 'show', 'search', 'list', 'next', 'tasks',
                                'requirements', 'reindex', 'add', 'drop') and not families and ids_file.exists():
            require(not json.loads(ids_file.read_bytes()), 'Existing manifest; run import first.')
        result = handle(db, args, changes)
        db.commit()
        return result
    except BaseException:
        changes.rollback()
        raise
    finally:
        db.close()


def main():
    as_json = '--json' in sys.argv
    args = arguments(sys.argv[1:])
    try:
        result = run(args)
    except (OSError, sqlite3.Error, ValueError, KeyError, TypeError, AttributeError, OverflowError) as exc:
        msg = str(exc)
        if isinstance(exc, OSError):
            msg = f'File or export failed: {exc.strerror}; check paths, permissions and free space.'
        elif isinstance(exc, sqlite3.Error):
            msg = f'Store operation failed: {exc}; check configuration and retry.'
        print(json.dumps({'error': msg}) if as_json else msg, file=sys.stderr)
        return 2
    failed = args.command == 'check' and bool(result)
    if args.command == 'check' and not failed:
        result = ['OK']
    if as_json:
        print(json.dumps(result, ensure_ascii=False))
    elif args.command == 'show':
        sys.stdout.write(result[0])
    else:
        for item in result:
            if isinstance(item, dict):
                if 'snippet' in item:
                    parts = [
                        item['family'], item['title'],
                        *([item['area']] if item['area'] else []),
                        item['type'],
                        f"{item['path']}#{item['chunk']} (L{item['start_line']}-{item['end_line']})",
                        *([item['heading']] if item['heading'] else []),
                        item['snippet'],
                    ]
                    print(' | '.join(parts) + (' [archived]' if item['archived'] else ''))
                else:
                    parts = [
                        *([item['family']] if 'family' in item else []),
                        item['type'],
                        *([item['area']] if item.get('area') else []),
                        item['title'],
                        item['path'],
                        f"{item['chunks']} chunks",
                    ]
                    print(' | '.join(parts) + (' [archived]' if item.get('archived') else ''))
            else:
                print(item)
    return int(failed)


if __name__ == '__main__':
    sys.exit(main())
