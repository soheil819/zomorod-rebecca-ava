import { useState } from 'react';
import { Copy, Download, Eye, EyeOff, ShieldCheck } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { useCopyToClipboard } from '@/hooks/useCopyToClipboard';
import type { VpnEntry } from '@/lib/rebecca';

export function RebeccaVPN({entries}:{entries:VpnEntry[]}) {
 const {t}=useTranslation();const [filter,setFilter]=useState('all');const [revealed,setRevealed]=useState<Record<string,boolean>>({});
 const {copyToClipboard,isCopied}=useCopyToClipboard();
 const protocols=[...new Set(entries.map(e=>e.protocol))];
 if(!entries.length)return null;
 return <section className="treasury-links-section mt-4" data-rebecca-vpn aria-label={t('rebecca.title')}>
  <header className="treasury-links-header"><div className="treasury-links-heading"><span><ShieldCheck className="size-5"/></span><div><h2>{t('rebecca.title')}</h2><p>{t('rebecca.description')}</p></div></div></header>
  <div className="pro-protocol-filters" aria-label={t('pro.filterProtocol')}>{['all',...protocols].map(p=><button key={p} type="button" aria-pressed={p===filter} onClick={()=>setFilter(p)}>{p==='all'?t('pro.allProtocols'):p}</button>)}</div>
  <div className="space-y-2 mt-3">{entries.filter(e=>filter==='all'||e.protocol===filter).map((entry,i)=>{
   const key=entry.protocol+'-'+entry.name+'-'+i;
   return <article className="rounded-xl border bg-card p-3 break-all" data-rb-protocol={entry.protocol} key={key}>
    <div className="flex items-center justify-between gap-2"><div><strong>{entry.name}</strong><p className="text-xs text-muted-foreground">{entry.protocol}</p></div>
     {entry.url && <div className="flex gap-1"><button className="treasury-link-action" type="button" title={t('qr.copy')} onClick={()=>void copyToClipboard(entry.url!,key)}>{isCopied(key)?'✓':<Copy className="size-4"/>}</button><a className="treasury-link-action" title={t('rebecca.download')} href={entry.url} download rel="noreferrer"><Download className="size-4"/></a></div>}
    </div>
    {entry.fields && <dl className="mt-2 space-y-1 text-xs">{entry.fields.map(f=>{const id=key+'-'+f.name;return <div key={id} className="flex items-center justify-between gap-2"><dt className="text-muted-foreground">{t('rebecca.fields.'+f.name,{defaultValue:f.name})}</dt><dd className="flex gap-1 items-center"><bdi>{f.secret&&!revealed[id]?'••••••••':f.value}</bdi>{f.secret&&<button type="button" title={t('rebecca.reveal')} onClick={()=>setRevealed(v=>({...v,[id]:!v[id]}))}>{revealed[id]?<EyeOff className="size-4"/>:<Eye className="size-4"/>}</button>}<button type="button" className="treasury-link-action" title={t('qr.copy')} onClick={()=>void copyToClipboard(f.value,id)}>{isCopied(id)?'✓':<Copy className="size-4"/>}</button></dd></div>})}</dl>}
   </article>;
  })}</div>
  <p className="text-xs text-muted-foreground mt-3">{t('rebecca.note')}</p>
 </section>;
}
