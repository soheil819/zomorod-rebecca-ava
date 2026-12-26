import subprocess,tempfile,unittest
from pathlib import Path
BASE=Path(__file__).resolve().parents[1]
class NativeSettingsTest(unittest.TestCase):
 def setUp(self):
  self.tmp=tempfile.TemporaryDirectory();self.root=Path(self.tmp.name)
  (self.root/'go.mod').write_text('module github.com/rebeccapanel/rebecca\n')
  for p in ('dashboard/src/components','dashboard/src/pages','internal/app/api'):(self.root/p).mkdir(parents=True,exist_ok=True)
  (self.root/'internal/app/api/routes.go').write_text('package api\nfunc example(){\n\tr.HandleFunc("/settings/subscriptions", s.requireSudo(s.handleSubscriptionSettings))\n}\n')
  (self.root/'dashboard/src/pages/IntegrationSettingsPage.tsx').write_bytes(b'<SettingsCard\r\n\t\t\t\t\t\t\t\ttitle={t("settings.subscriptions.globalTitle")}\r\n/>')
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
