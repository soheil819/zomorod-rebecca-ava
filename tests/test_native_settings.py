import subprocess,tempfile,unittest
from pathlib import Path
BASE=Path(__file__).resolve().parents[1]
class NativeSettingsTest(unittest.TestCase):
 def setUp(self):
  self.tmp=tempfile.TemporaryDirectory();self.root=Path(self.tmp.name)
  (self.root/'go.mod').write_text('module github.com/rebeccapanel/rebecca\n')
  for p in ('dashboard/src/components','dashboard/src/pages','internal/app/api','internal/app/user'):(self.root/p).mkdir(parents=True,exist_ok=True)
  (self.root/'internal/app/api/routes.go').write_text('package api\nfunc example(){\n\tr.HandleFunc("/settings/subscriptions", s.requireSudo(s.handleSubscriptionSettings))\n\tr.HandleFunc("/myaccount", s.requireAdmin(s.handleMyAccount))\n}\n')
  (self.root/'dashboard/src/pages/IntegrationSettingsPage.tsx').write_bytes(b'<SettingsCard\r\n\t\t\t\t\t\t\t\ttitle={t("settings.subscriptions.globalTitle")}\r\n/>\r\nconst settings = admin.subscription_settings || {};\r\n return (\r\n <>\r\n')
  (self.root/'dashboard/src/pages/MyAccountPage.tsx').write_bytes(b'{currentSection === "info" && (\r\n\t\t\t\t<div className="flex flex-col gap-4">\r\n')
  (self.root/'internal/app/user/subscription.go').write_text('type SubscriptionRenderRequest struct {\n Identifier string\n}\nfunc (s Service) ResolveSubscriptionAlias(ctx context.Context, path string, query url.Values) (SubscriptionRenderRequest, bool, error) {\n}\nfunc (s Service) resolveSubscriptionUser(ctx context.Context, req SubscriptionRenderRequest) (UserDetail, error) {\n}\n\nfunc renderDummy() {\n\treturn renderSubscriptionPageTemplate(content, user, rawLinks, path+"/usage", options)\n}\n')
  (self.root/'internal/app/user/links.go').write_text('primary := selectPrimaryLink(links, credentialKey != "", subadress != "", preferredType(req.Preferred, settings.DefaultSubscriptionType))\n')
 def tearDown(self):self.tmp.cleanup()
 def run_patch(self,*args,ok=True):
  r=subprocess.run(['python3',str(BASE/'native-settings/apply.py'),str(self.root),*args],capture_output=True,text=True);self.assertEqual(r.returncode==0,ok,r.stdout+r.stderr);return r
 def test_dry_apply_idempotent(self):
  self.run_patch();self.assertFalse((self.root/'internal/app/api/zomorod_settings.go').exists());self.run_patch('--apply');p=self.root/'dashboard/src/pages/IntegrationSettingsPage.tsx';b=p.read_bytes();self.assertIn(b'ZomorodSettings',b);self.assertNotIn(b'\n',b.replace(b'\r\n',b''));self.run_patch('--apply');self.assertEqual(p.read_bytes(),b)
 def test_no_partial_on_conflict(self):
  p=self.root/'dashboard/src/components/ZomorodSettings.tsx';p.write_text('other');self.run_patch('--apply',ok=False);self.assertEqual(p.read_text(),'other');self.assertFalse((self.root/'internal/app/api/zomorod_settings.go').exists())
 def test_refuse_version_mismatch(self):
  (self.root/'dashboard/src/pages/IntegrationSettingsPage.tsx').write_text('different UI');self.run_patch('--apply',ok=False);self.assertFalse((self.root/'internal/app/api/zomorod_settings.go').exists())
if __name__=='__main__':unittest.main(verbosity=2)
