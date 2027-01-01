import {createElement as h} from 'react';
let House,Exhibit;
import {createElement} from 'react';
import {createRoot} from 'react-dom/client';
import {flushSync} from 'react-dom';
import {AccessPanel} from './AccessPanel.jsx';
import './styles.css';
import './gallery.css';
import './access.css';
import './v14.css';
import './v18/base.css';
import './v18/exhibition.css';
import './v18/navigation.css';
import './v18/partner-mobile.css';
import {Header,Film,Field,Material,Capsule} from './v18/Exhibition.jsx';
import {Booking,stageFor,safeStep} from './v18/Booking.jsx';
import {JournalSection} from './v18/JournalReader.jsx';
import {Partners} from './v18/Partners.jsx';
import {api, describeError} from './api.js'
import {previewAuth,signInWith,authMessage,hasPreview,endSession,currentMember,failure} from './auth.js'
function Pod18({t,n}){return h('div',{className:'frame',key:n,'data-picture':n},h('img',{src:'/api/v1/media/canopies',alt:t(['全景舱口','宽幅舱口','环形舱口','舱内视图'],['Panoramic','Wide','Circular','Interior'])[n]}))}
function Exhibit18(d){
 if(['contact','atelier','visit','review','letter','terms','commission'].includes(d.page))return h(Booking,{...d,siteContent:d.content,session:d.session,canopy:d.canopy,places:Array.isArray(d.hospitals)?d.hospitals:[],groups:Array.isArray(scopeGroups)&&scopeGroups.length?scopeGroups.map(row=>Array.isArray(row)?row.map(c=>c&&typeof c==='object'?(c.zh||c.en||''):c):[]):[['标定范围','Calibration scope','检查示例','Examples']],actionError:d.actionError,dismissActionError:d.dismissActionError,onSaveBooking})
 if(['partners'].includes(d.page))return h(Partners,{...d})
 if(['journal','papers'].includes(d.page))return h(JournalSection,{...d,papers:frontiers})
 if(d.page==='capsule')return h(Capsule,{...d,Pod:Pod18})
 if(d.page==='neurasilk')return h(Material,{...d,image:d.textile,rows:(d.content?.product?.textile?.rows||[]).map(r=>({...r,title:[r.title.zh,r.title.en],note:[r.note.zh,r.note.en]}))})
 if(d.page==='membrane'||d.page==='home')return h(Field,{...d,Pod:Pod18})
 return null
}
const $=s=>document.querySelector(s),every=s=>Array.from(document.querySelectorAll(s));
let en=true, canopy=0, inner=false;
const t=(zh,eng)=>en?eng:zh;
const coat=()=>t('NeuraSilk','NeuraSilk');
const visibleMotion=()=>!window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const mainProduct=$('#product'),exhibit=$('#exhibit');
const publicRoot=createRoot($('#manifesto')),navRoot=createRoot($('#navroot')),stageRoot=createRoot(exhibit);
function applyLanguage(){
 document.documentElement.lang=en?'en':'zh-CN'
 document.documentElement.setAttribute('data-lang',en?'en':'zh-CN')
 try{localStorage.setItem('se-lang',en?'en':'zh-CN')}catch{}
}
const pageRoute=()=>{const id=location.hash.slice(1);return ({'':'home',calibration:'commission',baseline:'commission',deposit:'commission',assessment:'visit',opening:'home',about:'home',interface:'membrane',cocoon:'membrane',product:'membrane',textile:'neurasilk',members:'private',press:'journal',research:'papers'})[id]||id};
const allowed=['contact','atelier','review','letter','terms','visit','home','membrane','capsule','neurasilk','commission','journal','papers','partners','private','circle','atlas'];
function props(){
 return {t,en,brand,seal,contactSeal:pageRoute()==='contact'?seal(0,true):null,logged,session,owner:isOwner(),page:pageRoute(),go:goRoute,
 content:siteContent,calibration:session?.calibration||null,hospitals,order:currentOrder,deposit:depositInfo,bank:bankInfo,busy,actionError:actionError?describeError(t,actionError):"",
 frontiers:frontiers,groups:scopeGroups,requestState:requestState,onSaveBooking,rates:exchangeRates,onRefreshRates:refreshRates,
 dismissActionError:()=>{actionError=null;paint()},
 openStory:newsId=>{history.pushState({plateId:newsId},'','#journal');renderEdition(true)},
 onCreateOrder,onTransfer,onRefresh,onSavePreferences,onClearPreferences,
 login:()=>openAccess(),logout:signOut,
 language:()=>{en=!en;applyLanguage();paint();if(dialog.open)drawLogin()},
 canopy,setCanopy:n=>{if(!session)return;canopy=n;session.canopy=n;paint()},confirmDeposit,
 visor:'/api/v1/media/visor',textile:'/api/v1/media/neurasilk'};
}
function paint(){
 const d=props();
 document.title=TAB_TITLE;
 flushSync(()=>{
  navRoot.render(createElement(Header,{...d,brand:brand}));
  houseRoot.render(current&&logged?createElement(House,{...d,key:current}):null);
  publicRoot.render(!mainProduct.hidden?createElement(Film,{...d,brand:brand}):null);
  stageRoot.render(!exhibit.hidden&&logged&&Exhibit?createElement(Exhibit,{...d,key:['contact','atelier','visit','review','letter','terms','commission'].includes(d.page)?'booking':d.page}):null);
 });
}
const flow=['home','membrane','capsule','neurasilk','commission']
let smoothNext=false
if('scrollRestoration' in history)history.scrollRestoration='manual'
function renderEdition(focus){
 actionError=null
 let view=pageRoute();
 const smooth=smoothNext&&!mainProduct.hidden&&visibleMotion()
 smoothNext=false
 if(dialog.open)closeAccess();
 
 if(view==='deposit'&&isOwner()&&history.state?.settling){history.replaceState(null,'','#visit');view='visit'}
 if(!logged&&view!=='home'){
  history.replaceState(null,'','#home');renderEdition(false);openAccess({next:view});return;
 }
 if(!allowed.includes(view)){history.replaceState(null,'','#home');view='home'}
 if(!logged&&view!=='home'){
  history.replaceState(null,'','#home');renderEdition(false);openAccess({next:view});return;
 }
 if(!isOwner()&&['circle','atlas'].includes(view)){
  history.replaceState(null,'','#private');renderEdition(false);return;
 }
 current=['private','circle','atlas'].includes(view)?view:'';
 house.hidden=!current;
 
 document.body.classList.toggle('inhouse',!!current);
 mainProduct.hidden=!!current||!flow.includes(view)&&view!=='membrane'
 exhibit.hidden=!!current||!logged
 document.documentElement.dataset.view=view
 if(mainProduct.hidden)$('#motion').pause();else if(visibleMotion()&&$('#motion').src)$('#motion').play().catch(()=>{});
 
 paint()
 const dest=!mainProduct.hidden&&view!=='home'?document.querySelector('[data-location="'+view+'"]')||(view==='membrane'?document.querySelector('#field18'):null):null
 const saved=history.state?.productY
 const top=!mainProduct.hidden&&Number.isFinite(saved)?saved:dest?dest.getBoundingClientRect().top+scrollY-($('.mast18')||document.body).offsetHeight:0
 window.scrollTo({top,behavior:smooth?'smooth':'instant'})
 updateScroll()
}
function updateScroll(){
 const y=window.scrollY
 const dom=document.documentElement
 dom.classList.toggle('solidNav',mainProduct.hidden||y>32)
 const heroHeight=mainProduct.hidden?0:mainProduct.offsetHeight
 const heroVisible=heroHeight>y
 const player=$('#motion')
 if(!heroVisible&&!player.paused)player.pause()
 dom.classList.toggle('heroOut',!heroVisible)
 if(heroVisible&&visibleMotion())mainProduct.style.setProperty('--lag',Math.round(y*.26)+'px')
 if(logged&&!mainProduct.hidden&&$('[data-location=commission]')){
   const atMap=$('[data-location=commission]').getBoundingClientRect().top<innerHeight*.55
   dom.dataset.focus=atMap?'commission':y>heroHeight-innerHeight*.5?'neurasilk':'home'
 }else delete dom.dataset.focus
}
let scrollTick=0
const queueScroll=()=>{if(!scrollTick)scrollTick=requestAnimationFrame(()=>{scrollTick=0;updateScroll()})}
window.addEventListener('scroll',queueScroll,{passive:true})
window.addEventListener('resize',queueScroll)
window.addEventListener('hashchange',()=>renderEdition(true));

const TAB_TITLE='SecondEvolution · 第二次进化'
const brand='<img src="/img/se-logo.png" alt="" aria-hidden="true"><span class="seword"><b>第二次进化</b><span>SecondEvolution</span></span>'
const mark='<svg xmlns="http://www.w3.org/2000/svg" viewBox="-90 -198 180 396" aria-hidden="true"><path fill="none" stroke="currentColor" stroke-linecap="round" stroke-width="23.5" d="M-9.5 -181 C-4 -170.3 -.9 -159.4 -.9 -146.5 C-.9 -87.6 -72.5 -52 -72.5 12 C-72.5 39.5 -58.3 61.8 -36.1 79 M9.5 181 C4 170.3 .9 159.4 .9 146.5 C.9 87.6 72.5 52 72.5 -12 C72.5 -39.5 58.3 -61.8 36.1 -79"/><circle r="23.5" fill="currentColor"/></svg>'
const house=$('#house'),dr=$('#drawer');

const houseRoot=createRoot(house);
let current='',logged=false;
async function setMember(user,signal){
 const bits=await import('./Members.jsx')
 if(signal?.aborted)throw new Error('canceled')
 House=bits.House;Exhibit=Exhibit18

 session=user
 session.profile??={}
 session.order??=previewAuth?'NS-'+crypto.getRandomValues(new Uint32Array(2)).join('').slice(0,12):''
 session.scopeSeen=false
 canopy=session.canopy
}
function seal(n=0,full=false){
 const metal=['#eace9d','#b9cbd2','#dcc7be','#d6b584','#b6c5b3','#e5dacf'][n%6];
 let line='';
 for(let k=0;k<(full?153:49);k++){
 const f=k/(full?153:49),angle=f*360;
 line+='<ellipse rx="'+(184+14*Math.cos(f*Math.PI*6))+'" ry="'+(106+Math.sin(f*Math.PI*(n%3+2)*2)*19)+'" transform="rotate('+angle+') translate('+(19+n*2)+' 0)" opacity="'+(.34+.27*Math.cos(4*Math.PI*f))+'"/>'
 }
 return '<svg viewBox="-265 -265 530 530" aria-hidden="true" class="engrave" style="color:'+metal+'"><g stroke="currentColor" stroke-width="'+(full?.62:3)+'" fill="none">'+line+'<circle r="72" opacity=".5"/><circle r="228" opacity=".35"/><circle r="235" opacity=".62" stroke-dasharray="1 5.15" stroke-width="4"/>'+(full?'<circle r="250" opacity=".5"/><circle r="246" opacity=".2"/>':'')+'</g>'+mark.replace('<svg ','<svg x="-22" y="-49" width="44" height="98" ')+'</svg>'
}
const dialog=$('#access'),mountNode=$('#account-root')
let session=null, continuation=null, formMode='login',activeAuth=null,method='',feedback='',nameInput='',contactInput=''
let siteContent=null,hospitals=[],currentOrder=null,depositInfo=null,bankInfo=null,busy=false,actionError=null,frontiers=[],scopeGroups=[],requestState={},exchangeRates=null
const isOwner=()=>session?.tier==='bespoke';
const level=()=>isOwner()?t('定制会员','Bespoke member'):t('注册会员','Registered member');
function normalizeMember(me){
 const id=String(me?.id||'').toUpperCase()
 const credential=String(me?.memberNo||'').replace(/[ ·]/g,'')
 const displayName=(!me?.displayName||/^SE · [A-F0-9]{8}$/i.test(me.displayName))?
   (credential?'SE · '+credential.slice(0,8):'SecondEvolution'):me.displayName
 return {id,tier:me?.tier,displayName,memberNo:me?.memberNo||'',
  contact:me?.visitContact||null,profile:me?.profile&&typeof me.profile==='object'?me.profile:{},
  canopy:Number.isInteger(me?.canopy)?me.canopy:0,calibration:me?.calibration||null,capabilities:me?.capabilities||{},booking:me?.booking||null}
}
function applyProfile(me){
 if(!me)return
 const prev=session||{}
 const next=normalizeMember(me)
 next.method=prev.method||'SecondEvolution ID'
 next.order=depositInfo?.invoice||''
 // Private answers live only in this page and never enter the API payload.
 if(prev.id===next.id&&prev.contact&&next.contact){
  for(const k of ['evolutionSince','evolutionMoment','evolutionGoal']){
   if(prev.contact[k]!=null)next.contact[k]=prev.contact[k]
  }
 }
 for(const k of ['scopeSeen','shareAnswers','reviewing'])if(k in prev)next[k]=prev[k]
 session=next
 requestState={...JSON.parse(JSON.stringify(next.booking||{})),contact:next.contact,scopeSeen:!!next.booking?.scopeSeen}
 canopy=Number.isInteger(next.canopy)?next.canopy:0
 session.booking={...JSON.parse(JSON.stringify(session.booking||{})),...requestState}
}
function restoreOrder(orders){
 const list=orders?.orders||[]
 currentOrder=list.find(x=>x.status==='placed')||list.find(x=>x.status==='confirmed')||null
 depositInfo=currentOrder?.deposit||null
 session.order=depositInfo?.invoice||''
 if(Number.isInteger(currentOrder?.canopy))canopy=session.canopy=currentOrder.canopy
}
async function fetchProtected(signal){
 const [c,h,me,orders,rates]=await Promise.all([api('/content'),api('/calibration/hospitals'),api('/me'),api('/orders'),api('/rates').catch(()=>null)])
 if(signal?.aborted)throw new Error('canceled')
  if(!c.content?.product?.priceUSD||!Array.isArray(h.hospitals)||!me.me?.id||!Array.isArray(orders.orders))throw new Error('unavailable')
 siteContent=c.content
 const p=c.content.product
 exchangeRates=rates||{priceUSD:p.priceUSD,priceCNY:p.priceCNY,priceBTC:p.priceBTC,usdCny:p.usdCny,btcUsd:p.btcUsd,updatedAt:p.rateUpdatedAt,stale:!!p.rateStale}
 frontiers=c.content?.frontiers||[]
 scopeGroups=(c.content?.product?.calibration?.scope||[]).map(x=>[x.group,x.systems,x.example])
 hospitals=h.hospitals||[]
 bankInfo=me.bank||null
 applyProfile(me.me)
 requestState={...JSON.parse(JSON.stringify(session.booking||{})),contact:session.contact,scopeSeen:!!session.booking?.scopeSeen}
 restoreOrder(orders)
 if(isOwner()){
  const [ds,ev,mem,inv,res]=await Promise.all([api('/destinations'),api('/events'),api('/members'),api('/invitations'),api('/reservations')])
  if(signal?.aborted)throw new Error("canceled")
  session.destinations=(ds.destinations||[]).map((x,i)=>({...x,zh:x.name?.zh||'',en:x.name?.en||'',zone:x.timezone,lon:x.lng,lat:x.lat}))
  session.events=ev.events||[]
  session.members=mem.members||[]
  session.invitations=inv.invitations||[]
  session.reservation=res.reservation||null
  session.rsvps=res.rsvps||[]
 }
}
async function refreshRates(){
 try{
  const r=await api('/rates')
  exchangeRates=r
  if(siteContent?.product){
   siteContent.product.priceUSD=r.priceUSD
   siteContent.product.priceCNY=r.priceCNY
   siteContent.product.priceBTC=r.priceBTC
   siteContent.product.usdCny=r.usdCny
   siteContent.product.btcUsd=r.btcUsd
   siteContent.product.rateUpdatedAt=r.updatedAt
   siteContent.product.rateStale=!!r.stale
  }
  paint()
  return r
 }catch{return null}
}
async function onCreateOrder(){
 if(!logged||busy||isOwner())return false
 const selected=canopy
 actionError=null;busy=true;paint()
 try{
  const existing=currentOrder
  if(!existing){
   const key=crypto.randomUUID?crypto.randomUUID():String(Date.now())+'-'+Math.random().toString(36).slice(2)
   const data=await api('/orders','POST',{canopy:selected},{'Idempotency-Key':key})
   applyWallet(data)
   if(data.me)applyProfile(data.me)
  }else if(existing.canopy!==selected){
   await api('/orders/'+existing.id,'PATCH',{canopy:selected})
  }
  // Verify the persisted configuration and the payment reference before showing bank details.
  const list=(await api('/orders')).orders
  const saved=list?.find(o=>o.id===currentOrder?.id)
  if(!saved||saved.status!=='placed'||saved.canopy!==selected||!saved.deposit?.invoice||
    saved.deposit.depositCNY!==saved.depositCNY||saved.totalCNY!==saved.unitCNY){
   throw Object.assign(new Error('Order not verified'),{code:'order_unverified'})
  }
  restoreOrder({orders:[saved]})
  return true
 }catch(e){
  canopy=session.canopy=selected
  actionError=e;return false
 }finally{busy=false;paint()}
}
function applyWallet(data){
 if(data.bank!==undefined)bankInfo=data.bank
 if(data.deposit!==undefined)depositInfo=data.deposit
 if(data.order)currentOrder=data.order
 if(session&&currentOrder?.id){
  session.order=depositInfo?.invoice||''
  if(Number.isInteger(currentOrder.canopy))canopy=session.canopy=currentOrder.canopy
 }
}
async function onTransfer(){
 if(!logged||busy||!currentOrder?.id)return
 actionError=null;busy=true;paint()
 try{applyWallet(await api('/orders/'+currentOrder.id+'/transfer','POST',{}))}
 catch(e){actionError=e}
 finally{busy=false;paint()}
}
async function onRefresh(){
 if(busy)return
 actionError=null;busy=true;paint()
 try{
  const [me,orders]=await Promise.all([api('/me'),api('/orders')])
  bankInfo=me.bank||null;applyProfile(me.me)
  restoreOrder(orders)
  if(session?.tier==='bespoke'){
   await fetchProtected()
   if(pageRoute()==='deposit'){goRoute('visit');return}
  }
 }catch(e){actionError=e}
 finally{busy=false;paint()}
}
async function onSavePreferences(place,month){
 if(!session?.calibration?.id||busy)return false
 actionError=null;busy=true;paint()
 try{
  const data=await api('/me/calibration/'+session.calibration.id+'/preferences','PATCH',{place:place||'',month:month||'any',version:session.calibration.version})
  session={...session,calibration:data.calibration}
  paint();return true
 }catch(e){actionError=e;return false}
 finally{busy=false;paint()}
}
async function onClearPreferences(){
 if(!session?.calibration?.id||busy)return false
 actionError=null;busy=true;paint()
 try{
  const data=await api('/me/calibration/'+session.calibration.id+'/preferences','PATCH',{place:'',month:'any',version:session.calibration.version})
  session={...session,calibration:data.calibration}
  paint();return true
 }catch(e){actionError=e;return false}
 finally{busy=false;paint()}
}
async function onSaveBooking(patch){
 if(!logged)return false
 actionError=null;busy=true;paint()
 try{
  const data=await api('/me/booking','PUT',patch)
  requestState={...requestState,...(data.booking||{}),contact:session.contact}
  session.booking=requestState
  return true
 }catch(e){actionError=e;return false}
 finally{busy=false;paint()}
}
function goRoute(where){
 if(where==='papers'&&!mainProduct.hidden)history.replaceState({...history.state,productY:scrollY},'')

 smoothNext=logged&&flow.includes(where)
 const target=where==='commission'?'calibration':where
 if(location.hash==='#'+target){history.replaceState(null,'');renderEdition(true)}else location.hash=target;
}
function closeAccess(){
 activeAuth?.abort()
 activeAuth=null
 dialog.close();continuation=null;document.body.classList.remove('accessing')
 method='';feedback='';nameInput='';contactInput=''
 if(!logged){session=null;siteContent=null;hospitals=[];currentOrder=null;depositInfo=null;bankInfo=null}
 clearView();if(!logged)$('#intro-title')?.focus({preventScroll:true})
}
function openAccess(to={},mode='join',reason=''){
 continuation=to;formMode=mode;feedback=reason;method=''
 document.body.classList.add('accessing')
 drawLogin()
 if(!dialog.open)dialog.showModal()
 $('#accessTitle').focus({preventScroll:true})
 dialog.scrollTop=0
}
dialog.addEventListener('cancel',e=>{e.preventDefault();closeAccess()})
dialog.addEventListener('click',e=>{if(e.target===dialog){const r=dialog.getBoundingClientRect();if(e.clientX<r.left||e.clientX>r.right||e.clientY<r.top||e.clientY>r.bottom)closeAccess()}})
function useMode(mode){
 if(activeAuth)return
 formMode=mode;feedback='';drawLogin()
}
async function authenticate(provider){
 if(activeAuth||!dialog.open)return
 const controller=activeAuth=new AbortController()
 const to=continuation?.next||'home'
 const timeout=setTimeout(()=>controller.abort(),125000)
 let authenticated=false
 method=provider;feedback='';drawLogin()
 try{
  const user=await signInWith(provider,formMode==='join',to,en?'en':'zh-CN',controller.signal)
  if(controller!==activeAuth||!dialog.open)return
  if(!user)return
  authenticated=true
  await setMember(user,controller.signal)
  session.method=provider
  await fetchProtected(controller.signal)
  if(controller!==activeAuth||!dialog.open||controller.signal.aborted)return
  logged=true
  closeAccess()
  goRoute(to==='home'?'membrane':to)
 }catch(e){
if(activeAuth===controller)feedback=authenticated?'restore':failure(e)
 }finally{
  clearTimeout(timeout)
  if(activeAuth===controller){activeAuth=null;method='';drawLogin()}
 }
}
let ending=false
async function signOut(){
 if(ending)return
 ending=true
 try{
  await endSession(AbortSignal.timeout(10000))
  logged=false;session=null;canopy=0;siteContent=null;hospitals=[];currentOrder=null;depositInfo=null;bankInfo=null;if(!previewAuth){location.replace(location.pathname+'#home');location.reload();return}goRoute('home')
 }catch{/* sign-out failure keeps the current page */
  const notice=$('.hems small')
  if(notice){notice.setAttribute('role','alert');notice.textContent=authMessage('logout',t)}
 }finally{ending=false}
}
function drawLogin(){
 const subject=continuation?.next?t('此内容仅向会员开放','Members only'):''
 renderLogin({join:formMode==='join',subject,lang:en?'中文':'EN',working:method,
   changeLanguage:()=>{en=!en;applyLanguage();paint();drawLogin()},
   retry:feedback==='restore'?()=>{
    const target=continuation?.next||pageRoute()
    history.replaceState(null,'','#'+(allowed.includes(target)?target:'home'))
    location.reload()
   }:null,
   preview:previewAuth,error:feedback?authMessage(feedback,t):'',
   authenticate,closeAccess,useMode,art:brand,t})
}
async function startMembership(){
 let reason=''
 if(!previewAuth){
  const url=new URL(location.href)
  // English is the international default. An explicit ?lang=zh-CN switch,
  // or a previously saved Chinese preference, overrides it. Browser locale
  // never auto-translates the page.
  const urlLang=url.searchParams.get('lang')
  if(urlLang==='zh-CN'||urlLang==='zh')en=false
  else if(urlLang==='en')en=true
  else{try{en=localStorage.getItem('se-lang')!=='zh-CN'}catch{en=true}}
  if(url.searchParams.has('lang')){
   url.searchParams.delete('lang')
   history.replaceState(null,'',url.pathname+url.search+url.hash)
  }
  if(url.searchParams.has('auth_error')){
   reason=url.searchParams.get('auth_error')==='cancel'?'canceled':'failed'
   url.searchParams.delete('auth_error')
   history.replaceState(null,'',url.pathname+url.search+url.hash)
  }
  try{
   const user=await currentMember(AbortSignal.timeout(8000))
   if(user){
    await setMember(user);session.method='SecondEvolution ID'
    await fetchProtected();logged=true
   }
  }catch(e){
   session=null;logged=false;reason='restore'
  }
 }
 applyLanguage()
 renderEdition(false)
 if(!logged&&!dialog.open)openAccess({},undefined,reason)
 else if(reason&&dialog.open){feedback=reason;drawLogin()}
}

// In-memory demo only. Production grants access after the Go service verifies settlement.
function confirmDeposit(){/* Settlement is server-verified; never simulated. */}
const accessRoot=createRoot(mountNode);
function renderLogin(props){flushSync(()=>accessRoot.render(createElement(AccessPanel,props)))}
function clearView(){flushSync(()=>accessRoot.render(null))}
startMembership()


;

(()=>{
 const bg=$('#motion'),hero=$('#opening'),narrow=matchMedia('(max-width:760px) and (min-height:541px)');
 let movieURL,hasFallback=false;
 const data=id=>document.getElementById(id);
 function source(id,type){
   if(!data(id))return id==='original-reel'?'/film.mp4':'/film.webm';

   const encoded=data(id).textContent.trim(), parts=[];
   for(let i=0;i<encoded.length;i+=131072){
     const s=atob(encoded.slice(i,i+131072)), piece=new Uint8Array(s.length);
     for(let j=0;j<s.length;j++)piece[j]=s.charCodeAt(j);
     parts.push(piece);
   }
   return URL.createObjectURL(new Blob(parts,{type}))
 }
 
 function attach(alternative){
   hasFallback=alternative;
   const previous=movieURL;
   movieURL=alternative?source('alternate-reel','video/webm'):source('original-reel','video/mp4');
   bg.src=movieURL;
   if(previous)URL.revokeObjectURL(previous);
 }
 function playHero(){
   if(document.hidden||mainProduct.hidden||bg.hidden||mainProduct.getBoundingClientRect().bottom<=0)return;
   if(visibleMotion()&&bg.paused)bg.play().catch(()=>{});
 }
 function focusShot(){
   const time=bg.currentTime;
   const pos=narrow.matches?(time<3.65?61:time<6?50:time<7.35?62:time<9?74:67):42
   const framing=pos.toFixed(1)+'% 39%';
   if(bg.dataset.framing!==framing){bg.dataset.framing=framing;bg.style.objectPosition=framing}
 }
 function clock(){
   
   focusShot()
 }
 bg.muted=true;
 const backdrop=bg.parentElement;
 backdrop.style.backgroundImage='url("'+bg.poster+'")';
 bg.addEventListener('playing',()=>{backdrop.classList.add('started');backdrop.style.backgroundImage='none'}, {once:true});
 bg.addEventListener('timeupdate',clock);
 if(bg.requestVideoFrameCallback){
   const step=()=>{clock();bg.requestVideoFrameCallback(step)};
   bg.requestVideoFrameCallback(step)
 }else{
   let raf;
   function update(){clock();if(!bg.paused)raf=requestAnimationFrame(update)}
   bg.addEventListener('playing',()=>{cancelAnimationFrame(raf);update()})
 }
 addEventListener('resize',focusShot);

 document.addEventListener('visibilitychange',playHero);
 window.addEventListener('pageshow',playHero);
 window.addEventListener('hashchange',playHero);
 document.addEventListener('pointerdown',playHero,{passive:true});
 document.addEventListener('keydown',playHero);
 if('IntersectionObserver' in window){
   const io=new IntersectionObserver(entries=>{if(entries.some(entry=>entry.isIntersecting))playHero()});
   io.observe(hero)
 }
 bg.onerror=()=>{
   if(!hasFallback){attach(true);playHero()}
   else{backdrop.style.backgroundImage='none';bg.hidden=true;$('#still').hidden=false}
 };
 focusShot();
 const media=matchMedia('(prefers-reduced-motion:reduce)')
 media.addEventListener('change',()=>{if(media.matches){bg.pause();bg.hidden=true;$('#still').hidden=false}else{bg.hidden=false;$('#still').hidden=true;if(!bg.src)attach(!bg.canPlayType('video/mp4'));playHero()}})
 if(media.matches){bg.hidden=true;$('#still').hidden=false;return}
 attach(!bg.canPlayType('video/mp4; codecs="avc1.64001F"') && !!bg.canPlayType('video/webm; codecs="vp9"'));
 playHero()
})();
