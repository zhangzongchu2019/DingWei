const fs=require('fs');const path=require('path');const {chromium,webkit}=require('playwright');
(async()=>{let engine=process.argv.includes('--webkit')?webkit:chromium;
const browser=await engine.launch({headless:true,...(engine===webkit?{executablePath:'/tmp/coder56-mobile2-artifacts-20261121/webkit-run.sh'}:{})});
try{const context=await browser.newContext({viewport:{width:393,height:852},deviceScaleFactor:3,isMobile:true,hasTouch:true});const page=await context.newPage();
const source=fs.readFileSync(path.join(process.env.MOBILE2_WORKTREE||'/tmp/wt-coder-mobile2','internal/m8/console_login_newplat.go'),'utf8').split('const newPlatformLoginPageHTML = `')[1].split('`\n')[0];
await page.setContent(source); console.log(JSON.stringify({engine:engine.name(),version:browser.version(),elements:await page.evaluate(()=>[...document.querySelectorAll('input,button')].map(el=>{const r=el.getBoundingClientRect();return{id:el.id,offsetParent:el.offsetParent&&el.offsetParent.tagName,width:r.width,height:r.height,hidden:el.hidden,hiddenAncestor:el.closest('[hidden]')?.id||null,display:getComputedStyle(el).display,oldIncluded:el.offsetParent!==null,newIncluded:el.offsetParent!==null&&r.width>0&&r.height>0}}))},null,2));
}finally{await browser.close()}})().catch(e=>{console.error(e);process.exitCode=1});
