#!/usr/bin/env python3
"""Generate frontend i18n tables (en/es) from the Go translations in i18n.go.
Keeps both sides perfectly in sync; run after editing i18n.go."""
import re, sys, os

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
go = open(os.path.join(ROOT, 'i18n.go'), encoding='utf-8').read()

def extract(varname):
    m = re.search(r'var %s = map\[string\]string\{(.*?)\n\}' % varname, go, re.S)
    if not m:
        sys.exit(f'cannot find {varname} in i18n.go')
    body = m.group(1)
    pairs = re.findall(r'"((?:[^"\\]|\\.)*)":\s*"((?:[^"\\]|\\.)*)",', body)
    return pairs

def camel(key):
    parts = key.split('_')
    return parts[0] + ''.join(p.title() for p in parts[1:])

for lang, var in (('en', 'en'), ('es', 'es')):
    pairs = extract(var)
    lines = []
    lines.append('// AUTO-GENERATED from i18n.go — do not edit by hand.')
    lines.append(f'export const {lang} = {{')
    for k, v in pairs:
        ek = camel(k)
        if not ek.isidentifier():
            sys.exit(f'key {k!r} cannot map to an identifier')
        # TS string literal with double quotes
        v_ts = v.replace('\\', '\\\\').replace('"', '\\"')
        lines.append(f'  {ek}: "{v_ts}",')
    lines.append('}')
    lines.append('')
    out = os.path.join(ROOT, 'frontend/src/i18n', f'{lang}.ts')
    open(out, 'w', encoding='utf-8').write('\n'.join(lines))
    print(f'{out}: {len(pairs)} keys')
