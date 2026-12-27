// The app itself must open without a signal. usage: offline.js [url]
const {chromium,devices}=require('playwright');const url=process.argv[2]||'http://localhost:8080';
(async()=>{const b=await chromium.launch(),c=await b.newContext({...devices['iPhone 13'],defaultBrowserType:undefined}),p=await c.newPage();
await p.goto(url);await p.evaluate(()=>navigator.serviceWorker.ready);await p.waitForTimeout(800);await c.setOffline(true);await p.reload();await p.waitForSelector('.where',{timeout:8000});
await p.waitForTimeout(1500);console.log('offline home:',(await p.locator('#view').innerText()).replace(/\n+/g,' | ').slice(0,160));await b.close()})().catch(e=>{console.log('FAIL',e.message);process.exit(1)})
