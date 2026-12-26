#!/usr/bin/env bash
# Zomorod Rebecca — independent subscription HTML installer. Does not restart Rebecca.
set -euo pipefail
umask 077
command -v python3 >/dev/null || { echo "python3 is required." >&2; exit 1; }
PYTHON_CODE=$(cat <<'PY'
import argparse, getpass, hashlib, json, os, re, ssl, sys, tempfile, time, subprocess, tarfile, io
from pathlib import Path
from urllib.parse import urlsplit
from urllib.request import build_opener, ProxyHandler, HTTPSHandler, HTTPRedirectHandler, Request

VERSION='0.1.5-preview'
TEMPLATE_VERSION='0.1.1-preview'
RELEASE='https://raw.githubusercontent.com/soheil819/zomorod-rebecca-ava/v'+VERSION+'/prebuilt/'
HASHES={'index.html': '6a4141bbaa977b0c883e3a5cc0447f77225d3d71fb58099863e5664ca96c8794', 'studio.html': 'c02f02ad9acba43d19c5d7a18efa39acb237b17ffd37954bd7f02520f284cb15'}
NATIVE_HASH='2e6102acdc7270340ab9f0222149fade185076dcc22c0ff208097e974b66d436'
NAME='subscription/zomorod-rebecca-'+TEMPLATE_VERSION+'.html'
KEY='subscription_page_template'
class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs): return None
opener=build_opener(ProxyHandler({}),HTTPSHandler(context=ssl.create_default_context()),NoRedirect())
def die(msg): raise RuntimeError(msg)
def read_url(url,method='GET',token=None,data=None,limit=8*1024*1024):
    headers={'Accept':'application/json' if token else '*/*','User-Agent':'Zomorod-Rebecca/'+VERSION}
    if token: headers['Authorization']='Bearer '+token
    if data is not None: headers['Content-Type']='application/json'
    try:
        with opener.open(Request(url,headers=headers,data=json.dumps(data).encode() if data is not None else None,method=method),timeout=30) as res:
            result=res.read(limit+1)
            if len(result)>limit:die('Response exceeds size limit')
            return result
    except Exception as e:
        # Never log headers, bodies, API keys, or subscription tokens.
        if isinstance(getattr(e,'reason',None),ssl.SSLCertVerificationError):die('TLS certificate verification failed. On the panel host use http://127.0.0.1:8000, or use an HTTPS origin with a trusted certificate.')
        if getattr(e,'code',None)==401:die('Authentication failed (HTTP 401). Use a valid admin API token or choose administrator login; never enter your password in the API-key field.')
        die(f'{method} request failed ({type(e).__name__}, HTTP {getattr(e,"code","n/a")}). Check the panel URL, TLS and credentials.')
def panel_url(value):
    p=urlsplit(value); host=p.hostname
    if p.scheme not in ('http','https') or not host or p.username or p.password or p.query or p.fragment or p.path.rstrip('/') not in ('','/api'):
        die('Enter only the panel origin (https://panel.example:port), not a subscription URL.')
    if p.scheme=='http' and host not in ('127.0.0.1','::1','localhost'):die('HTTPS is required for remote panel API authentication.')
    return f'{p.scheme}://{p.netloc}/api/settings/subscriptions'
def read_token(path,endpoint,username=None):
    if path:
        p=Path(path); st=p.stat()
        if st.st_mode & 0o077: die('Token file must be readable only by its owner (chmod 600).')
        val=p.read_text().strip()
    else:
        if not sys.stdin.isatty():die('Interactive API-key input requires a terminal. Use --token-file for automation.')
        if username is None:
            method=input('Authentication [1: admin login (default), 2: API key]: ').strip() or '1'
            if method=='2':
                val=getpass.getpass('Rebecca full-access API key (hidden; not saved): ').strip()
            elif method=='1':
                username=input('Rebecca full-access username: ').strip()
            else:die('Unknown authentication method.')
        if username is not None:
            password=getpass.getpass('Rebecca administrator password (hidden; not saved): ')
            if not username or not password:die('Username and password are required.')
            login=endpoint.removesuffix('/api/settings/subscriptions')+'/api/admin/token'
            payload=json.loads(read_url(login,'POST',data={'username':username,'password':password}))
            val=payload.get('access_token') or payload.get('token') or ''
    if not val or re.search(r'[\r\n\x00]',val):die('Invalid API key.')
    return val
def get_settings(endpoint,token):
    raw=json.loads(read_url(endpoint,token=token))
    s=raw.get('settings') if isinstance(raw,dict) else None
    if not isinstance(s,dict) or KEY not in s or 'custom_templates_directory' not in s or not isinstance(s.get('template_defaults'),dict):
        die('This Rebecca version did not return the expected subscription settings API. No settings changed.')
    return s
def snap(s):
    return {'custom_templates_directory':s.get('custom_templates_directory'),KEY:s[KEY],'template_defaults':{KEY:s.get('template_defaults',{}).get(KEY,True)}}
def checked_dir(value):
    p=Path(value)
    if not p.is_absolute() or p==Path('/'):die('Use an absolute, non-root template directory.')
    return p
def ensure_dir(path,mode):
    if path.exists():
        if not path.is_dir():die('Not a directory: '+str(path))
        return
    ensure_dir(path.parent,mode)
    try:
        path.mkdir(mode=mode)
        os.chmod(path,mode)
    except FileExistsError:
        if not path.is_dir():die('Not a directory: '+str(path))
def atomic_file(path,content,mode=0o644,dir_mode=0o700):
    ensure_dir(path.parent,dir_mode)
    if path.is_symlink():die('Refusing to overwrite a symbolic link.')
    if path.exists():
        if not path.is_file() or path.read_bytes()!=content:die('Refusing to overwrite a differing existing file: '+str(path))
        return
    fd,tmp=tempfile.mkstemp(prefix='.zomorod-',dir=path.parent)
    try:
        with os.fdopen(fd,'wb') as f:f.write(content);f.flush();os.fsync(f.fileno())
        os.chmod(tmp,mode)
        # Exclusive destination; never overwrite another admin's files.
        os.link(tmp,path)
    finally:
        if os.path.exists(tmp):os.unlink(tmp)
def load_asset(name,bundle):
    data=(Path(bundle)/name).read_bytes() if bundle else read_url(RELEASE+name)
    if hashlib.sha256(data).hexdigest()!=HASHES[name]:die('SHA-256 mismatch for '+name+'; no installation performed.')
    return data
def choose_native(args,api,token):
    if args.files_only or args.template_only or args.rollback:return
    if args.native_source or args.native_binary:
        if api!='http://127.0.0.1:8000/api/settings/subscriptions':die('Native deployment requires the local panel URL http://127.0.0.1:8000.')
        if args.native_binary and not args.native_sha256:die('--native-binary requires --native-sha256.')
        if args.native_source and not Path(args.native_source,'go.mod').is_file():die('Authorized Rebecca checkout not found; no files changed.')
        return
    if args.dry_run or args.yes or not sys.stdin.isatty():return
    if api=='http://127.0.0.1:8000/api/settings/subscriptions':
        try:
            read_url(api+'/zomorod',token=token);args.native_already=True;print('Native settings are already available.');return
        except RuntimeError as e:
            if 'HTTP 409' in str(e):args.native_already=True;return
            if 'HTTP 404' not in str(e):raise
    choice=input('Installation [1: full native dashboard + template (default), 2: template only]: ').strip() or '1'
    if choice=='2':return
    if choice!='1':die('Unknown installation mode.')
    if api!='http://127.0.0.1:8000/api/settings/subscriptions':die('Full native installation must run on the panel host with the local URL.')
    for candidate in (Path.cwd(),Path('/opt/rebecca/source'),Path('/opt/rebecca')):
        if (candidate/'go.mod').is_file() and (candidate/'dashboard/package-lock.json').is_file():
            args.native_source=str(candidate);break
    else:
        source=input('Authorized matching Rebecca source checkout path (required for native settings): ').strip()
        if not source:die('Native controls require a matching authorized source checkout or --native-binary. No files changed.')
        args.native_source=source
    if not Path(args.native_source,'go.mod').is_file():die('Authorized Rebecca checkout not found; no files changed.')
def native_deploy(args,token):
    if getattr(args,'native_already',False):
        print('Existing native gateway preserved.');return
    if not (args.native_source or args.native_binary):
        print('Template-only install. Native controls require the patched/native Rebecca gateway (or --native-source / --native-binary).')
        return
    data=read_url(RELEASE+'native-settings.tar.gz',limit=2*1024*1024)
    if hashlib.sha256(data).hexdigest()!=NATIVE_HASH:die('Native package SHA-256 mismatch; gateway unchanged.')
    with tempfile.TemporaryDirectory(prefix='zomorod-native-installer-') as tmp:
        base=Path(tmp)
        with tarfile.open(fileobj=io.BytesIO(data),mode='r:gz') as t:
            members=t.getmembers()
            if len(members)>32 or sum(m.size for m in members)>2*1024*1024:die('Invalid native package.')
            for m in members:
                q=Path(m.name)
                if q.is_absolute() or '..' in q.parts or not m.isfile():die('Unsafe native package.')
            t.extractall(base)
        fd=os.open(base/'token',os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
        with os.fdopen(fd,'w') as f:f.write(token)
        command=[sys.executable,str(base/'deploy.py'),'--token-file',str(base/'token')]
        if args.native_source:command+=['--source',args.native_source]
        else:command+=['--binary',args.native_binary,'--sha256',args.native_sha256]
        if args.yes:command+=['--yes']
        if args.dry_run:command+=['--dry-run']
        subprocess.run(command,check=True)
def main():
    parser=argparse.ArgumentParser(description='Install Zomorod Rebecca subscription page, without restarting services.')
    parser.add_argument('--panel-url');parser.add_argument('--token-file');parser.add_argument('--username',help='Use admin login and securely prompt for password')
    native=parser.add_mutually_exclusive_group();native.add_argument('--native-source',help='Build from an authorized matching Rebecca source checkout');native.add_argument('--native-binary',help='Deploy a private locally built compatible gateway binary');native.add_argument('--template-only',action='store_true',help='Explicitly install HTML only, without restarting Rebecca')
    parser.add_argument('--native-sha256',help='Expected SHA-256 of locally built gateway')
    parser.add_argument('--data-dir',default=os.environ.get('REBECCA_DATA_DIR','/var/lib/rebecca'))
    parser.add_argument('--templates-dir',help='Host-visible template directory; defaults to existing native setting or DATA_DIR/templates')
    parser.add_argument('--panel-templates-dir',help='Container-visible template directory, if different from the host path')
    parser.add_argument('--files-only',action='store_true',help='Install files only; activate them in Rebecca Settings manually')
    parser.add_argument('--dry-run',action='store_true')
    parser.add_argument('--yes',action='store_true',help='Skip activation confirmation (explicit global activation)')
    parser.add_argument('--local-bundle',help='Directory containing index.html and studio.html; SHA-256 verified')
    parser.add_argument('--rollback',metavar='BACKUP_JSON')
    args=parser.parse_args()
    datadir=checked_dir(args.data_dir)
    if args.rollback and args.files_only:die('Rollback uses the authenticated API, not --files-only.')
    if (args.rollback or args.files_only) and (args.native_source or args.native_binary):die('Native deployment cannot be combined with rollback or files-only.')
    if not args.files_only:
        origin=args.panel_url or input('Rebecca panel origin [http://127.0.0.1:8000]: ').strip() or 'http://127.0.0.1:8000'
        api=panel_url(origin); token=read_token(args.token_file,api,args.username); current=get_settings(api,token)
        if args.rollback:
            backup=json.loads(Path(args.rollback).read_text())
            if backup.get('format')!='zomorod-rebecca-v1' or backup.get('api')!=api or snap(current)!=backup.get('installed'):die('Rollback target changed or is not the selected panel. Restore manually from the backup instead.')
            if args.dry_run: print('Dry run: would restore the saved native settings.');return
            if not args.yes and input('Restore only previous subscription template settings? [y/N]: ').lower()!='y':die('Cancelled.')
            old=backup['previous']
            json.loads(read_url(api,'PUT',token,old))
            if snap(get_settings(api,token))!=old:die('Could not verify the rollback; inspect Rebecca Settings.')
            print('Rollback verified. No process restarted.');return
        choose_native(args,api,token)
        existing=current.get('custom_templates_directory')
        paneldir=str(checked_dir(args.panel_templates_dir or existing or args.templates_dir or str(datadir/'templates')))
        hostdir=checked_dir(args.templates_dir or paneldir)
        if existing and paneldir!=existing:die('Existing custom templates directory differs. Do not change it: use --templates-dir for host mapping or --files-only.')
    else:
        current=None;hostdir=checked_dir(args.templates_dir or str(datadir/'templates'));paneldir=str(checked_dir(args.panel_templates_dir or str(hostdir)))
    if not datadir.is_dir() and not args.templates_dir:die('Rebecca data directory not found. Run on the panel host or specify --templates-dir.')
    data=load_asset('index.html',args.local_bundle);studio=load_asset('studio.html',args.local_bundle)
    template=hostdir/NAME;studio_path=datadir/'zomorod-rebecca'/('studio-'+VERSION+'.html')
    print('Template:',template)
    print('Rebecca custom directory:',paneldir)
    print('Only subscription page template is affected. Existing users, proxy files, tunnel services and database are untouched except native settings on activation.')
    if args.dry_run:print('Dry run complete; no files or settings changed.');return
    if not args.files_only and not args.yes:
        if input('Activate globally via Rebecca API? Existing per-admin overrides remain untouched. [y/N]: ').lower()!='y':die('Cancelled. Use --files-only to stage.')
    # Keep an already-selected customized Zomorod template when upgrading the settings add-on.
    if current and current.get(KEY)==NAME and not current.get('template_defaults',{}).get(KEY,True) and template.is_file() and not template.is_symlink() and template.stat().st_size<=4*1024*1024 and b'<script id="rebecca-theme">' in template.read_bytes():
        print('Existing active Zomorod template preserved (including appearance settings).')
    else: atomic_file(template,data,dir_mode=0o755)
    atomic_file(studio_path,studio)
    if args.files_only:
        print('Files installed. In Rebecca Settings → Subscriptions, select custom directory above, turn off Use default only for Subscription Page Template and enter '+NAME)
        print('Studio file:',studio_path);return
    old=snap(current); new={KEY:NAME,'template_defaults':{KEY:False}}
    if not existing:new['custom_templates_directory']=paneldir
    expected={**old,**new}
    # Re-read immediately before writing to avoid clobbering changes.
    if snap(get_settings(api,token))!=old:die('Template settings changed during installation; staged files remain, no API mutation performed.')
    backup_dir=datadir/'zomorod-rebecca'/'backups'
    backup=backup_dir/f'settings-{time.time_ns()}.json'
    atomic_file(backup,json.dumps({'format':'zomorod-rebecca-v1','api':api,'previous':old,'installed':expected},ensure_ascii=False,indent=2).encode(),0o600)
    try:
        json.loads(read_url(api,'PUT',token,new))
        if snap(get_settings(api,token))!=expected:die('Activation settings did not match expected values.')
    except Exception:
        print('Activation not verified. Backup: '+str(backup),file=sys.stderr)
        raise
    print('Rebecca subscription template activated and verified through native API.')
    print('Studio file:',studio_path);print('Rollback backup:',backup);print('HTML activation did not restart Rebecca. Test a subscription page before sharing.')
    native_deploy(args,token)
try:main()
except KeyboardInterrupt:print('Cancelled.',file=sys.stderr);sys.exit(1)
except Exception as e:print('Error: '+str(e),file=sys.stderr);sys.exit(1)
PY
)
exec python3 -c "$PYTHON_CODE" "$@"
