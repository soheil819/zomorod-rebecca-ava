#!/usr/bin/env python3
"""Install original Zomorod native settings/namespaces into an authorized Rebecca source checkout. No network or live deployment."""
import argparse,hashlib,os,sys,tempfile,re
from pathlib import Path
BASE=Path(__file__).resolve().parent
FILES={
 'ZomorodSettings.tsx':'dashboard/src/components/ZomorodSettings.tsx',
 'ZomorodNamespaces.tsx':'dashboard/src/components/ZomorodNamespaces.tsx',
 'zomorod_settings.go':'internal/app/api/zomorod_settings.go',
 'zomorod_settings_test.go':'internal/app/api/zomorod_settings_test.go',
 'zomorod_admin_appearance.go':'internal/app/api/zomorod_admin_appearance.go',
 'zomorod_admin_appearance_test.go':'internal/app/api/zomorod_admin_appearance_test.go',
 'zomorod_namespaces.go':'internal/app/api/zomorod_namespaces.go',
 'zomorod_store_profile.go':'internal/app/api/zomorod_store_profile.go',
 'zomorod_namespace.go':'internal/app/user/zomorod_namespace.go',
 'zomorod_namespace_test.go':'internal/app/user/zomorod_namespace_test.go',
}
PREVIOUS={'ZomorodSettings.tsx':'a59e475a1118cf22a78aa64d23fad74f7af041a13430e002ea469becb2232d50'}
ROUTE='r.HandleFunc("/settings/subscriptions/zomorod", s.requireSudo(s.handleZomorodSettings))'
NS='r.HandleFunc("/settings/subscriptions/zomorod/namespaces", s.requireAdmin(s.handleZomorodNamespaces))'
APPEAR='r.HandleFunc("/settings/subscriptions/zomorod/admin-appearance", s.requireAdmin(s.handleZomorodAdminAppearance))'
MY_NS='r.HandleFunc("/myaccount/zomorod-namespace", s.requireAdmin(s.handleZomorodNamespaces))'
MY_APPEAR='r.HandleFunc("/myaccount/zomorod-appearance", s.requireAdmin(s.handleZomorodAdminAppearance))'
IMPORT='import { ZomorodSettings } from "components/ZomorodSettings";'
NS_IMPORT='import { ZomorodNamespaces } from "components/ZomorodNamespaces";'
CARD='{subscriptionBundle?.settings?.subscription_page_template === "subscription/zomorod-rebecca-0.1.1-preview.html" && <ZomorodSettings />}'
NS_CARD='{userData?.role === "full_access" && <ZomorodNamespaces onSaved={() => { void refetchSubscriptionSettings(); }} />}'
ADMIN_CARD='{userData?.role === "full_access" && <ZomorodSettings key={admin.id} adminId={admin.id} onSaved={() => { void refetchSubscriptionSettings(); }} />}'

def after(text,anchor,addition):
 if addition in text:return text
 if text.count(anchor)!=1:raise ValueError('Unsupported Rebecca integration anchor')
 return text.replace(anchor,anchor+addition,1)
def before(text,anchor,addition):
 if addition in text:return text
 if text.count(anchor)!=1:raise ValueError('Unsupported Rebecca integration anchor')
 return text.replace(anchor,addition+anchor,1)
def checked(root,rel):
 p=root/rel
 if not p.parent.is_dir() or p.is_symlink() or p.parent.resolve()!=p.parent:raise ValueError(f'Unsafe/missing target directory: {rel}')
 return p

def prepare(root):
 root=root.resolve();plan={}
 if not (root/'go.mod').is_file() or 'module github.com/rebeccapanel/rebecca' not in (root/'go.mod').read_text():raise ValueError('Not a compatible Rebecca source checkout')
 for name,rel in FILES.items():
  path=checked(root,rel);data=(BASE/'files'/name).read_bytes()
  if path.exists():
   old=path.read_bytes()
   if old==data:continue
   if hashlib.sha256(old).hexdigest()!=PREVIOUS.get(name):raise ValueError(f'Existing differing file: {rel}')
  plan[path]=data
 def edit(rel,transform):
  p=checked(root,rel);original=p.read_bytes();nl=b'\r\n' if b'\r\n' in original else b'\n';text=original.decode().replace('\r\n','\n');result=transform(text).replace('\n',nl.decode()).encode()
  if result!=original:plan[p]=result
 def routes(text):
  text=after(text,'r.HandleFunc("/settings/subscriptions", s.requireSudo(s.handleSubscriptionSettings))','\n\t'+ROUTE)
  text=after(text,ROUTE,'\n\t'+NS);text=after(text,NS,'\n\t'+APPEAR)
  text=after(text,'r.HandleFunc("/myaccount", s.requireAdmin(s.handleMyAccount))','\n\t'+MY_NS);return after(text,MY_NS,'\n\t'+MY_APPEAR)
 edit('internal/app/api/routes.go',routes)
 def settings(text):
  if IMPORT not in text:text=IMPORT+'\n'+text
  if NS_IMPORT not in text:text=NS_IMPORT+'\n'+text
  anchor='<SettingsCard\n\t\t\t\t\t\t\t\ttitle={t("settings.subscriptions.globalTitle")}'
  if CARD not in text:text=before(text,anchor,CARD+'\n\t\t\t\t\t\t\t')
  if NS_CARD not in text:text=after(text,CARD,'\n\t\t\t\t\t\t\t'+NS_CARD)
  if ADMIN_CARD not in text:
   pat=r'(const settings = admin\.subscription_settings \|\| \{\};\n\s*return \(\n\s*<>)(\n)'
   if len(re.findall(pat,text))!=1:raise ValueError('Unsupported admin subscription overrides UI')
   text=re.sub(pat,lambda m:m[1]+'\n\t\t\t\t\t\t\t\t\t\t\t\t\t'+ADMIN_CARD+m[2],text,count=1)
  return text
 edit('dashboard/src/pages/IntegrationSettingsPage.tsx',settings)
 def account(text):
  if NS_IMPORT not in text:text=NS_IMPORT+'\n'+text
  if IMPORT not in text:text=IMPORT+'\n'+text
  return after(text,'{currentSection === "info" && (\n\t\t\t\t<div className="flex flex-col gap-4">','\n\t\t\t\t\t<ZomorodNamespaces own />\n\t\t\t\t\t<ZomorodSettings own />')
 edit('dashboard/src/pages/MyAccountPage.tsx',account)
 def subscription(text):
  text=after(text,'type SubscriptionRenderRequest struct {','\n\tZomorodAdminID   int64')
  text=after(text,'func (s Service) ResolveSubscriptionAlias(ctx context.Context, path string, query url.Values) (SubscriptionRenderRequest, bool, error) {','\n\tif req, matched, err := s.resolveZomorodNamespace(ctx, path); matched || err != nil {\n\t\treturn req, matched, err\n\t}')
  return after(text,'func (s Service) resolveSubscriptionUser(ctx context.Context, req SubscriptionRenderRequest) (UserDetail, error) {','\n\tif req.ZomorodAdminID > 0 {\n\t\treturn s.resolveZomorodNamespaceUser(ctx, req)\n\t}')
 edit('internal/app/user/subscription.go',subscription)
 edit('internal/app/user/links.go',lambda t:after(t,'primary := selectPrimaryLink(links, credentialKey != "", subadress != "", preferredType(req.Preferred, settings.DefaultSubscriptionType))','\n\tif private := zomorodNamespaceLink(settings, admin, salt, req.RequestOrigin, token); private != "" {\n\t\tlinks.Set("zomorod-private", private)\n\t\tprimary = private\n\t}'))
 return plan

def atomic_write(path,data):
 fd,name=tempfile.mkstemp(prefix='.'+path.name+'.zomorod-',dir=path.parent);tmp=Path(name)
 try:
  with os.fdopen(fd,'wb') as f:f.write(data);f.flush();os.fsync(f.fileno())
  os.chmod(tmp,path.stat().st_mode&0o777 if path.exists() else 0o644);os.replace(tmp,path)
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
