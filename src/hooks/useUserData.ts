import useSWR from 'swr';
import {useMemo} from 'react';
import { HttpError } from '@/lib/fetcher';
import { getSubscriptionPath, safeExternalUrl } from '@/lib/subscriptionData';
import { normalizeRebeccaUser, rebeccaLinks, normalizeRebeccaVPN, usageRanges, normalizeRebeccaUsage, rebeccaApps } from '@/lib/rebecca';
import type { InfoHeaders, ConfigData } from '@/types/user';
const seed=()=>document.getElementById('rb-seed');
const path=()=>getSubscriptionPath(window.location.pathname);
const base=()=>window.location.origin+path();
const seedLinks=()=>Array.from(seed()?.querySelectorAll('[data-rb-link]')??[]).map(el=>el.getAttribute('data-rb-link')||'');
const retryable = (e:Error) => !(e instanceof HttpError) || ![401,403,404,410].includes(e.status);
async function request(url:string) {
  const controller = new AbortController(); const timer=setTimeout(()=>controller.abort(),15000);
  try {const response=await fetch(url,{headers:{Accept:'application/json'},cache:'no-store',signal:controller.signal,redirect:'error',referrerPolicy:'no-referrer'});
    if(!response.ok) throw new HttpError(response.status);
    return await response.json() as Record<string,unknown>;
  } finally {clearTimeout(timer);}
}
async function loadInfo(url:string) {
  const raw=await request(url);
  const user=normalizeRebeccaUser(raw);
  const headers:InfoHeaders={'announce': typeof raw.announce==='string'?raw.announce:seed()?.dataset.announcement, 'announce-url':typeof raw.announce_url==='string'?raw.announce_url:seed()?.dataset.announceUrl,'support-url':seed()?.dataset.support};
  const isRevoked = user.status !== 'active' && user.status !== 'on_hold';
  const config:ConfigData={links:rebeccaLinks(raw,isRevoked?[]:seedLinks()),vpn:normalizeRebeccaVPN(raw,window.location.origin,path())};
  return {user,headers,config,updatedAt:Date.now()};
}
const useRebecca=()=>useSWR(base()+'/info',loadInfo,{refreshInterval:30000,dedupingInterval:5000,errorRetryCount:2,shouldRetryOnError:retryable,revalidateOnFocus:true});
export const useUserInfo=()=>{ const {data:r,error,isLoading,isValidating,mutate}=useRebecca();return {data:error&&!retryable(error)?undefined:r?.user,headers:r?.headers,error,isLoading,isValidating,updatedAt:r?.updatedAt??null,refresh:async()=>{await mutate();}};};
export const useConfigData=()=>{const {data,error,isLoading,mutate}=useRebecca();return{data:error&&!retryable(error)?undefined:data?.config,error,isLoading,refresh:mutate};};
export const useChartData=(start:Date,period='hour',shouldFetch=true)=>{
  const end=new Date(start.getTime()+(period==='hour'?86400000:0));
  const {data,error,mutate}=useSWR(shouldFetch?[base()+'/usage',start.toISOString(),period]:null,async ([url,startIso,granularity])=>{
    const from=new Date(startIso),to=granularity==='hour'?end:new Date();
    const results=await Promise.all(usageRanges(from,to,granularity==='hour').map(range=>request(url+'?'+new URLSearchParams(range))));
    return normalizeRebeccaUsage(results,granularity==='hour');
  },{errorRetryCount:2,shouldRetryOnError:retryable,refreshInterval:60000,revalidateOnFocus:false});
  return {chartData:data,chartError:error,refresh:mutate};
};
export const useApps=()=>({apps:useMemo(()=>window.__REBECCA_THEME_CONFIG__?.apps ?? rebeccaApps(base()),[]),appsError:null,appsLoading:false});
export const useSupportUrl=()=>{const{headers}=useUserInfo();return{supportUrl:safeExternalUrl(headers?.['support-url'],true)||null};};
