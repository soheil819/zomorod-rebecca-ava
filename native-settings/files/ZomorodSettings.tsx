import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { SettingsCard } from "components/ui/settings-card";
import { Button } from "components/ui/button";
import { Input } from "components/ui/input";
import { Switch } from "components/ui/switch";
import { Textarea } from "components/ui/textarea";
import { fetch as apiFetch, getAPIErrorMessage } from "service/http";

type Theme = { config: { headers: Record<string,string>; apps?: unknown[] }; lang: string; revision: string };

const prefix = "x-zomorod-";
const defaults = { "theme-layout":"original", "theme-primary":"#C9992D", "theme-secondary":"#064C38", "show-configs":"true", "show-wireguard":"true", "show-ping":"true", "show-apps":"true", "show-announcement":"true", "announcement-mode":"always", "announcement-times":"", "announcement-duration":"60" };
const palettes = [["Emerald","#C9992D","#064C38"],["Ocean","#3B82F6","#164E63"],["Violet","#A78BFA","#4C1D95"],["Ruby","#E05265","#7F1D1D"],["Slate","#64748B","#1E293B"],["Amber","#F59E0B","#78350F"]];
const b64 = (s:string) => btoa(Array.from(new TextEncoder().encode(s), b=>String.fromCharCode(b)).join(""));
const un64 = (s:string) => {try{return new TextDecoder().decode(Uint8Array.from(atob(s),x=>x.charCodeAt(0)))}catch{return ""}};
const defaultHeaders = () => Object.fromEntries(Object.entries(defaults).map(([k,v])=>[prefix+k,v]));
export const ZomorodSettings = ({adminId,own=false,onSaved}:{adminId?:number;own?:boolean;onSaved?:()=>void}={}) => {
 const endpoint=own?"/myaccount/zomorod-appearance":adminId?`/settings/subscriptions/zomorod/admin-appearance?admin_id=${adminId}`:"/settings/subscriptions/zomorod";
 const {i18n}=useTranslation(); const fa=i18n.language.startsWith("fa"); const l=(en:string, persian:string)=>fa?persian:en;
 const [theme,setTheme]=useState<Theme|null>(null),[apps,setApps]=useState(""),[status,setStatus]=useState(""),[busy,setBusy]=useState(false),[error,setError]=useState(false);
 const [brand,setBrand]=useState(""),[support,setSupport]=useState("");
 const assign=(t:Theme)=>{setTheme({...t,config:{...t.config,headers:{...defaultHeaders(),...t.config.headers}}});setBrand(un64(t.config.headers[prefix+"store-name-b64"]||""));setSupport(un64(t.config.headers[prefix+"support-id-b64"]||""));setApps(t.config.apps?.length?JSON.stringify(t.config.apps,null,2):"");};
 const refresh=async()=>{setBusy(true);setStatus("");try{assign(await apiFetch<Theme>(endpoint));setError(false)}catch(e){setError(true);setStatus(getAPIErrorMessage(e)||String(e))}finally{setBusy(false)}};
 useEffect(()=>{setTheme(null);void refresh()},[endpoint]);
 const get=(k:string)=>theme?.config.headers[prefix+k]||"";
 const put=(k:string,v:string)=>setTheme(t=>t?({...t,config:{...t.config,headers:{...t.config.headers,[prefix+k]:v}}}):t);
 const save=async()=>{if(!theme)return;setBusy(true);setStatus("");setError(false);try{
 const headers={...theme.config.headers};delete headers[prefix+"store-name-b64"];delete headers[prefix+"support-id-b64"];if(brand.trim())headers[prefix+"store-name-b64"]=b64(brand.trim());let s=support.trim();if(/^@?[A-Za-z0-9_]{4,64}$/.test(s))s="https://t.me/"+s.replace(/^@/,"");if(s)headers[prefix+"support-id-b64"]=b64(s);headers[prefix+"announcement-times"]=get("announcement-times").split(",").map(x=>x.trim()).filter(Boolean).join(",");
 const list=apps.trim()?JSON.parse(apps):[];if(!Array.isArray(list))throw Error(l("Apps must be a JSON array","فهرست برنامه‌ها باید آرایه JSON باشد"));
 const cleaned=list.map((a:any)=>({name:String(a.name??""),platform:String(a.platform??""),icon_url:String(a.icon_url??""),recommended:a.recommended===true,import_url:"",description:{fa:String(a.description?.fa??""),en:String(a.description?.en??"")},download_links:Array.isArray(a.download_links)?a.download_links.map((d:any)=>({name:String(d.name??""),url:String(d.url??""),language:String(d.language??"all")})):[]}));
 assign(await apiFetch<Theme>(endpoint,{method:"PUT",body:{config:{headers,apps:cleaned},lang:theme.lang,revision:theme.revision}}));onSaved?.();setStatus(l("Appearance saved. Refresh a subscription page to see it.","ظاهر ذخیره شد؛ صفحه اشتراک را تازه‌سازی کنید."));
 }catch(e){setError(true);setStatus(getAPIErrorMessage(e)||String(e))}finally{setBusy(false)}};
 const reset=()=>{if(theme){assign({...theme,lang:"fa",config:{headers:defaultHeaders()}});setStatus(l("Defaults selected; save to apply.","پیش‌فرض انتخاب شد؛ برای اعمال ذخیره کنید."));setError(false)}};
 const box="flex flex-col gap-2 min-w-0 text-sm font-medium";
 return <SettingsCard title={own||adminId?l("Private Zomorod appearance","ظاهر اختصاصی زمرد"):l("Zomorod subscription appearance","تنظیمات ظاهری زمرد")} description={own||adminId?l("Only this admin’s users inherit this appearance.","فقط کاربران متعلق به این ادمین این ظاهر را دریافت می‌کنند."):l("Change the active Zomorod template for all users. Separate from global subscription settings.","ظاهر قالب فعال زمرد برای همه کاربران؛ مستقل از تنظیمات عمومی اشتراک.")} actions={<><Button type="button" variant="outline" disabled={busy} onClick={refresh}>{l("Refresh","بازخوانی")}</Button><Button type="button" variant="outline" disabled={!theme||busy} onClick={reset}>{l("Reset","پیش‌فرض")}</Button><Button type="button" loading={busy} disabled={!theme||busy} onClick={save}>{l("Save appearance","ذخیره ظاهر")}</Button></>}>
 {status&&<p role="status" className={error?"text-sm text-red-500":"text-sm text-emerald-500"}>{status}</p>}
 {!theme?<p className="text-sm text-panel-text-muted">{busy?l("Loading…","در حال دریافت…"):l("Template settings could not be loaded.","تنظیمات قالب دریافت نشد.")}</p>:<>
 <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
 <label className={box}>{l("Layout","چیدمان")}<select className="rounded-lg border border-panel-border bg-panel-surface p-2.5" value={get("theme-layout")} onChange={e=>put("theme-layout",e.target.value)}>{["original","neon","atlas","glass"].map(v=><option key={v} value={v}>{v[0].toUpperCase()+v.slice(1)}</option>)}</select></label>
 <label className={box}>{l("Default language","زبان پیش‌فرض")}<select className="rounded-lg border border-panel-border bg-panel-surface p-2.5" value={theme.lang} onChange={e=>setTheme(t=>t?({...t,lang:e.target.value}):t)}>{[["fa","فارسی"],["en","English"],["ru","Русский"],["zh","中文"]].map(([v,n])=><option key={v} value={v}>{n}</option>)}</select></label>
 <label className={box}>{l("Primary color","رنگ اصلی")}<div className="flex gap-2 items-center"><input aria-label={l("Primary color","رنگ اصلی")} type="color" className="w-12 h-9" value={get("theme-primary")} onChange={e=>put("theme-primary",e.target.value)}/><Input value={get("theme-primary")} onChange={e=>put("theme-primary",e.target.value)}/></div></label>
 <label className={box}>{l("Secondary color","رنگ دوم")}<div className="flex gap-2 items-center"><input aria-label={l("Secondary color","رنگ دوم")} type="color" className="w-12 h-9" value={get("theme-secondary")} onChange={e=>put("theme-secondary",e.target.value)}/><Input value={get("theme-secondary")} onChange={e=>put("theme-secondary",e.target.value)}/></div></label>
 <div className="md:col-span-2 flex gap-2 flex-wrap">{palettes.map(([name,p,s])=><Button type="button" variant="outline" key={name} onClick={()=>setTheme(t=>t?({...t,config:{...t.config,headers:{...t.config.headers,[prefix+"theme-primary"]:p,[prefix+"theme-secondary"]:s}}}):t)}><span className="inline-block w-3 h-3 rounded-full" style={{background:p}}/><span className="inline-block w-3 h-3 rounded-full" style={{background:s}}/>{name}</Button>)}</div>
 <label className={box}>{l("Brand name","نام برند")}<Input maxLength={80} value={brand} placeholder="Zomorod Ava" onChange={e=>setBrand(e.target.value)}/></label>
 <label className={box}>{l("Support URL","آدرس پشتیبانی")}<Input value={support} placeholder="@username / https://…" onChange={e=>setSupport(e.target.value)}/></label>
 <div className="md:col-span-2 rounded-xl p-4 text-white" style={{background:get("theme-secondary"),border:`1px solid ${get("theme-primary")}`}}><div className="flex justify-between gap-2 items-center"><b>{brand||"Zomorod Ava"}</b><span style={{color:get("theme-primary")}}>{get("theme-layout").toUpperCase()}</span></div><div className="mt-3 rounded-full h-2 bg-black/30"><div className="rounded-full h-2 w-2/3" style={{background:get("theme-primary")}}/></div><p className="text-xs opacity-70 mt-2">{l("Color preview","پیش‌نمایش رنگ")}</p></div>
 </div>
 <div className="grid grid-cols-1 md:grid-cols-2 gap-3">{[["show-configs","Configurations","کانفیگ‌ها"],["show-wireguard","WireGuard","وایرگارد"],["show-ping","Connection test","تست اتصال"],["show-apps","Application guides","راهنمای برنامه‌ها"],["show-announcement","Announcement","اطلاعیه"]].map(([k,en,p])=><label key={k} className="flex items-center justify-between border border-panel-border rounded-lg p-3 text-sm">{l(en,p)}<Switch checked={get(k)==="true"} onCheckedChange={v=>put(k,String(v))}/></label>)}</div>
 <div className="grid grid-cols-1 md:grid-cols-3 gap-3"><label className={box}>{l("Announcement mode","حالت اطلاعیه")}<select className="rounded-lg border border-panel-border bg-panel-surface p-2.5" value={get("announcement-mode")} onChange={e=>put("announcement-mode",e.target.value)}><option value="always">{l("Always","همیشه")}</option><option value="scheduled">{l("Scheduled","زمان‌بندی")}</option></select></label><label className={box}>{l("Times (HH:MM)","ساعت‌ها")}<Input disabled={get("announcement-mode")!=="scheduled"} value={get("announcement-times")} placeholder="09:00,21:30" onChange={e=>put("announcement-times",e.target.value)}/></label><label className={box}>{l("Duration (minutes)","مدت (دقیقه)")}<Input disabled={get("announcement-mode")!=="scheduled"} type="number" min={1} max={1440} value={get("announcement-duration")} onChange={e=>put("announcement-duration",e.target.value)}/></label></div>
 <label className={box}>{l("Custom app list (JSON, optional)","فهرست سفارشی برنامه‌ها (JSON، اختیاری)")}<Textarea rows={5} value={apps} placeholder='[{"name":"AvaRoute","platform":"android","download_links":[]}]' onChange={e=>setApps(e.target.value)}/></label>
 </>}
 </SettingsCard>;
};
