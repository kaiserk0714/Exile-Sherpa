# exe 속성(버전 정보)을 담은 rsrc_windows_amd64.syso를 만듦. go build가 자동으로 exe에 넣음
import struct, re, datetime, sys
ver = re.search(r'version = "([\d.]+)"', open('core.go', encoding='utf8').read()).group(1)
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
def rdir(i, off, sub): return struct.pack('<IIHHHH', 0, 0, 0, 0, 0, 1) + struct.pack('<II', i, off | (0x80000000 if sub else 0))
rs = rdir(16, 24, True) + rdir(1, 48, True) + rdir(0x0412, 72, False) + struct.pack('<IIII', 88, len(vs), 0, 0) + vs
rs = pad(rs)
raw_off = 20 + 40
rel_off = raw_off + len(rs)
sym_off = rel_off + 10
coff = struct.pack('<HHIIIHH', 0x8664, 1, 0, sym_off, 1, 0, 0)
sec = b'.rsrc\0\0\0' + struct.pack('<IIIIIIHHI', 0, 0, len(rs), raw_off, rel_off, 0, 1, 0, 0x40000040)
rel = struct.pack('<IIH', 72, 0, 3)
sym = b'.rsrc\0\0\0' + struct.pack('<IhHBB', 0, 1, 0, 3, 0)
open('rsrc_windows_amd64.syso', 'wb').write(coff + sec + rs + rel + sym + struct.pack('<I', 4))
print("version", ver, "date", date, "bytes", len(rs))
