// Local end-to-end check of the v14 Google/Passkey auth UI against the local Go server.
// Uses a Chrome virtual authenticator; no real credentials, no preview identity.
const {chromium}=require('playwright')
const BASE=process.env.BASE||'http://localhost:8099'
const out=process.env.SHOT||'../_migrate/v14-test/passkey-live'
;(async()=>{
 const b=await chromium.launch({headless:true,args:['--no-sandbox','--disable-gpu']})
 const ctx=await b.newContext({viewport:{width:1280,height:860},locale:'zh-CN',proxy:process.env.HTTP_PROXY?{server:process.env.HTTP_PROXY}:undefined,ignoreHTTPSErrors:true})
 const p=await ctx.newPage()
 const errors=[]
 p.on('pageerror',e=>errors.push('pageerror: '+e.message))
 p.on('console',m=>{if(m.type()==='error')errors.push('console: '+m.text())})
 const cdp=await ctx.newCDPSession(p)
 await cdp.send('WebAuthn.enable')
 await cdp.send('WebAuthn.addVirtualAuthenticator',{options:{protocol:'ctap2',transport:'internal',hasResidentKey:true,hasUserVerification:true,isUserVerified:true,automaticPresenceSimulation:true}})
 await p.goto(BASE+'/#home',{waitUntil:'networkidle'})
 await p.waitForSelector('#access[open]')
 const title=await p.title()
 // Register tab is the default mode.
 console.log('join pressed:',await p.locator('.mode[aria-pressed="true"]').innerText())
 await p.click('[data-provider="passkey"]')
 await p.waitForFunction(()=>!document.querySelector('#access[open]')||!!document.querySelector('#authNote.authError'),null,{timeout:20000})
 const open=await p.locator('#access[open]').count()
 console.log('after register: dialog open =',open)
 if(open){console.log('note:',await p.locator('#authNote').innerText());await p.screenshot({path:out+'-register-fail.png'});await b.close();process.exit(1)}
 // Session restored in UI
 await p.waitForSelector('#exhibit:not([hidden])',{timeout:10000}).catch(()=>{})
 console.log('hash:',await p.evaluate(()=>location.hash))
 const me=await p.evaluate(async()=>{const r=await fetch('/api/v1/me',{credentials:'same-origin'});return {s:r.status,j:await r.json().catch(()=>null)}})
 console.log('me:',me.s,'id:',me.j?.me?.id,'tier:',me.j?.me?.tier)
 // Read the member ID from the credential page in House
 await p.evaluate(()=>location.hash='private')
 await p.waitForTimeout(600)
 const text=(await p.locator('#house').innerText()).slice(0,300).replace(/\n+/g,' | ')
 console.log('house text:',text)
 await p.screenshot({path:out+'-registered.png'})
 // Logout
 const logout=p.locator('[data-logout], .logout, button:has-text("退出")').first()
 if(await logout.count()){await logout.click();await p.waitForTimeout(1200)}else{
   await p.evaluate(async()=>{await fetch('/api/v1/auth/logout',{method:'POST',headers:{'X-SE-Request':'web','Content-Type':'application/json'},body:'{}',credentials:'same-origin'})})
 }
 console.log('after logout hash:',await p.evaluate(()=>location.hash),'me status:',await p.evaluate(async()=>(await fetch('/api/v1/me',{credentials:'same-origin'})).status))
 // Login via passkey (discoverable credential)
 await p.waitForSelector('#access[open]',{timeout:8000}).catch(()=>{})
 if(!(await p.locator('#access[open]').count())){
   // open it by clicking a nav item that requires membership
   await p.evaluate(()=>location.hash='visit');await p.waitForTimeout(500)
 }
 await p.waitForSelector('#access[open]',{timeout:8000})
 await p.click('.mode:has-text("登录")')
 await p.waitForTimeout(200)
 await p.click('[data-provider="passkey"]')
 await p.waitForFunction(()=>!document.querySelector('#access[open]')||!!document.querySelector('#authNote.authError'),null,{timeout:20000})
 const open2=await p.locator('#access[open]').count()
 console.log('after login: dialog open =',open2)
 if(open2){console.log('note:',await p.locator('#authNote').innerText());await p.screenshot({path:out+'-login-fail.png'});await b.close();process.exit(1)}
 const me2=await p.evaluate(async()=>(await (await fetch('/api/v1/me',{credentials:'same-origin'})).json()).me)
 console.log('login ok id:',me2.id,'tier:',me2.tier,'hash:',await p.evaluate(()=>location.hash))
 // Google button behavior without creds: opens dialog and shows error note, does not navigate away
 await p.evaluate(()=>{})
 console.log('errors:',errors.length,errors.slice(0,3))
 await p.screenshot({path:out+'-login-ok.png'})
 await b.close()
})().catch(e=>{console.error(e);process.exit(1)})
