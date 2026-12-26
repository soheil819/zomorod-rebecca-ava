#!/usr/bin/env python3
"""Install the original Zomorod native settings module into your own authorized Rebecca source checkout.
No network, no private source distribution, no live server or DB access.
"""
import argparse, os, sys, tempfile
from pathlib import Path
BASE=Path(__file__).resolve().parent
FILES={
 'ZomorodSettings.tsx':'dashboard/src/components/ZomorodSettings.tsx',
 'zomorod_settings.go':'internal/app/api/zomorod_settings.go',
 'zomorod_settings_test.go':'internal/app/api/zomorod_settings_test.go',
}
ROUTE='r.HandleFunc("/settings/subscriptions/zomorod", s.requireSudo(s.handleZomorodSettings))'
IMPORT='import { ZomorodSettings } from "components/ZomorodSettings";'
CARD='{subscriptionBundle?.settings?.subscription_page_template === "subscription/zomorod-rebecca-0.1.1-preview.html" && <ZomorodSettings />}'

def prepare(root):
 root=root.resolve(); plan={}
 if not (root/'go.mod').is_file() or 'module github.com/rebeccapanel/rebecca' not in (root/'go.mod').read_text():raise ValueError('Not a compatible Rebecca source checkout')
 for name,rel in FILES.items():
  path=root/rel;data=(BASE/'files'/name).read_bytes()
  if not path.parent.is_dir() or path.is_symlink() or path.parent.resolve()!=path.parent:raise ValueError(f'Unsafe/missing target directory: {rel}')
  if path.exists() and path.read_bytes()!=data:raise ValueError(f'Existing differing file: {rel}')
  if not path.exists():plan[path]=data
 routes=root/'internal/app/api/routes.go'; original=routes.read_bytes(); nl=b'\r\n' if b'\r\n' in original else b'\n'; text=original.decode().replace('\r\n','\n')
 anchor='r.HandleFunc("/settings/subscriptions", s.requireSudo(s.handleSubscriptionSettings))'
 if text.count(anchor)!=1:raise ValueError('Unsupported settings routes entry point')
 if ROUTE not in text:plan[routes]=text.replace(anchor,anchor+'\n\t'+ROUTE,1).replace('\n',nl.decode()).encode()
 page=root/'dashboard/src/pages/IntegrationSettingsPage.tsx'; original=page.read_bytes(); nl=b'\r\n' if b'\r\n' in original else b'\n'; text=original.decode().replace('\r\n','\n')
 anchor='<SettingsCard\n\t\t\t\t\t\t\t\ttitle={t("settings.subscriptions.globalTitle")}'
 if text.count(anchor)!=1:raise ValueError('Unsupported subscription settings UI entry point')
 if (IMPORT in text)!=(CARD in text):raise ValueError('Incomplete existing native integration; review manually')
 if CARD not in text:plan[page]=(IMPORT+'\n'+text.replace(anchor,CARD+'\n\t\t\t\t\t\t\t'+anchor,1)).replace('\n',nl.decode()).encode()
 for p in (routes,page):
  if p.is_symlink() or p.parent.resolve()!=p.parent:raise ValueError('Unsafe source path')
 return plan

def atomic_write(path,data):
 fd,name=tempfile.mkstemp(prefix='.'+path.name+'.zomorod-',dir=path.parent)
 tmp=Path(name)
 try:
  with os.fdopen(fd,'wb') as f:f.write(data);f.flush();os.fsync(f.fileno())
  if path.exists():os.chmod(tmp,path.stat().st_mode&0o777)
  else:os.chmod(tmp,0o644)
  os.replace(tmp,path)
 finally:
  if tmp.exists():tmp.unlink()

def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('source',type=Path);p.add_argument('--apply',action='store_true');args=p.parse_args();plan=prepare(args.source)
 if not plan:print('Zomorod integration already present; no changes.');return
 for path in plan:print('Would install/update:',path.relative_to(args.source.resolve()))
 if not args.apply:print('Dry run only. Pass --apply on a clean git branch to install.');return
 old={p:p.read_bytes() if p.exists() else None for p in plan};done=[]
 try:
  for p,body in plan.items():atomic_write(p,body);done.append(p)
 except Exception:
  for p in reversed(done):
   if old[p] is None:p.unlink()
   else:atomic_write(p,old[p])
  raise
 print('Source integration installed. Review git diff, test, rebuild and deploy using your authorized Rebecca workflow. No live service changed.')
if __name__=='__main__':
 try:main()
 except Exception as e:print('Refused:',e,file=sys.stderr);sys.exit(1)
