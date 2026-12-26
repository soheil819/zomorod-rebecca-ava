import {createServer} from 'node:http';
import {readFile,mkdir} from 'node:fs/promises';
import {once} from 'node:events';
import assert from 'node:assert/strict';

const template=await readFile('rebecca/index.html','utf8');
const studio=await readFile('rebecca/studio.html','utf8');
const prefix='/sub/test-token';
const links=['vless://00000000-0000-4000-8000-000000000001@edge.example:443#VLESS%20test','ss://YWVzLTEyOC1nY206ZmFrZQ@edge.example:443#Shadowsocks','hysteria2://dummy@edge.example:443#HY2','masque://fake@edge.example:443#MASQUE'];
const esc=v=>String(v).replace(/&/g,'&amp;').replace(/"/g,'&quot;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
const base={username:'demo-rebecca',status:'active',id:1,used_traffic:3*1024**3,lifetime_used_traffic:5*1024**3,data_limit:10*1024**3,expire:Math.floor(Date.now()/1000)+86400*9,created_at:'2026-01-01T00:00:00Z',online_at:new Date().toISOString(),online_count:2,data_limit_reset_strategy:'month',next_plans:[]};
let theme='original',primary='#C9992D',secondary='#064C38',showWG=true,status=200,hideConfigs=false;const paths=[],errors=[];
const vpn=(origin)=>({openvpn:{profiles:[{remark:'OV-4',download_url:origin+prefix+'/ov/ov-4.ovpn'}]},wireguard:{profiles:[{remark:'WG-1',download_url:origin+prefix+'/wg/wg-1.conf'}],links:[]},amneziawg:{profiles:[{remark:'AWG-1',download_url:origin+prefix+'/awg/awg-1.conf'}]},l2tp:[{remark:'L2TP-1',server:'vpn.example',port:1701,username:'demo',password:'fake-password',ipsec_psk:'fake-psk'}],pptp:[{server:'vpn.example',port:1723}],ikev2:[{server:'ike.example',port:500}],anyconnect:[{server:'ac.example',port:443}],sstp:[{server:'sstp.example',port:443}],gre:[{server:'gre.example',mtu:1400}]});
function render(){
 const values={brand_name:'Zomorod Rebecca',support_url:'https://t.me/support',announce:'Demo & <safe>',announce_url:'https://example.com/',usage_url:prefix+'/usage','user.subscription_url':prefix};
 const html=template.replace(/{% for link in links %}([\s\S]*?){% endfor %}/,(_,part)=>links.map(l=>part.replace('{{ link }}',esc(l))).join('')).replace(/{{ ([\w.]+) }}/g,(_,key)=>esc(values[key]||''));
 const cfg={headers:{'x-zomorod-theme-layout':theme,'x-zomorod-theme-primary':primary,'x-zomorod-theme-secondary':secondary,'x-zomorod-show-configs':String(!hideConfigs),'x-zomorod-show-wireguard':String(showWG),'x-zomorod-show-ping':'true','x-zomorod-show-apps':'true','x-zomorod-show-announcement':'true'}};
 return html.replace(/<script id="rebecca-theme">[\s\S]*?<\/script>/,'<script id="rebecca-theme">window.__REBECCA_THEME_CONFIG__='+JSON.stringify(cfg)+';</script>');
}
const server=createServer((req,res)=>{
 const url=new URL(req.url,'http://127.0.0.1:'+server.address().port);paths.push(url.pathname);const json=(data,status=200)=>{res.writeHead(status,{'Content-Type':'application/json'});res.end(JSON.stringify(data));};
 if(url.pathname==='/studio') {res.writeHead(200,{'Content-Type':'text/html'});return res.end(studio);}
 if(url.pathname===prefix){theme=['original','neon','atlas','glass'].includes(url.searchParams.get('layout'))?url.searchParams.get('layout'):'original';res.writeHead(200,{'Content-Type':'text/html'});return res.end(render());}
 if(url.pathname===prefix+'/info')return json({user:base,announce:'Demo & <safe>',announce_url:'https://example.com/',...vpn(url.origin)},status);
 if(url.pathname===prefix+'/usage'){const start=new Date(url.searchParams.get('start')),end=new Date(url.searchParams.get('end'));const same=start.toISOString().slice(0,10)===end.toISOString().slice(0,10); const stamp=start.toISOString().slice(0,10);return json({start:start.toISOString(),end:end.toISOString(),usages:[{date:stamp,used_traffic:2*1024**3},{date:end.toISOString().slice(0,10),used_traffic:1024**3}],hourly_usages:same?[{timestamp:start.toISOString(),used_traffic:1024**3}]:[],node_usages:[{node_id:1,node_name:'Finland',uplink:1024**3,downlink:0},{node_id:2,node_name:'Germany',uplink:0,downlink:2*1024**3}]});}
 res.writeHead(404);res.end();
});
server.listen(54182,'127.0.0.1');await once(server,'listening');
const origin='http://127.0.0.1:'+server.address().port;

console.log('Preview: '+origin+prefix+'?layout=glass; Studio: '+origin+'/studio');
