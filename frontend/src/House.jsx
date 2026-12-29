import React,{useState,useRef,useLayoutEffect} from 'react'
import {Globe} from './Globe.jsx'
import {api} from './api.js'
import './house.css'

const mapCities=[['上海','Shanghai','Asia/Shanghai',121.47,31.23],['东京','Tokyo','Asia/Tokyo',139.69,35.68],['日内瓦','Geneva','Europe/Zurich',6.14,46.2],['纽约','New York','America/New_York',-74,40.71]].map(([zh,en,zone,lon,lat],id)=>({id,zh,en,zone,lon,lat}))
const arr=['evolutionSince','evolutionMoment','evolutionGoal']
const questions=t=>t(['您从何时开始渴望进化？','当时发生了什么？','在您最熟悉的领域，还有什么是您想做到、却尚未做到的？'],['When did you first feel the desire to evolve?','What happened at the time?','In the field you know best, what have you yet to achieve?'])
const windows=['10:00','14:30','18:00']
function local(ts,zone,format){
 const obj=Object.fromEntries(new Intl.DateTimeFormat('en-GB',{timeZone:zone,day:'2-digit',month:'2-digit',year:'numeric',hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).formatToParts(new Date(ts)).map(k=>[k.type,k.value]))
 return format==='date'?obj.year+'-'+obj.month+'-'+obj.day:obj.hour+':'+obj.minute
}
function instant(d,z,h){
 const ref=Date.parse(d+'T'+h+':00Z');let ts=ref
 for(let i=0;i<3;i++){const wall=Date.parse(local(ts,z,'date')+'T'+local(ts,z)+':00Z');ts+=ref-wall}
 return ts
}
function period(ts,z){
 const to=ts+5400000,day=local(ts,z,'date')
 return day+'　'+local(ts,z)+' – '+(local(to,z,'date')===day?'':local(to,z,'date')+' ')+local(to,z)
}
function Pane({title,t,close,children}){
 const ref=useRef()
 useLayoutEffect(()=>{const x=ref.current;const prev=document.activeElement;x.showModal();document.body.classList.add('withPane');return()=>{x.close();document.body.classList.remove('withPane');prev?.focus({preventScroll:true})}},[])
 useLayoutEffect(()=>{ref.current.scrollTop=0;ref.current.querySelector('h2').focus({preventScroll:true})},[title])
 return <dialog className="pane14" aria-labelledby="paneName" ref={ref} onCancel={e=>{e.preventDefault();close()}} onClick={e=>{if(e.clientX<ref.current.getBoundingClientRect().left)close()}}>
 <div className="paneBar"><strong>SecondEvolution</strong><button onClick={close} aria-label={t('关闭','Close')}>×</button></div>
 <h2 tabIndex="-1" id="paneName">{title}</h2>{children}</dialog>
}
function Row({title,value,click,id}){return <button className="item14" onClick={click} data-act={id}><span>{title}{value&&<small>{value}</small>}</span><i>↗</i></button>}
function Act({children,click,id,disabled}){return <button className="primary14" disabled={disabled} data-act={id} onClick={click}>{children}　→</button>}
function Text({label,value,onChange,max=60,area=false}){const Tag=area?'textarea':'input';return <label className="entry14">{label}<Tag maxLength={max} value={value||''} onChange={e=>onChange(e.target.value)}/></label>}
function Choices({options,choice,onChange}){return <div className="choices14">{options.map((v,i)=><button key={i} aria-pressed={i===choice} onClick={()=>onChange(i)}>{v}</button>)}</div>}
function Pair({label,children}){return <div className="pair14"><small>{label}</small><div>{children}</div></div>}
function Shell({n,content}){return <div className="frame" data-picture={n}><img src={(content?.product?.images?.canopies)||''} alt="NeuraSilk"/></div>}
function Atlas({t,en,m,open,go,session,update}){
 const [city,setCity]=useState(m.res?.i??0),[slot,setSlot]=useState(0),[offset,pick]=useState(0)
 const stations=(session.destinations||[]).map(x=>({id:x.id,zh:x.name.zh,en:x.name.en,zone:x.timezone,lon:x.lng,lat:x.lat}))
 const list=stations.length?stations:mapCities
 const c=list[city]||mapCities[0],zone=session.contact?.timeZone||'UTC'
 const dates=[2,3,4,5,6,7].map(x=>local(Date.now()+x*86400000,c.zone||'UTC','date'))
 const ts=instant(dates[offset],c.zone||'UTC',windows[slot])
 const when=r=>t(list[r.i].zh,list[r.i].en)+' · '+period(r.ts,list[r.i].zone)
 return <div className="area14 atlas14"><div className="globe14"><Globe focus={c} locations={list}/></div>
 <div className="station14"><button className="back14" onClick={()=>go('private')}>←　{t('会员档案','Membership')}</button>
 <div className="overline">{t('全维神经生命舱','Omnidimensional Neural Life Capsule')}　 /　 {t('规划中','Planned')}</div>
 <h1>{t('全球舱站','Locations')}</h1><p>{t('以下均为规划场景。预约以场地确认为准。','Planned locations. Bookings are confirmed by the venue.')}</p>
 {m.res&&<><Pair label={t('已选时段','Simulation')}>{when(m.res)}</Pair><button className="under14" onClick={cancelSession}>{t('取消本次入舱','Cancel session')}</button></>}
 <Choices choice={city} options={list.map(a=>t(a.zh,a.en))} onChange={setCity}/>
 <details><summary>{t('场所与服务范围','Location and services')}</summary><p>{t('拟提供独立更衣空间与一次 90 分钟入舱时段。地址、接待方、配置兼容性、费用与取消期限均待确认。','A private changing space and a 90-minute slot are proposed. Address, operator, equipment compatibility, fees and cancellation window are pending.')}</p></details>
 <label className="entry14">{t('当地日期','Local date')}<select value={offset} onChange={e=>pick(+e.target.value)}>{dates.map((x,i)=><option key={x} value={i}>{x}</option>)}</select></label>
 <Choices options={windows} choice={slot} onChange={setSlot}/>
 <Pair label={c.zone}>{period(ts,c.zone)}</Pair>{zone!==c.zone&&<Pair label={zone}>{period(ts,zone)}</Pair>}
 <Act id="checkSlot" disabled={m.res?.ts===ts&&m.res?.i===city} click={()=>open('slot',{ts,i:city,zone,city})}>
{m.res?t('确认改期','Confirm change'):t('核对入舱安排','Review session')}</Act>
 </div></div>
}
function Directory({t,en,go,m,open,people,seal}){
 const [tab,set]=useState(0)
 return <div className="area14 directory14"><button className="back14" onClick={()=>go('private')}>←　{t('会员档案','Membership')}</button>
 <div className="overline">SecondEvolution　 /　 Members</div><h1>{t('会员名录','Member directory')}</h1>
 <p>{t('仅收录同意展示名片的定制会员。','Only members who opt in are listed.')}</p>
 <Choices options={t(['名录','收到的邀请','我发出的邀请'],['Directory','Received','Sent'])} choice={tab} onChange={set}/>
 {!tab&&m.card?.scope===1&&<Row title={m.card.name} value={t('我的名片','My profile')} click={()=>open('privacy',m.card)}/>}
 {tab===1&&false?<Row title="Claire Laurent" value={m.declined?t('已谢绝','Declined'):t('会员邀约','Member invitation')} click={()=>open('received')}/>:<p>{t('目前没有邀请。您可在名片设置中允许邀约。','No invitations. Invitations can be enabled in your profile.')}</p>}
 {tab===2&&!Object.keys(m.inv||{}).length&&<p>{t('尚未发出邀请。','No invitations sent.')}</p>}
 {tab!==1&&people.map(([name,city,field],i)=>tab===2&&!m.inv?.[i]?null:<button className="who14" key={i} onClick={()=>open('person',{i})}>
 <span dangerouslySetInnerHTML={{__html:seal(i+1)}}/><span>{name}<small>{city}　·　{field}</small></span><em>{m.inv?.[i]?t('已发送','Sent'):''}　↗</em></button>)}
 </div>
}
export function House(d){
 const {t,session:ses,owner,go,page,logout,seal,en}=d
 const session=ses
 const s=ses
 const m=s.profile
 const [panel,setPanel]=useState(''),[a,setDraft]=useState({}),[,tick]=useState(0)
 const open=(x,obj={})=>{setDraft({...obj});setPanel(x)}
 const close=()=>open('')
 const update=x=>{Object.assign(m,x);tick(n=>n+1);close()}
 async function bookSession(a){
  try{
   const dest=(d.session?.destinations||[])[a.i];if(!dest)return
   const date=new Date(a.ts).toISOString().slice(0,10)
   const localTime=new Intl.DateTimeFormat('en-GB',{timeZone:list[a.i].zone,hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).format(new Date(a.ts))
   const slot=(dest.slots||[]).find(x=>x===localTime)||dest.slots?.[0]||'10:00'
   if(m.res)await api('/reservations/'+m.res.id,'PATCH',{date,slot})
   else await api('/reservations','POST',{destination:dest.id,date,slot})
   const res=await api('/reservations');m.res=res.reservation||null;m.resIndex=a.i;tick(n=>n+1)
  }catch{/* leave the pane open */}
 }
 async function cancelSession(){
  try{if(m.res?.id)await api('/reservations/'+m.res.id,'DELETE');m.res=null;tick(n=>n+1)}catch{/* ignore */}
 }
 const edit=x=>setDraft(v=>({...v,...x}))
 const people=(d.session?.members||[]).map(x=>[x.displayName||'',x.city||'',x.interest||'']); const __unused=[['Claire Laurent',t('巴黎','Paris'),t('材料科学','Materials science')],['Ren Akiyama',t('东京','Tokyo'),t('神经科学','Neuroscience')],['Elias Morel',t('日内瓦','Geneva'),t('航空设计','Aviation design')],['Lin Chen',t('上海','Shanghai'),t('建筑声学','Acoustics')],['Maya Reid',t('纽约','New York'),t('海洋探索','Ocean exploration')]]
 const plans=t(['自主冥想','引导式冥想','入舱时决定'],['Self-guided meditation','Guided meditation','Decide upon arrival'])
 const scope=t(['仅本人','定制会员名录可见','持链接的登录会员可见'],['Only me','Bespoke member directory','Signed-in members with the link'])
 const cut=t(['全景舱口','宽幅舱口','环形舱口'],['Panoramic','Wide','Circular'])[s.canopy]
 const refId='SE · '+s.id.slice(0,8)+' ··· '+s.id.slice(-4)
 const level=owner?t('定制会员','Bespoke member'):t('注册会员','Registered member')
 const id=<button className="identity14" data-act="credential" onClick={()=>open('credential')}>{level}　　 {refId}　↗</button>
 const back=<button className="back14" onClick={()=>go('private')}>←　{t('返回会员档案','Back to membership')}</button>
 const answer=()=>open('story',{...Object.fromEntries(arr.map(k=>[k,s.contact?.[k]||''])),consent:s.shareAnswers??false})
 const appointment=(session.destinations||[]).find(x=>x.id===s.calibration?.preferences?.place)
 const preview='SecondEvolution ID'
 const inv=m.inv?.[a.i]
 const info={credential:t('会员凭证','Membership credentials'),method:t('登录方式','Sign-in methods'),story:t('会谈准备','Before we meet'),device:t('设备与交付','Equipment & delivery'),privacy:t('会员名片','Member profile'),card:t('名片预览','Profile preview'),plan:t('下次入舱','Next session'),history:t('训练回顾','Training history'),care:t('设备养护','Equipment care'),person:people[a.i]?.[0],received:t('收到的邀约','Invitation received'),compose:t('拟写邀约','Compose invitation'),review:t('发送前预览','Review invitation'),event:t('会员活动','Member event'),slot:t('入舱安排','Session details'),cancel:t('取消入舱？','Cancel session?'),advisor:t('标定团队','Calibration team'),access:t('资料与授权','Data permissions')}
 function row(key,title,value,fn=()=>open(key)){return <Row id={key} title={title} value={value} click={fn}/>}
 const label=t('保存更改','Save changes')
 const stations=(d.session?.destinations||[]).map(x=>({id:x.id,zh:x.name?.zh||'',en:x.name?.en||'',zone:x.timezone,lon:x.lng,lat:x.lat}))
 const list=stations.length?stations:mapCities
 const station=m.res?list[m.res.i??m.resIndex??0]:null
 const contact=s.contact
 const address=''
 return <div className="membership14">
 {page==='atlas'&&d.session?.destinations?.length?<Atlas {...d} m={{res:null}} open={open} update={update}/>:page==='circle'?<Directory {...d} m={m} open={open} people={people}/>:<>
 <div className={'account14 '+(owner?'owner':'')}>
 {owner?<div className="chosenPod13"><Shell n={s.canopy} content={d.content}/></div>:<div className="insignia14" dangerouslySetInnerHTML={{__html:seal(0,true)}}/>}
 <div className="welcome14">{id}
 <h1>{owner?t('神经图谱标定','Neural Map Calibration'):(s.displayName.startsWith('SE · ')?t('会员凭证','Membership credentials'):s.displayName)}</h1>
 {owner?<><h3>{t('待团队联系','Awaiting contact')}</h3>
 <p>{appointment?(t('意向医院　','Preferred hospital · ')+appointment.name[en?1:0]+' · '+t('日期待确认','Date unconfirmed')):t('定金已确认。标定团队将联系您，商定到访安排。','Deposit confirmed. Our team will contact you to arrange your visit.')}</p>
 <Act id="visit" click={()=>go('visit')}>{t('查看到访进度','View visit progress')}</Act>
 <button className="aux14" onClick={answer}>{t('回看我的回答','Review my answers')}</button></>:<>
 <p>{t('定金到账后，原账户将开通定制会员服务。','Once the deposit clears, bespoke services will open on this account.')}</p>
 <Act id="resume" click={()=>go(s.contact?'deposit':s.scopeSeen?'contact':'neurasilk')}>{s.contact?t('继续核对定金','Review deposit'):s.scopeSeen?t('继续填写资料','Continue details'):t('查看 NeuraSilk','Explore NeuraSilk')}</Act>
 <button className="aux14" onClick={()=>go('journal')}>{t('新闻与论文','News & Papers')}　↗</button></>}
 </div></div>
 <div className="area14 modules14">
 {owner&&<><section><div className="overline">01　/　{t('到访与交付','Visit and delivery')}</div>
 {row('advisor',t('服务团队','Your team'),t('标定团队','Calibration team'))}
 {row('device',t('设备与交付','Equipment & delivery'),'NeuraSilk　·　'+cut)}
 {row('care',t('设备养护','Equipment care'),m.care?t('已保留意向 · 未提交','Saved · Not submitted'):t('尚未安排','Not scheduled'))}
 {row('deposit',t('订单与定金','Order and deposit'),s.order||t('查看定金明细','View deposit'),()=>go('deposit'))}</section>
 <section><div className="overline">02　/　{t('训练与复核','Training and review')}</div>
 {row('story',t('会谈准备','Before we meet'),t('关于进化的三问','Three personal reflections'),answer)}
 {row('plan',t('冥想偏好','Meditation preference'),plans[m.plan??2],()=>open('plan',{plan:m.plan??2}))}
 {row('history',t('训练回顾','Session history'),t('等待首次记录','Awaiting first session'))}
 {false&&row('atlas',t('全球舱站','Locations'),station?t(station.zh,station.en)+' · '+period(m.res.ts,station.zone):t('规划中 · 预览入舱安排','Planned · Preview a visit'),()=>go('atlas'))}</section>
 {false&&<section><div className="overline">03　/　{t('会员往来','Connections')}</div>
 {row('privacy',t('会员名片','Member profile'),scope[m.card?.scope||0],()=>open('privacy',m.card||{scope:0}))}
 {row('circle',t('会员名录','Directory'),t('名片与邀约','Profiles & invitations'),()=>go('circle'))}
 {m.card?.accept&&!m.blocked&&!m.declined&&row('received',t('查看邀请','View invitation'),'Claire Laurent')}
 {row('event',t('NeuraSilk 私享预览','Private NeuraSilk viewing'),m.rsvp?t('已模拟出席','Attendance saved'):t('上海 · 活动预览','Shanghai · Example event'))}</section>}</>}
 <section><div className="overline">{owner?'04':'01'}　/　{t('身份与隐私','Account and privacy')}</div>
 {row('credential',t('会员凭证','Membership credentials'),s.displayName)}
 {row('method',t('管理登录方式','Manage sign-in methods'),s.method==='google'?'Google':s.method==='passkey'?t('通行密钥','Passkey'):'SecondEvolution ID')}
 {row('access',t('资料与授权','Data permissions'),t('个人资料、问答与训练记录','Details, reflections and sessions'))}
 {!owner&&row('baseline',t('神经图谱标定','Neural Map Calibration'),t('查看标定项目','Review examinations'),()=>go('baseline'))}
 </section></div></>}
 <div className="area14 hems">{page!=='private'?back:<small>{'SecondEvolution ID'}</small>}<button data-act="logout" onClick={logout}>{t('退出登录','Sign out')}　↗</button></div>
 {panel&&<Pane t={t} title={info[panel]} close={close}>
 {panel==='credential'&&<><div className="smallSeal" dangerouslySetInnerHTML={{__html:seal(0,true)}}/><p>{s.displayName}　/　{level}</p><code>SE · {s.id.match(/.{4}/g).join(' ')}</code><p>{t('编号仅用于识别会员档案，不能作为登录或付款凭据。','This ID identifies your membership. Sign in using your original method.')}</p></>}
 {panel==='method'&&<><p>{t('请使用注册时的方式登录。添加其他方式前需验证原账户。','Use your original sign-in method. Adding another requires verification of the original account.')}</p><Pair label={t('本次登录','Current session')}>{s.method==='passkey'?t('通行密钥','Passkey'):s.method==='google'?'Google':'SecondEvolution ID'}</Pair><p>{t('更换设备时，请使用原 Google 账户或已同步的通行密钥。此版本未开放账户合并。','On a new device use the original Google account or a synced passkey. Account merging is unavailable.')}</p></>}
 {panel==='advisor'&&<><p>{t('标定团队负责初次会谈、医院联络及到访安排。检查项目和结果解释由接诊医院负责。','Our team handles the first conversation and coordinates visits. The hospital selects tests and explains results.')}</p><Pair label={t('首选联系方式','Preferred contact')}>{contact?.channel==='phone'?t('电话','Phone'):contact?.channel==='email'?t('邮件','Email'):'—'}</Pair><Pair label={contact?.timeZone||''}>{contact?.window==='any'?t('时间灵活','Flexible'):contact?.window}</Pair><Act click={()=>go('contact')}>{t('修改联系方式','Edit contact details')}</Act></>}
 {panel==='device'&&<><Shell n={s.canopy} content={d.content}/><Pair label="NeuraSilk">{cut}</Pair><Pair label={t('设计数量','Design target')}>720+</Pair><Pair label={t('交付团队','Delivery team')}>{t('安装与验收待安排','Installation pending')}</Pair><Pair label={t('设备型号与维保','Model and coverage')}>{t('交付时登记','Recorded at delivery')}</Pair><Act click={()=>go('commission')}>{t('查看费用与配置','Configuration and fees')}</Act></>}
 {panel==='plan'&&<><p>{t('仅记录您下一次入舱时的冥想偏好。','This preference applies to your next meditation session only.')}</p><Choices options={plans} choice={a.plan} onChange={plan=>edit({plan})}/><Act click={()=>update({plan:a.plan})}>{label}</Act></>}
 {panel==='story'&&<><p>{t('请勿填写病史或检查结果。您可以随时撤回会谈授权。','Please omit medical information. You can revoke access at any time.')}</p>{arr.map((k,i)=><Text key={k} area={i>0} max={i?240:64} label={questions(t)[i]} value={a[k]} onChange={x=>edit({[k]:x})}/>)}
 {false?<><label className="consent14"><input type="checkbox" checked={a.consent} onChange={e=>edit({consent:e.target.checked})}/>{t('允许标定团队在会谈前阅读','Allow the team to read before we meet')}</label><Act click={()=>{arr.forEach(k=>contact[k]=a[k]);s.shareAnswers=a.consent;delete s.draftContact;update({})}}>{label}</Act>　<button className="under14" onClick={()=>edit({evolutionSince:'',evolutionMoment:'',evolutionGoal:'',consent:false})}>{t('清空回答','Clear answers')}</button></>:<Act click={()=>go('contact')}>{t('查看预约资料','Review details')}</Act>}</>}
 {panel==='history'&&<><p>{t('首次训练记录完成后，您可在这里按日期回顾训练目标、穿戴条件和下一次会谈。','After your first session you can review goals, recording conditions and your next meeting here.')}</p><Pair label={t('记录','Sessions')}>0</Pair><Pair label={t('复核','Review')}>{t('首次记录后由团队安排','Arranged after the first session')}</Pair></>}
 {panel==='care'&&<><p>{t('设备尚未交付。您可先保留养护意向，交付后再向服务团队提交。','Equipment delivery is pending. Save your preference now and submit after delivery.')}</p>{m.care&&<Pair label={t('保留时间','Saved')}>{new Date(m.care).toLocaleString(en?'en-GB':'zh-CN')}</Pair>}{false&&<Act click={()=>update({care:m.care?null:Date.now()})}>{m.care?t('撤回意向','Remove preference'):t('保留养护意向','Save preference')}</Act>}</>}
 {panel==='access'&&<><Pair label={t('预约资料','Visit details')}>{t('本人及标定团队','You and the team')}</Pair><Pair label={t('会谈问答','Reflections')}>{s.shareAnswers?t('允许会谈前阅读','Shared for preparation'):t('仅本人','Private')}</Pair><Pair label={t('名片','Profile')}>{scope[m.card?.scope||0]}</Pair><p>{t('训练记录拟在舱内加密保存。若需训练个人模型，我们会逐次说明记录范围、接收方和用途。您可停止后续使用。名片不包含问答、联系方式或训练记录。','The capsule is designed for local encrypted storage. Training a personal model requires separate consent. Profiles exclude answers, contact details and records.')}</p>{owner&&<Act click={answer}>{t('管理会谈授权','Manage access')}</Act>}</>}
 {panel==='booked'&&<><p>{t('入舱安排已确认','Session details')}</p><Act click={close}>{t('返回会员档案','Back to membership')}</Act></>}
 {panel==='slot'&&<><p>{t(list[a.i].zh,list[a.i].en)}　·　{t('规划中','Planned')}</p><Pair label={list[a.i].zone}>{period(a.ts,list[a.i].zone)}</Pair><Pair label={a.zone}>{period(a.ts,a.zone)}</Pair>
 <p>{t('站点仅需核对会员凭证、本次时段和舱口配置。个人问答、院方资料及训练记录均不随预约提供。','The location would receive a member credential, time and canopy configuration only. No reflections, hospital documents or training history.')}</p>
 <label className="consent14"><input type="checkbox" checked={!!a.checked} onChange={e=>edit({checked:e.target.checked})}/>{t('已核对时间及本次资料范围','I reviewed the time and details')}</label>
 <Act id="book" disabled={!a.checked} click={()=>bookSession(a).then(()=>{setPanel('booked')})}>{station?t('确认改期','Confirm change'):t('确认预约','Confirm booking')}</Act></>}
 
 </Pane>}
 </div>
}
