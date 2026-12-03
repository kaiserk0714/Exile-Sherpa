import struct, re, datetime, sys
import glob
ver = next(m.group(1) for f in sorted(glob.glob('*.go')) for m in [re.search(r'version\s*=\s*"([\d.]+)"', open(f, encoding='utf8').read())] if m)
date = sys.argv[1] if len(sys.argv) > 1 else datetime.date.today().isoformat()
COMPANY, PRODUCT = "Jimmy's art space", "Exile Appraiser"
parts = [int(x) for x in ver.split('.')] + [0, 0, 0]
maj, mi, pa, bu = parts[:4]
strings = [
    ("CompanyName", COMPANY), ("FileDescription", PRODUCT), ("FileVersion", ver), ("InternalName", PRODUCT),
    ("LegalCopyright", "© %s %s" % (date[:4], COMPANY)), ("OriginalFilename", PRODUCT + ".exe"),
    ("ProductName", PRODUCT), ("ProductVersion", "%s (%s)" % (ver, date)), ("Comments", "Release date: " + date),
]
def w(s): return s.encode('utf-16-le') + b'\0\0'
def pad(b): return b + b'\0' * (-len(b) % 4)
def node(key, value=b'', typ=0, children=b'', vlen=None):
    head = pad(b'\0' * 6 + w(key))            # 길이 3칸은 나중에 채움
    body = head + (pad(value) if children else value)
    body += children
    if vlen is None: vlen = len(value)
    return pad(struct.pack('<HHH', len(body), vlen, typ) + body[6:])
def sval(k, v): return node(k, w(v), 1, vlen=len(v) + 1)
fixed = struct.pack('<IIIIIIIIIIIII', 0xFEEF04BD, 0x00010000, maj << 16 | mi, pa << 16 | bu, maj << 16 | mi, pa << 16 | bu, 0x3F, 0, 0x40004, 1, 0, 0, 0)
table = node("041204B0", typ=1, children=b''.join(sval(k, v) for k, v in strings))
sfi = node("StringFileInfo", typ=1, children=table)
vfi = node("VarFileInfo", typ=1, children=node("Translation", struct.pack('<HH', 0x0412, 0x04B0)))
vs = node("VS_VERSION_INFO", fixed, 0, sfi + vfi)
import io, os
icons = []  # (w, h, data)
if os.path.exists('app.ico'):
    raw = open('app.ico', 'rb').read()
    _, _, cnt = struct.unpack_from('<HHH', raw, 0)
    for i in range(cnt):
        w, h, _, _, _, _, size, off = struct.unpack_from('<BBBBHHII', raw, 6 + 16 * i)
        w, h = w or 256, h or 256
        data = raw[off:off + size]
        if w < 256 and data[:4] == b'\x89PNG':
            from PIL import Image
            im = Image.open(io.BytesIO(data)).convert('RGBA')
            px = im.tobytes('raw', 'BGRA')
            rows = [px[y * w * 4:(y + 1) * w * 4] for y in range(h)][::-1]
            mask = b'\0' * (((w + 31) // 32) * 4) * h
            data = struct.pack('<IiiHHIIiiII', 40, w, h * 2, 1, 32, 0, w * h * 4, 0, 0, 0, 0) + b''.join(rows) + mask
        icons.append((w, h, data))
grp = struct.pack('<HHH', 0, 1, len(icons)) + b''.join(
    struct.pack('<BBBBHHIH', w % 256, h % 256, 0, 0, 1, 32, len(d), i + 1) for i, (w, h, d) in enumerate(icons))

types = []
if icons:
    types.append((3, [(i + 1, d) for i, (_, _, d) in enumerate(icons)]))
    types.append((14, [(1, grp)]))
types.append((16, [(1, vs)]))
LANG = 0x0412
def dirhdr(n): return struct.pack('<IIHHHH', 0, 0, 0, 0, 0, n)
n_items = sum(len(it) for _, it in types)
root_sz = 16 + 8 * len(types)
lvl2_off, off = {}, root_sz
for t, items in types:
    lvl2_off[t] = off; off += 16 + 8 * len(items)
lvl3_off = {}
for t, items in types:
    for i, _ in items:
        lvl3_off[(t, i)] = off; off += 16 + 8
entry_off = {}
for t, items in types:
    for i, _ in items:
        entry_off[(t, i)] = off; off += 16
data_off, blobs = {}, b''
for t, items in types:
    for i, d in items:
        data_off[(t, i)] = off + len(blobs); blobs += pad(d)
rs = dirhdr(len(types)) + b''.join(struct.pack('<II', t, lvl2_off[t] | 0x80000000) for t, _ in types)
for t, items in types:
    rs += dirhdr(len(items)) + b''.join(struct.pack('<II', i, lvl3_off[(t, i)] | 0x80000000) for i, _ in items)
for t, items in types:
    for i, _ in items:
        rs += dirhdr(1) + struct.pack('<II', LANG, entry_off[(t, i)])
relocs = []
for t, items in types:
    for i, d in items:
        relocs.append(len(rs)); rs += struct.pack('<IIII', data_off[(t, i)], len(d), 0, 0)
assert len(rs) == off
rs = pad(rs + blobs)
raw_off = 20 + 40
rel_off = raw_off + len(rs)
sym_off = rel_off + 10 * len(relocs)
coff = struct.pack('<HHIIIHH', 0x8664, 1, 0, sym_off, 1, 0, 0)
sec = b'.rsrc\0\0\0' + struct.pack('<IIIIIIHHI', 0, 0, len(rs), raw_off, rel_off, 0, len(relocs), 0, 0x40000040)
rel = b''.join(struct.pack('<IIH', r, 0, 3) for r in relocs)
sym = b'.rsrc\0\0\0' + struct.pack('<IhHBB', 0, 1, 0, 3, 0)
open('rsrc_windows_amd64.syso', 'wb').write(coff + sec + rs + rel + sym + struct.pack('<I', 4))
print("version", ver, "date", date, "icons", [w for w, _, _ in icons], "bytes", len(rs))
