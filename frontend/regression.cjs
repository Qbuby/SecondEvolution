// Only run against an isolated local test DB. Never reuse production config.
const {chromium}=require('playwright')
const BASE=process.env.BASE||'http://localhost:8102'
if(!/^http:\/\/localhost:[0-9]{4,5}$/.test(BASE) || !process.env.STAFF)throw Error('Set BASE=http://localhost:PORT and STAFF to the disposable test token only.')
const bad=[]
function check(name,ok,detail=''){console.log(ok?'PASS':'FAIL',name,detail);if(!ok)bad.push(name)}
;(async()=>{
 const b=await chromium.launch({executablePath:process.env.CHROME_PATH||undefined,headless:true,args:['--disable-gpu']})
 try{
 const ctx=await b.newContext({viewport:{width:1366,height:860},locale:'zh-CN',reducedMotion:'reduce',serviceWorkers:'block'})
 const p=await ctx.newPage()
 const errors=[],missing=[]
 if(process.env.TRACE){p.on('response',r=>console.log('network',r.status(),new URL(r.url()).pathname));p.on('pageerror',e=>console.log(e.message.slice(0,110)));p.on('requestfailed',r=>console.log(r.failure().errorText))}
 p.setDefaultTimeout(26000)
 p.on('pageerror',e=>errors.push(e.message.slice(0,80)))
 p.on('response',r=>{if(r.status()>=400&&r.request().resourceType()==='image')missing.push(new URL(r.url()).pathname)})
 let fault='',hits=0,leaked=false
 await ctx.route('**/*',r=>{
  const req=r.request(),u=new URL(req.url())
  if (u.origin!==BASE)return r.abort()
  if ((req.postData()||'').includes('QA-MEMORY'))leaked=true
  if(fault&&(req.method()+' '+u.pathname).match(fault)){
   hits++
   return r.fulfill({status:503,json:{error:{code:'service_unavailable'}}})
  }
  return r.continue()
 })
 const cdp=await ctx.newCDPSession(p)
 await cdp.send('WebAuthn.enable')
 await cdp.send('WebAuthn.addVirtualAuthenticator',{options:{protocol:'ctap2',transport:'internal',hasResidentKey:true,hasUserVerification:true,isUserVerified:true,automaticPresenceSimulation:true}})
 const wait=(ms=290)=>p.waitForTimeout(ms)
 const nc=k=>p.locator('[data-nc="'+k+'"]:visible').first()
 const go=async slug=>{await p.evaluate(s=>location.hash=s,slug);await wait()}
 const api=path=>p.evaluate(async a=>(await fetch('/api/v1/'+a)).json(),path)
 async function faultTest(name,pattern,action){
  hits=0;fault=pattern;await action();await wait(430);fault=''
  const alert=(await p.locator('[role=alert]:visible').allTextContents()).join('')
  check(name,!!hits&&!!alert&&/服务|重试|网络/.test(alert),'simulated503='+hits+', visible='+!!alert)
 }
 await p.goto(BASE+'/#home',{waitUntil:'domcontentloaded'})
 await p.click('[data-provider="passkey"]')
 await p.waitForSelector('.rail14')
 await wait()
 for (const slug of ['partners','journal','papers','neurasilk','capsule','calibration','baseline','contact']){
  await go(slug)
  await p.setViewportSize({width:390,height:844});await wait(130)
  const m=await p.evaluate(()=>[document.documentElement.scrollWidth-innerWidth,document.body.innerText.length,document.documentElement.dataset.view])
  check(slug+' mobile',m[0]<3&&m[1]>100,'overflow='+m[0]+' textLength='+m[1]+' view='+m[2])
  await p.setViewportSize({width:1366,height:860});await wait(100)
 }
 console.log('region choices',await p.locator('#ct-country option[value]:not([value=""])').count())
 for(const [name,value]of Object.entries({fullName:'测试用户',city:'上海',phone:'13800138000',email:'local@example.test'}))await p.fill('#ct-'+name,value)
 await p.selectOption('#ct-country','CN')
 await p.locator('#ct-perspective').click()
 await p.fill('#ct-evolutionGoal','QA-MEMORY')
 await p.click('.ctForm button[type=submit]')
 await nc('wire').waitFor()
 await faultTest('order failure shown',/^POST \/api\/v1\/orders$/,()=>nc('wire').click())
 await nc('wire').click();await nc('confirm').waitFor()
 const initial=(await api('orders')).orders[0]
 const me=(await api('me')).me
 const member=me.memberNo.replace(/ · /g,'')
 const ref=member.slice(0,8)+' ··· '+member.slice(-4)
 check('payment uses member number',(await p.innerText('.ncPage')).includes(ref))
 await nc('backBill').click()
 await nc('canopy').click()
 await p.locator('#shell14 .rail14 button').first().click()
 await go('deposit')
 check('quote changed to circular',(await p.innerText('.ncPage')).includes('环形舱口'))
 hits=0;fault=/^PATCH .*\/orders\/[^/]+$/
 await nc('wire').click();await wait(550)
 check('failed canopy update blocks payment',hits===1&&!(await nc('confirm').count())&&(await p.locator('[role=alert]:visible').count())>0)
 fault=''
 if(await nc('wire').count())await nc('wire').click()
 await nc('confirm').waitFor()
 const orders=(await api('orders')).orders
 check('change same order canopy',orders.length===1&&orders[0].id===initial.id&&orders[0].canopy===2,'stored='+orders[0].canopy)
 await go('contact');await p.locator('#ct-perspective').click()
 check('reflections survive same-page order',await p.inputValue('#ct-evolutionGoal')==='QA-MEMORY')
 await p.reload({waitUntil:'domcontentloaded'});await p.waitForSelector('#ct-fullName')
 check('private answers cleared on reload',await p.inputValue('#ct-evolutionGoal')==='')
 await go('deposit');await nc('wire').waitFor()
 check('reload restores circular',(await p.innerText('.ncPage')).includes('环形舱口'))
 await nc('wire').click()
 await faultTest('transfer failure shown',/^POST .*\/transfer$/,()=>nc('confirm').click())
 await nc('confirm').click();await nc('refresh').waitFor()
 await faultTest('status failure shown',/^GET .*\/orders$/,()=>nc('refresh').click())
 const inv=orders[0].deposit?.invoice||orders[0].invoice
 const resp=await fetch(BASE+'/api/v1/staff/confirm/'+inv,{method:'POST',redirect:'error',headers:{'Content-Type':'application/json','X-SE-Request':'web','X-Staff-Token':process.env.STAFF},body:JSON.stringify({verified:true,amountCNY:500000,ref:'BANK-TEST'})})
 check('local staff confirm',resp.status===200)
 await nc('refresh').click()
 await p.locator('[data-city]').first().click()
 await faultTest('preference failure shown',/^PATCH .*\/preferences$/,()=>nc('save').click())
 await nc('save').click()
 await nc('account').waitFor()
 const updated=(await api('me')).me
 const hospital=(await api('calibration/hospitals')).hospitals.find(h=>h.id===updated.calibration.preferences.place)
 await nc('account').click()
 await p.waitForSelector('.identity14')
 const h=await p.innerText('#house')
 check('preferred hospital in profile',h.includes(hospital.name.zh))
 check('profile uses same member number',h.includes(ref))
 check('confirmed canopy in profile',h.includes('环形舱口'))
 check('no skipped chapter',h.includes('03　/')||!h.includes('04　/'))
 await p.click('[data-act=credential]')
 const code=await p.innerText('.pane14 code')
 check('credential uses member number',code.replace(/^SE · /,'').replace(/ /g,'')===member)
 await p.keyboard.press('Escape')
 await p.click('[data-act=story]')
 await p.locator('.pane14 textarea').last().fill('QA-MEMORY-2')
 const hold=p.locator('.pane14 .primary14').first()
 const localEdit=(await hold.innerText()).includes('本页暂存')
 if(localEdit){
  await hold.click();await p.click('[data-act=story]')
 }
 check('reflections editable temporarily',localEdit&&(await p.locator('.pane14 textarea').last().inputValue())==='QA-MEMORY-2')
 await p.keyboard.press('Escape')
 check('no reflection in network requests',!leaked)
 await go('baseline');await nc('bill').click();await wait(450)
 check('paid deposit details open receipt',p.url().endsWith('#deposit')&&(await p.innerText('body')).includes(inv))
 await go('visit');await nc('clear').click()
 await faultTest('clear failure shown',/^PATCH .*\/preferences$/,()=>nc('remove').click())
 await nc('remove').click();await p.waitForSelector('[data-city]')
 check('no clear button without preferences',!(await nc('clear').count()))
 await go('private');await p.reload({waitUntil:'domcontentloaded'});await p.waitForSelector('.identity14')
 const h2=await p.innerText('#house')
 check('order identifier survives reload',h2.includes(initial.id)||h2.includes(inv))
 fault=/^GET .*\/calibration\/hospitals$/
 await p.reload({waitUntil:'domcontentloaded'});await wait(1050)
 check('session startup offers retry on missing data',!!(await p.locator('[role=alert]:visible').count())&&/重试/.test(await p.innerText('body')))
 fault=''
 if(await p.locator('[data-retry-membership]:visible').count()){
  await p.click('[data-retry-membership]');await p.waitForSelector('.identity14')
  check('retry restores profile', (await p.innerText('#house')).includes(ref))
 }else check('retry restores profile',false)
 check('no uncaught JS errors',!errors.length,JSON.stringify(errors))
 check('no missing images',!missing.length,JSON.stringify([...new Set(missing)].slice(0,6)))
 console.log('FAILED CHECKS',bad.length)
 if(bad.length)process.exitCode=1
 }finally{await b.close()}
})().catch(e=>{console.error(e.message.slice(0,350),e.stack.split('\n').filter(l=>l.includes('regression.cjs:')).slice(-2));process.exitCode=2})
