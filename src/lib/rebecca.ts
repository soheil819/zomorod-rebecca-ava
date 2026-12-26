import type { UserInfo, AppClient, ChartData, UsageDataPoint } from '../types/user';
import { normalizeConfigLinks } from './subscriptionData';

type Row = Record<string, unknown>;
const row = (value: unknown): Row => value && typeof value === 'object' && !Array.isArray(value) ? value as Row : {};
const arr = (value: unknown): unknown[] => Array.isArray(value) ? value : [];
const str = (v: unknown) => typeof v === 'string' ? v : '';
const num = (v: unknown): number | null => typeof v === 'number' && Number.isFinite(v) && v >= 0 ? v : null;
const date = (v: unknown): string | null => {
  if (typeof v === 'number' && v > 0) { const d = new Date(v * 1000); return Number.isFinite(d.getTime()) ? d.toISOString() : null; }
  if (typeof v === 'string' && v && v !== '0') { const d = new Date(v); return Number.isFinite(d.getTime()) ? d.toISOString() : null; }
  return null;
};
export function normalizeRebeccaUser(payload: unknown): UserInfo {
  const d = row(row(payload).user);
  if (!str(d.username) || !['active','disabled','limited','expired','on_hold'].includes(str(d.status)) || num(d.used_traffic) === null) throw new Error('Invalid Rebecca user response');
  const next = row(arr(d.next_plans)[0]);
  return { id: num(d.id) ?? 0, username: str(d.username), status: d.status as UserInfo['status'], used_traffic: num(d.used_traffic)!, lifetime_used_traffic: num(d.lifetime_used_traffic) ?? num(d.used_traffic)!, data_limit: num(d.data_limit), expire: date(d.expire), created_at: date(d.created_at) || '', edit_at: null, online_at: date(d.online_at), online_count: num(d.online_count), data_limit_reset_strategy: str(d.data_limit_reset_strategy) || 'no_reset', proxy_settings: {}, group_ids: [], on_hold_expire_duration: num(d.on_hold_expire_duration) ?? 0, on_hold_timeout: date(d.on_hold_timeout), next_plan: Object.keys(next).length ? {user_template_id:0, data_limit:num(next.data_limit), expire:num(next.expire) ?? 0, add_remaining_traffic:next.add_remaining_traffic===true} : null };
}
export type VpnEntry = { protocol:string; name:string; url?:string; fields?:{name:string;value:string;secret?:boolean}[] };
const fileProtocols = ['openvpn','wireguard','amneziawg'] as const;
const manualProtocols = ['sstp','l2tp','pptp','ikev2','anyconnect','gre'] as const;
const labels:Record<string,string> = {openvpn:'OpenVPN',wireguard:'WireGuard',amneziawg:'AmneziaWG',sstp:'SSTP',l2tp:'L2TP/IPsec',pptp:'PPTP',ikev2:'IKEv2',anyconnect:'Cisco AnyConnect',gre:'GRE'};
export function sameSubscriptionDownload(value: unknown, origin: string, path: string): string | undefined {
  if (typeof value !== 'string' || /[\x00-\x1f\x7f]/.test(value)) return;
  try { const u = new URL(value, origin); if (u.origin !== origin || u.username || u.password || !u.pathname.startsWith(path.replace(/\/+$/,'')+'/') || !/\/(?:ov|wg|awg|openvpn|wireguard|amneziawg)\//i.test(u.pathname)) return; return u.href; } catch { return; }
}
export function normalizeRebeccaVPN(payload:unknown, origin:string, path:string): VpnEntry[] {
  const d=row(payload), result:VpnEntry[]=[], seen=new Set<string>();
  const add=(entry:VpnEntry,key:string)=>{if(!seen.has(key)){seen.add(key);result.push(entry);}};
  for (const protocol of fileProtocols) {
    const group=row(d[protocol]);
    for (const p of arr(group.profiles)) {
      const item=row(p), url=sameSubscriptionDownload(item.download_url,origin,path);
      if (url) add({protocol:labels[protocol],name:str(item.remark)||str(item.filename)||labels[protocol],url}, url);
    }
    for (const item of arr(group.downloads)) {
      const url=sameSubscriptionDownload(item,origin,path);
      if (url) add({protocol:labels[protocol],name:new URL(url).pathname.split('/').pop() || labels[protocol],url},url);
    }
  }
  for (const protocol of manualProtocols) {
    for (const item of arr(d[protocol])) {
      const p=row(item), fields:NonNullable<VpnEntry['fields']>=[];
      const keys=['server','address','port','username','password','ipsec_psk','auth_mode','ike_port','natt_port','tunnel_port','dns','client_address','server_address','mtu','ttl'];
      for (const name of keys) {
        const value=p[name]; const text=typeof value==='number' && Number.isFinite(value) ? String(value) : Array.isArray(value) ? value.filter(v=>typeof v==='string').join(', ') : str(value);
        if(text && !(name==='address' && text===p.server)) fields.push({name,value:text,secret:['password','ipsec_psk'].includes(name)});
      }
      if(fields.length && (str(p.server)||str(p.address))) add({protocol:labels[protocol],name:str(p.remark)||str(p.host_name)||labels[protocol],fields},protocol+JSON.stringify(fields));
    }
  }
  return result;
}
export function rebeccaLinks(payload:unknown, seed:string[]):string[] {
  const d=row(payload), u=row(d.user);
  const links=normalizeConfigLinks(u.links);
  return normalizeConfigLinks([...(links.length ? links : seed), ...arr(row(d.wireguard).links)]).filter(s=>!/^https?:\/\//i.test(s));
}
export function usageRanges(start:Date,end:Date,hourly:boolean):{start:string;end:string}[] {
  if (!hourly) return [{start:start.toISOString(),end:end.toISOString()}];
  const result=[]; let cursor=start.getTime();
  while(cursor<=end.getTime()){
    const d=new Date(cursor); const midnight=Date.UTC(d.getUTCFullYear(),d.getUTCMonth(),d.getUTCDate()+1);
    const stop=Math.min(end.getTime(),midnight-1);
    result.push({start:new Date(cursor).toISOString(),end:new Date(stop).toISOString()}); cursor=stop+1;
  }
  return result;
}
export function normalizeRebeccaUsage(payloads:unknown[],hourly:boolean):ChartData {
  const buckets=new Map<string,number>(), nodes=new Map<string,number>();
  for(const payload of payloads){
    const p=row(payload);
    const usage=hourly? p.hourly_usages : p.usages;
    if(!Array.isArray(usage)) throw new Error('Invalid Rebecca usage response');
    for(const entry of usage){
      const e=row(entry), bytes=num(e.used_traffic), stamp=date(hourly?e.timestamp:e.date);
      if(stamp && bytes!==null) buckets.set(stamp,(buckets.get(stamp)??0)+bytes);
    }
    for(const entry of arr(p.node_usages)){
      const e=row(entry), up=num(e.uplink), down=num(e.downlink);
      if(up===null||down===null) continue;
      const name=str(e.node_name)|| (num(e.node_id)!==null ? 'Node '+e.node_id : 'Unassigned');
      const key=name+(num(e.node_id)!==null?' (#'+e.node_id+')':''); nodes.set(key,(nodes.get(key)??0)+up+down);
    }
  }
  const points:UsageDataPoint[]=[...buckets.entries()].sort(([a],[b])=>a.localeCompare(b)).map(([period_start,total_traffic])=>({period_start,total_traffic}));
  return {period:hourly?'hour':'day',start:str(row(payloads[0]).start),end:str(row(payloads.at(-1)).end),stats:{total:points},nodeTotals:Object.fromEntries(nodes)};
}
export function rebeccaApps(base:string):AppClient[] {
  // Native Rebecca provides protocol-specific subscription URLs, but no /apps endpoint.
  const official = 'https://github.com/soheil819/avaroute/releases';
  return [
    {name:'AvaRoute',platform:'android',icon_url:'',recommended:true,import_url:'',description:{en:'Import your subscription link in AvaRoute.',fa:'لینک ساب را در آواروت وارد کنید.'},download_links:[{name:'GitHub',url:official,language:'all'}]},
    {name:'AvaRoute for macOS',platform:'macos',icon_url:'',recommended:true,import_url:'',description:{en:'Import your subscription link in AvaRoute.',fa:'لینک ساب را در آواروت وارد کنید.'},download_links:[{name:'GitHub',url:official,language:'all'}]},
    {name:'Happ',platform:'ios',icon_url:'',recommended:true,import_url:'happ://add/'+encodeURIComponent(base),description:{en:'Import the subscription in Happ.',fa:'ساب را در Happ وارد کنید.'},download_links:[{name:'Website',url:'https://happ.su/',language:'all'}]},
    {name:'v2rayN',platform:'windows',icon_url:'',recommended:true,import_url:'',description:{en:'Copy the subscription URL and import in v2rayN.',fa:'لینک ساب را کپی و در v2rayN وارد کنید.'},download_links:[{name:'GitHub',url:'https://github.com/2dust/v2rayN/releases',language:'all'}]},
    {name:'v2rayN',platform:'linux',icon_url:'',recommended:true,import_url:'',description:{en:'Copy the subscription URL and import in v2rayN.',fa:'لینک ساب را کپی و در v2rayN وارد کنید.'},download_links:[{name:'GitHub',url:'https://github.com/2dust/v2rayN/releases',language:'all'}]}
  ];
}
