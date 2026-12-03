import os, shutil, subprocess, sys

here = os.path.dirname(os.path.abspath(__file__))
src = os.path.dirname(here)
root = os.path.dirname(src)
flat = os.path.join(root, ".build")
shutil.rmtree(flat, ignore_errors=True)
os.makedirs(flat)
for d, _, files in os.walk(src):
    for f in files:
        if f.endswith(".go"):
            rel = os.path.relpath(os.path.join(d, f), src)
            shutil.copy(os.path.join(d, f), os.path.join(flat, rel.replace(os.sep, "_")))
shutil.copy(os.path.join(src, "go.mod"), flat)
shutil.copy(os.path.join(here, "app.ico"), flat)
args = [a for a in sys.argv[1:] if a != "test"]
subprocess.check_call([sys.executable, os.path.join(here, "gen_res.py")] + args, cwd=flat)
if "test" in sys.argv:
    subprocess.check_call(["go", "test", "."], cwd=flat)
env = dict(os.environ, GOOS="windows", GOARCH="amd64")
out = os.path.join(root, "Exile Appraiser.exe")
subprocess.check_call(["go", "build", "-ldflags", "-H windowsgui -s -w", "-o", out, "."], cwd=flat, env=env)
print("built", out)
