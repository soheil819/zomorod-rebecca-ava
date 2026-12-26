import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { SettingsCard } from "components/ui/settings-card";
import { Button } from "components/ui/button";
import { Input } from "components/ui/input";
import { Switch } from "components/ui/switch";
import { fetch as apiFetch, getAPIErrorMessage } from "service/http";
import useGetUser from "hooks/useGetUser";

type AdminNamespace = { admin_id:number; username:string; slug:string; enabled:boolean; user_count:number; subscription_domain:string;store_name:string;support_id:string;custom_appearance:boolean };
const suggest=(u:string,id:number)=>u.toLowerCase().replace(/[^a-z0-9_-]+/g,"-").replace(/^[-_]+|[-_]+$/g,"").slice(0,32)||`admin-${id}`;
const defaults=(r:AdminNamespace)=>({...r,slug:r.slug||suggest(r.username,r.admin_id),store_name:r.store_name||r.username,support_id:r.support_id||""});
export const ZomorodNamespaces = ({own=false,onSaved}:{own?:boolean;onSaved?:()=>void}) => {
 const {i18n}=useTranslation();const fa=i18n.language.startsWith("fa");const l=(en:string,p:string)=>fa?p:en;
 const {userData}=useGetUser();const endpoint=own?"/myaccount/zomorod-namespace":"/settings/subscriptions/zomorod/namespaces";
 const [rows,setRows]=useState<AdminNamespace[]>([]),[busy,setBusy]=useState<number|null>(null),[status,setStatus]=useState(""),[error,setError]=useState(false),[available,setAvailable]=useState(true);
 const assign=(data:AdminNamespace[])=>setRows(data.map(defaults));
 const refresh=async()=>{setBusy(-1);try{assign(await apiFetch<AdminNamespace[]>(endpoint));setAvailable(true);setStatus("");setError(false)}catch(e){setError(true);setAvailable(false);setStatus(getAPIErrorMessage(e)||String(e))}finally{setBusy(null)}};
 useEffect(()=>{void refresh()},[endpoint]);
 const update=(id:number,patch:Partial<AdminNamespace>)=>setRows(r=>r.map(x=>x.admin_id===id?{...x,...patch}:x));
 const save=async(row:AdminNamespace)=>{setBusy(row.admin_id);setError(false);setStatus("");try{const data=await apiFetch<AdminNamespace[]>(endpoint,{method:"PUT",body:{admin_id:row.admin_id,slug:row.slug.trim(),enabled:row.enabled,store_name:row.store_name.trim(),support_id:row.support_id.trim()}});assign(data);onSaved?.();setStatus(l("Store settings and private path saved.","تنظیمات فروشگاه و مسیر اختصاصی ذخیره شد."))}catch(e){setError(true);setStatus(getAPIErrorMessage(e)||String(e))}finally{setBusy(null)}};
 const prefix=(r:AdminNamespace)=>`${window.location.origin}/sub/${r.slug||"<slug>"}/`;
 const field="text-xs font-medium text-panel-text-muted flex flex-col gap-1 min-w-0";
 const shown=own?rows:rows.filter(r=>r.username!==userData?.username);
 return <SettingsCard title={own?l("My store and private subscription","فروشگاه و ساب اختصاصی من"):l("Admin store management","مدیریت فروشگاه ادمین‌ها")} description={l("Set each store name, support contact and private subscription path separately. Only the owning admin's signed tokens work on its private path.","نام فروشگاه، آیدی پشتیبانی و مسیر اختصاصی هر ادمین جداگانه تنظیم می‌شود. فقط توکن کاربران همان ادمین مجاز است.")} actions={<Button type="button" variant="outline" disabled={busy!==null} onClick={refresh}>{l("Refresh","بازخوانی")}</Button>}>
 {status&&<p role="status" className={error?"text-sm text-red-500":"text-sm text-emerald-500"}>{status}</p>}
 {!available?<p className="text-sm text-panel-text-muted">{l("Store settings unavailable.","تنظیمات فروشگاه در دسترس نیست.")}</p>:shown.map(row=><div key={row.admin_id} className="rounded-xl bg-panel-surface border border-panel-border p-3.5 flex flex-col gap-3"><div className="flex justify-between gap-2 flex-wrap"><b className="text-panel-text">{row.username}</b><span className="text-sm text-panel-text-muted">{row.user_count} {l("users","کاربر")}</span></div><div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-[minmax(0,1.05fr)_minmax(0,1fr)_minmax(0,1fr)_auto] gap-3 items-end"><label className={field}>{l("Store name","نام فروشگاه")}<Input maxLength={80} value={row.store_name} onChange={e=>update(row.admin_id,{store_name:e.target.value})}/></label><label className={field}>{l("Support ID","آیدی پشتیبانی")}<Input dir="ltr" placeholder="@support / https://…" value={row.support_id} onChange={e=>update(row.admin_id,{support_id:e.target.value})}/></label><label className={field}>{l("Private slug","مسیر اختصاصی")}<Input dir="ltr" maxLength={32} placeholder="store-name" value={row.slug} onChange={e=>update(row.admin_id,{slug:e.target.value.toLowerCase()})}/></label><div className="flex gap-2 items-center flex-wrap"><label className="flex items-center gap-2 text-sm"><Switch checked={row.enabled} onCheckedChange={v=>update(row.admin_id,{enabled:v})}/>{l("Path","مسیر")}</label><Button type="button" disabled={busy!==null} loading={busy===row.admin_id} onClick={()=>save(row)}>{l("Save","ذخیره")}</Button></div></div><div className="flex flex-wrap gap-2 items-center"><code dir="ltr" className="flex-1 rounded bg-panel-surface p-2 text-xs break-all">{prefix(row)}&lt;subscription-token&gt;</code><Button type="button" variant="outline" size="sm" disabled={!row.slug} onClick={async()=>{try{await navigator.clipboard.writeText(prefix(row));setError(false);setStatus(l("Prefix copied.","مسیر کپی شد."))}catch{setError(true);setStatus(l("Copy failed.","کپی ناموفق بود."))}}}>{l("Copy prefix","کپی مسیر")}</Button></div>{!row.enabled&&<p className="text-xs text-panel-text-muted">{l("Private path is inactive. Enable and save to activate.","مسیر اختصاصی غیرفعال است؛ برای فعال‌سازی روشن و ذخیره کنید.")}</p>}{row.subscription_domain&&<p className="text-xs text-panel-text-muted" dir="ltr">{l("Admin domain:","دامنه ادمین:")} {row.subscription_domain}</p>}</div>)}
 </SettingsCard>;
};
