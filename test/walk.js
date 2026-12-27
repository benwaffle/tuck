// Screenshots of every screen for design review. usage: walk.js outdir [url] [light|dark]
const {chromium,devices}=require('playwright');const [,,O,U='http://localhost:8080',scheme='light']=process.argv;
(async()=>{const b=await chromium.launch(),c=await b.newContext({...devices['iPhone 13'],defaultBrowserType:undefined,colorScheme:scheme,geolocation:{latitude:40.7359,longitude:-73.9911},permissions:['geolocation'],timezoneId:'America/New_York',serviceWorkers:'block'});
const open=async(state,wait,name,{full,scroll,before,store}={})=>{const p=await c.newPage();p.on('pageerror',e=>console.log(name,'ERROR',e.message));try{
if(store)await p.addInitScript(s=>{for(const k in s)localStorage.setItem(k,JSON.stringify(s[k]))},store);
await p.goto(U+(state.name==='plan'?`/?to=${state.to.lat},${state.to.lon},${state.to.name}`:state.name==='search'?'/?find=to':'/'));if(wait)await p.waitForSelector(wait,{timeout:45000});await p.waitForTimeout(2200);if(before)await before(p);if(full){await p.click('#grip');await p.waitForTimeout(500)}if(scroll)await p.evaluate(y=>document.querySelector('#view').scrollTop=y,scroll);await p.waitForTimeout(700);await p.screenshot({path:`${O}/${name}.png`})}catch(e){console.log(name,e.message.split('\n')[0]);await p.screenshot({path:`${O}/${name}.png`})}await p.close()};
const F={name:'Montclair',sub:'NJ',kind:'town',lat:40.8259,lon:-74.209},M={name:'Montclair State University',lat:40.8625,lon:-74.198},H={name:'Hoboken Terminal',lat:40.7349,lon:-74.0279};
const st={saved:{home:{name:'Home',sub:'350 5th Avenue',lat:40.7484,lon:-73.9857}},recent:[F,H]};
await Promise.all([open({name:'home'},'.board','1-home',{store:st}),open({name:'home'},'.board','2-home-full',{store:st,full:1})]);
await Promise.all([open({name:'search',field:'to'},'input.q','3-search-idle',{store:st}),open({name:'search',field:'to'},'input.q','4-search-results',{store:st,before:async p=>{await p.fill('input.q','bedford');await p.waitForTimeout(900)}})]);
await open({name:'plan',to:F},'.card','5-plan');await open({name:'plan',to:F},'.card','6-plan-full',{full:1});
await open({name:'plan',to:M},'.card','7-plan-nj',{full:1});
await open({name:'plan',to:F},'.card','8-trip',{before:async p=>{await p.locator('.card').first().click();await p.waitForTimeout(2500)}});
await open({name:'plan',to:F},'.card','9-trip-full',{before:async p=>{await p.locator('.card').first().click();await p.waitForTimeout(1500)},full:1});
await open({name:'plan',to:F},'.card','a-going',{before:async p=>{await p.locator('.card').first().click();await p.waitForTimeout(1500);await p.click('button.go');await p.waitForTimeout(1500)}});
await open({name:'home'},'.board','b-station',{before:async p=>{await p.locator('.board').first().click();await p.waitForTimeout(2000)}});
await open({name:'plan',to:F},'.card','c-upcoming',{before:async p=>{await p.locator('.card').first().click();await p.waitForTimeout(1500);await p.locator('.leg button.also').first().click();await p.waitForTimeout(1500)}});
await open({name:'plan',to:F},'.card','d-save',{before:async p=>{await p.getByRole('button',{name:'Save'}).click();await p.waitForTimeout(500)}});
await open({name:'home'},'.board','e-run',{before:async p=>{await p.locator('.board').first().click();await p.locator('#view button.board').first().click();await p.waitForSelector('.call');await p.waitForTimeout(1500)}});
await open({name:'home'},'.board','f-run-full',{before:async p=>{await p.locator('.board.bus').first().click();await p.locator('#view button.board').first().click();await p.waitForSelector('.call');await p.waitForTimeout(1500)},full:1});
await b.close()})()
