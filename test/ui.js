// Walks through the app on a phone-sized screen. usage: node ui.js outdir [light|dark] [url]
const {chromium,devices}=require('playwright');const [,,out,scheme='light',url='http://localhost:8080']=process.argv;
(async()=>{const b=await chromium.launch();
const c=await b.newContext({...devices['iPhone 13'],defaultBrowserType:undefined,colorScheme:scheme,geolocation:{latitude:40.7359,longitude:-73.9911},permissions:['geolocation'],timezoneId:'America/New_York',serviceWorkers:'block'});
const p=await c.newPage(),bad=[];let broken=0;p.setDefaultTimeout(15000);
p.on('console',m=>{if(m.type()==='error')bad.push(m.text())});p.on('pageerror',e=>{broken++;bad.push('ERROR '+e.message)});p.on('requestfailed',r=>{if(!/ABORTED/.test(r.failure().errorText))bad.push('FAILED '+r.url().slice(0,90)+' '+r.failure().errorText)});
let n=0;const shot=async t=>{await p.waitForTimeout(1500);await p.screenshot({path:`${out}/${scheme}-${++n}-${t}.png`});
 const w=await p.evaluate(()=>[...document.querySelectorAll('#sheet *')].filter(e=>!e.closest('.chips,svg')&&e.getBoundingClientRect().right>innerWidth+1).map(e=>e.className+':'+e.textContent.slice(0,30)).slice(0,3));if(w.length)bad.push(t+' overflows: '+w)};
const step=async(t,f)=>{try{await f();await shot(t)}catch(e){broken++;bad.push(t+': '+e.message.split('\n')[0]);await shot(t+'-FAIL')}};
await step('home',async()=>{await p.goto(url);await p.waitForSelector('.board')});
await step('search',async()=>{await p.click('.where');await p.fill('input.q','union square');await p.waitForSelector('.item b:has-text("Union")')});
await step('plan',async()=>{await p.locator('.item').first().click();await p.waitForSelector('.card')});
await step('trip',async()=>{await p.locator('.card').first().click();await p.waitForSelector('.leg')});
await step('trip-full',async()=>{await p.click('#grip')});
await step('going',async()=>{await p.click('button.go')});
await step('station',async()=>{await p.goto(url);await p.waitForTimeout(500);await p.evaluate(()=>history.replaceState({name:'home'},''));await p.reload();await p.locator('.board').first().click();await p.waitForSelector('.chips button')});
await step('options',async()=>{await p.goBack();await p.click('.where');await p.fill('input.q','fort lee');await p.waitForSelector('.item b:has-text("Fort Lee")');await p.locator('.item').first().click();await p.waitForSelector('.card');await p.getByRole('button',{name:'Options'}).click()});
await step('when',async()=>{await p.getByRole('button',{name:'Done'}).click();await p.waitForSelector('.card');await p.getByRole('button',{name:'Leave now'}).click()});
console.log(scheme,'problems:',bad.length);[...new Set(bad)].forEach(x=>console.log(' ',x));await b.close();process.exit(broken?1:0)})();
