#!/usr/bin/env python3
"""Build original native integration from an authorized matching Rebecca checkout, or deploy a locally built gateway."""
import argparse, grp, hashlib, json, os, pwd, shutil, stat, subprocess, sys, tempfile, time
from pathlib import Path
from urllib.request import build_opener, ProxyHandler, Request, HTTPRedirectHandler
from urllib.error import HTTPError, URLError

SERVICE="rebecca.service"
LIVE=Path("/opt/rebecca/bin/rebecca-server")
DATA=Path("/var/lib/rebecca")
TEMPLATE="subscription/zomorod-rebecca-0.1.1-preview.html"
class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs):return None
OPENER=build_opener(ProxyHandler({}),NoRedirect())
def die(msg):raise RuntimeError(msg)
def cmd(*args, **kw):return subprocess.run(args,check=True,**kw)
def prop(n):return cmd("systemctl","show",SERVICE,"-p",n,"--value",capture_output=True,text=True,timeout=15).stdout.strip()
def request(path, token=None):
    headers={"Authorization":"Bearer "+token} if token else {}
    with OPENER.open(Request("http://127.0.0.1:8000"+path,headers=headers),timeout=5) as r:
        return json.loads(r.read(2*1024*1024))
def digest(path):
    h=hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda:f.read(1024*1024),b""):h.update(chunk)
    return h.hexdigest()
def elf_arch(p):
    with p.open("rb") as f:v=f.read(20)
    if len(v)<20 or v[:4]!=b"\x7fELF":die("Expected a Linux ELF gateway binary.")
    return v[4:6],v[18:20]
def validate_binary(path, sha, live=LIVE):
    if path.is_symlink() or not path.is_file() or path.stat().st_size<1024*1024:die("Expected a regular locally-built gateway.")
    if not sha or digest(path)!=sha.lower():die("Gateway SHA-256 mismatch.")
    if elf_arch(path)!=elf_arch(live):die("Gateway architecture differs from installed binary.")
def preflight(token):
    if sys.platform!="linux" or os.geteuid()!=0:die("Native deployment requires root on Linux/systemd.")
    if prop("LoadState")!="loaded" or prop("ActiveState")!="active":die("A running binary Rebecca service is required.")
    pid=int(prop("MainPID"))
    if pid<=0 or LIVE.is_symlink() or Path("/proc",str(pid),"exe").resolve()!=LIVE:die("Unsupported binary service path; use authorized manual deployment.")
    s=request("/api/settings/subscriptions",token)["settings"]
    if s["subscription_page_template"]!=TEMPLATE or s["template_defaults"].get("subscription_page_template") or s["custom_templates_directory"]!=str(DATA/"templates"):
        die("Activate Zomorod in the standard custom-template directory first.")
    template=DATA/"templates"/TEMPLATE
    if not template.is_file() or template.is_symlink() or template.resolve()!=template or template.parent.is_symlink():die("Unsafe or absent template file.")
    user=prop("User") or "root"
    uid=pwd.getpwnam(user).pw_uid;group=prop("Group");gid=grp.getgrnam(group).gr_gid if group else pwd.getpwnam(user).pw_gid
    return template,uid,gid
def native_ok(token):
    try:
        r=request("/api/settings/subscriptions/zomorod",token)
        return isinstance(r,dict) and isinstance(r.get("config"),dict)
    except HTTPError as e:
        if e.code==404:return False
        raise
def wait_ready(token, expect_native):
    for _ in range(45):
        try:
            with OPENER.open("http://127.0.0.1:8000/__rebecca_api/healthz",timeout=5) as r:
                if r.status!=200:continue
            if not expect_native or native_ok(token):return
        except (HTTPError,URLError,ValueError,OSError):pass
        time.sleep(1)
    die("Gateway failed post-restart health/native API verification.")
def atomic_binary(src,dest):
    fd,tmp=tempfile.mkstemp(prefix=".zomorod-gateway-",dir=dest.parent)
    os.close(fd)
    try:
        shutil.copy2(src,tmp);os.chmod(tmp,0o755)
        with open(tmp,"rb") as f:os.fsync(f.fileno())
        os.replace(tmp,dest)
    finally:
        if os.path.exists(tmp):os.unlink(tmp)
def deploy(path,sha,token,template,uid,gid):
    validate_binary(path,sha)
    root=Path("/var/backups/zomorod-rebecca-native")
    root.mkdir(mode=0o700,parents=True,exist_ok=True)
    if root.is_symlink() or stat.S_IMODE(root.stat().st_mode)&0o077:die("Native rollback directory must be private.")
    rollback=Path(tempfile.mkdtemp(prefix="gateway-",dir=root))
    old=rollback/"rebecca-server"
    shutil.copy2(LIVE,old)
    attrs=[(p,p.stat().st_uid,p.stat().st_gid,stat.S_IMODE(p.stat().st_mode)) for p in (template.parent,template)]
    with (rollback/"metadata.json").open("w") as f:json.dump({"binary":str(LIVE),"sha256":digest(old),"ownership":[[str(p),u,g,m] for p,u,g,m in attrs]},f)
    try:
        # Only the managed template and its containing subscription directory need write access.
        os.chown(template.parent,uid,gid);os.chown(template,uid,gid)
        os.chmod(template.parent,attrs[0][3]|0o700);os.chmod(template,attrs[1][3]|0o600)
        atomic_binary(path,LIVE)
        cmd("systemctl","restart",SERVICE,timeout=90)
        wait_ready(token,True)
    except Exception:
        atomic_binary(old,LIVE)
        for p,u,g,m in attrs:os.chown(p,u,g);os.chmod(p,m)
        cmd("systemctl","restart",SERVICE,timeout=90)
        wait_ready(token,False)
        die("Native deployment failed; previous gateway and permissions restored.")
    print("Native appearance API verified. Rollback binary:",old)
def build(source,work):
    src=source.resolve()
    if not (src/"go.mod").is_file() or not (src/"dashboard/package-lock.json").is_file():die("Provide a matching authorized Rebecca checkout.")
    for tool in ("git","go","npm","tar"):
        if not shutil.which(tool):die("Missing build prerequisite: "+tool)
    # Copy only the committed checkout into a private workspace; leave the original untouched.
    checkout=work/"source";checkout.mkdir()
    with tempfile.TemporaryFile() as f:
        cmd("git","-c","safe.directory="+str(src),"-C",str(src),"archive","--format=tar","HEAD",stdout=f)
        f.seek(0);cmd("tar","-xf","-","-C",str(checkout),stdin=f)
    cmd(sys.executable,str(Path(__file__).with_name("apply.py")),str(checkout),"--apply")
    cmd("go","test","./internal/app/api","./internal/app/user","-run","Zomorod","-count=1",cwd=checkout)
    cmd("npm","ci",cwd=checkout/"dashboard")
    cmd("npm","run","build",cwd=checkout/"dashboard",env={**os.environ,"VITE_BASE_API":"/api/"})
    cmd("bash","scripts/build_binary.sh",cwd=checkout,env={**os.environ,"CGO_ENABLED":"0"})
    return checkout/"dist/rebecca-server"
def main():
    p=argparse.ArgumentParser(description=__doc__)
    mode=p.add_mutually_exclusive_group(required=True);mode.add_argument("--source",type=Path);mode.add_argument("--binary",type=Path)
    p.add_argument("--sha256");p.add_argument("--token-file",type=Path,required=True);p.add_argument("--yes",action="store_true");p.add_argument("--dry-run",action="store_true");a=p.parse_args()
    if a.token_file.is_symlink() or a.token_file.stat().st_mode&0o077:die("Use a private token file.")
    token=a.token_file.read_text().strip()
    template,uid,gid=preflight(token)
    if native_ok(token):print("Native controls already present.");return
    if a.binary:validate_binary(a.binary,a.sha256)
    if a.dry_run:print("Native preflight passed. No changes made.");return
    if not a.yes and input("Deploy native gateway and restart Rebecca (matching source required)? [y/N]: ").lower()!="y":die("Cancelled.")
    with tempfile.TemporaryDirectory(prefix="zomorod-native-") as tmp:
        binary=build(a.source,Path(tmp)) if a.source else a.binary
        deploy(binary,digest(binary) if a.source else a.sha256,token,template,uid,gid)
if __name__=="__main__":
    try:main()
    except Exception as e:
        print("Native install refused or failed:",str(e),file=sys.stderr);sys.exit(1)
