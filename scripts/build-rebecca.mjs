import {readFile,writeFile,mkdir} from 'node:fs/promises';
const cfg={headers:{'x-zomorod-theme-layout':'original','x-zomorod-theme-primary':'#C9992D','x-zomorod-theme-secondary':'#064C38','x-zomorod-show-configs':'true','x-zomorod-show-wireguard':'true','x-zomorod-show-ping':'true','x-zomorod-show-apps':'true','x-zomorod-show-announcement':'true','x-zomorod-announcement-mode':'always','x-zomorod-announcement-times':'','x-zomorod-announcement-duration':'60'}};
const raw=await readFile('dist/index.html','utf8');
const runtime=await readFile('plugin/zomorod-runtime.js','utf8');
const escJs=(s)=>s.replace(/\{\{/g,'\\x7b\\x7b');
const safeJSON=(obj)=>JSON.stringify(obj).replace(/</g,'\\u003c').replace(/\{/g,'{');
const initial='<script id="rebecca-theme">window.__REBECCA_THEME_CONFIG__='+safeJSON(cfg)+';</script>';
// Pongo2 normalizes all template tags before parsing: encode the literal
// i18next interpolation delimiters in minified script strings.
const html=raw.replace(/<script\b[^>]*>[\s\S]*?<\/script>/g,m=>escJs(m))
 .replace('</head>',initial+'\n<script>'+runtime+'</script>\n</head>');
const tokens=[...html.matchAll(/\{\{[^}]*\}\}|\{%[^%]*%\}/g)].map(x=>x[0]);
if(tokens.length!==9 || tokens.some(s=>!/^\{\{ (?:brand_name|support_url|announce|announce_url|usage_url|user\.subscription_url|link) \}\}$|^\{% (?:for link in links|endfor) %\}$/.test(s))) throw new Error('Unexpected Pongo token: '+JSON.stringify(tokens));
await mkdir('rebecca',{recursive:true});await writeFile('rebecca/index.html',html);
console.log('Rebecca template written:',Buffer.byteLength(html),'bytes; template tokens:',tokens.length);
const studio=await readFile('rebecca/studio-shell.html','utf8');
const studioJS=await readFile('rebecca/studio.js','utf8');
await writeFile('rebecca/studio.html',studio.replace('__TEMPLATE_B64__',()=>Buffer.from(html).toString('base64')).replace('__STUDIO_JS__',()=>studioJS));
