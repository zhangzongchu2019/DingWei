const c=require('/tmp/coder-a3-playwright/node_modules/playwright');
const w=require('/tmp/coder-mobile2-pw163/node_modules/playwright');
function wrap(engine,actual){return new Proxy(engine,{get(t,k){if(k==='launch'||k==='launchPersistentContext')return async(...args)=>{const i=k==='launch'?0:1;const o={...(args[i]||{})};o.executablePath=o.executablePath||process.env.PW_WEBKIT_EXECUTABLE||'/tmp/coder-view-idle-h2-tls/webkit266-tls-run.sh';delete o.channel;o.args=[];args[i]=o;const b=await t[k](...args);console.error('[REVIEW_ENGINE] requested='+engine.name()+' actual='+actual+' browser='+ (k==='launch'?b.version():'persistent'));return b;};return Reflect.get(t,k)}})}
const wk=wrap(w.webkit,'webkit');
module.exports={...c,webkit:wk,chromium:c.chromium};
