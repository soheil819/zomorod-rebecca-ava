import os, json, shutil, tempfile, subprocess, threading, unittest
from pathlib import Path
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
BASE=Path(__file__).resolve().parents[1]
KEY='subscription_page_template'
class TestInstaller(unittest.TestCase):
 def setUp(self):
  self.temp=tempfile.TemporaryDirectory();self.root=Path(self.temp.name);self.data=self.root/'data';self.data.mkdir()
  self.token=self.root/'token';self.token.write_text('fake-qa-token');self.token.chmod(0o600)
  self.settings={'custom_templates_directory':None,KEY:'subscription/index.html','template_defaults':{KEY:True,'clash_subscription_template':False},'subscription_path':'custom-sub','subscription_ports':[443,8443],'subscription_support_url':'https://example.test'}
  self.initial=json.loads(json.dumps(self.settings));self.calls=[];parent=self
  class Handler(BaseHTTPRequestHandler):
   def log_message(self,*a):pass
   def respond(self,v,status=200):
    self.send_response(status);self.send_header('Content-Type','application/json');self.end_headers();self.wfile.write(json.dumps(v).encode())
   def do_GET(self):
    if self.path!='/api/settings/subscriptions' or self.headers['Authorization']!='Bearer fake-qa-token':return self.respond({},401)
    parent.calls.append(('GET',None));self.respond({'settings':parent.settings,'admins':[]})
   def do_PUT(self):
    if self.path!='/api/settings/subscriptions' or self.headers['Authorization']!='Bearer fake-qa-token':return self.respond({},401)
    d=json.loads(self.rfile.read(int(self.headers['Content-Length'])));parent.calls.append(('PUT',d))
    for k,v in d.items():
     if k=='template_defaults':parent.settings[k].update(v)
     else:parent.settings[k]=v
    self.respond(parent.settings)
  self.http=ThreadingHTTPServer(('127.0.0.1',0),Handler);self.thread=threading.Thread(target=self.http.serve_forever,daemon=True);self.thread.start()
 def tearDown(self):
  self.http.shutdown();self.http.server_close();self.temp.cleanup()
 def run_install(self,*args,ok=True):
  cmd=['bash',str(BASE/'install.sh'),'--data-dir',str(self.data),'--local-bundle',str(BASE/'prebuilt'),'--panel-url',f'http://127.0.0.1:{self.http.server_port}','--token-file',str(self.token),'--yes',*args]
  p=subprocess.run(cmd,capture_output=True,text=True,timeout=35)
  self.assertEqual(p.returncode==0,ok,p.stdout+p.stderr)
  self.assertNotIn('fake-qa-token',p.stdout+p.stderr);return p
 def test_activate_preserve_and_rollback(self):
  result=self.run_install()
  self.assertIn('Template-only install.',result.stdout)
  self.assertEqual(self.settings[KEY],'subscription/zomorod-rebecca-0.1.1-preview.html')
  self.assertFalse(self.settings['template_defaults'][KEY]);self.assertFalse(self.settings['template_defaults']['clash_subscription_template'])
  self.assertEqual(self.settings['subscription_ports'],[443,8443]);self.assertEqual(self.settings['subscription_path'],'custom-sub')
  installed=self.data/'templates'/self.settings[KEY];self.assertTrue(installed.is_file());self.assertEqual(installed.stat().st_mode&0o777,0o644);self.assertEqual(installed.parent.stat().st_mode&0o777,0o755)
  backup=next((self.data/'zomorod-rebecca/backups').glob('*.json'));self.assertEqual(backup.stat().st_mode&0o777,0o600)
  self.run_install('--rollback',str(backup));self.assertEqual(self.settings,self.initial)
 def test_manual_and_idempotent(self):
  self.run_install('--files-only');self.run_install('--files-only');self.assertEqual(self.calls,[])
 def test_missing_native_source_refused(self):
  self.run_install('--native-source',str(self.root/'not-a-source'),ok=False);self.assertFalse((self.data/'templates').exists())
 def test_dry_run(self):
  self.run_install('--dry-run');self.assertFalse((self.data/'templates').exists());self.assertTrue(all(c[0]=='GET' for c in self.calls))
 def test_hash_rejection(self):
  fake=self.root/'fake';fake.mkdir();(fake/'index.html').write_text('tampered');shutil.copyfile(BASE/'prebuilt/studio.html',fake/'studio.html')
  self.run_install('--local-bundle',str(fake),ok=False);self.assertFalse((self.data/'templates').exists());self.assertEqual(self.settings,self.initial)
 def test_existing_template_dir_and_overwrite_refusal(self):
  d=self.root/'existing';d.mkdir();self.settings['custom_templates_directory']=str(d)
  self.run_install();self.assertEqual(self.settings['custom_templates_directory'],str(d))
  installed=d/self.settings[KEY];installed.write_text('changed')
  self.run_install(ok=False);self.assertEqual(installed.read_text(),'changed')
 def test_preserve_active_custom_appearance_on_upgrade(self):
  self.run_install()
  installed=self.data/'templates'/self.settings[KEY]
  original=installed.read_bytes();custom=original.replace(b'"x-zomorod-theme-layout":"original"',b'"x-zomorod-theme-layout":"glass"',1)
  self.assertNotEqual(custom,original);installed.write_bytes(custom)
  existing=json.loads(json.dumps(self.settings));self.run_install()
  self.assertEqual(installed.read_bytes(),custom);self.assertEqual(self.settings,existing)
 def test_rollback_conflict(self):
  self.run_install();backup=next((self.data/'zomorod-rebecca/backups').glob('*.json'))
  self.settings[KEY]='subscription/other.html';self.run_install('--rollback',str(backup),ok=False);self.assertEqual(self.settings[KEY],'subscription/other.html')
 def test_token_permission_and_origin_validation(self):
  self.token.chmod(0o644);self.run_install(ok=False);self.token.chmod(0o600)
  self.run_install('--panel-url','http://example.test',ok=False);self.assertEqual(self.calls,[])
if __name__=='__main__':unittest.main(verbosity=2)
