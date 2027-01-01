import React,{useEffect,useState} from 'react'
import './booking.css'
import {api} from '../api.js'
const fmt=n=>Number(n||0).toLocaleString('en-US')
const fmtBTC=n=>Number(n||0).toLocaleString('en-US',{minimumFractionDigits:2,maximumFractionDigits:4})
import {Contact} from '../Contact.jsx'
import {Globe} from '../Globe.jsx'
import {Pod} from '../Members.jsx'

const steps=['commission','contact','atelier','visit','review','letter','terms']
export function stageFor(s){
 if(!s?.scopeSeen)return 0
 if(!s.contact||s.draftContact)return 1
 if(!s.designDone)return 2
 if(!s.visitDone)return 3
 return s.letter?6:4
}
export function safeStep(s,page){
 const k=steps.indexOf(page)
 return k<0?page:steps[Math.min(stageFor(s),k)]
}
export function Booking({t,en,go,page,session:s,siteContent,canopy,setCanopy,seal,ui,places,groups,actionError,dismissActionError,onSaveBooking,rates,onRefreshRates}){
 const priceUSD=rates?.priceUSD||siteContent?.product?.priceUSD||1000000
 const priceCNY=rates?.priceCNY??siteContent?.product?.priceCNY??0
 const priceBTC=rates?.priceBTC??siteContent?.product?.priceBTC??0
 const usdCny=rates?.usdCny||siteContent?.product?.usdCny||0
 const btcUsd=rates?.btcUsd||siteContent?.product?.btcUsd||0
 const rateAt=rates?.updatedAt||siteContent?.product?.rateUpdatedAt||''
 const rateStale=rates?.stale??siteContent?.product?.rateStale
 const [draft,setDraft]=useState(()=>s&&typeof s==='object'&&s.request&&typeof s.request==='object'?s.request:{})
 const [consent,agree]=useState(false)
 const [warn,setWarn]=useState('')
 const [saving,setSaving]=useState(false)
 const [force,setForce]=useState(-1)
 const routeStage=(()=>{const k=steps.indexOf(page);return k<0?0:Math.min(stageFor(s),k)})()
 const stage=Math.max(force>=0?force:-1,routeStage)
 useEffect(()=>{if(stage===6&&typeof onRefreshRates==='function')onRefreshRates()},[stage])
 const lang=p=>Array.isArray(p)?t(p[0],p[1]):(p||'')
 const who=s.contact||{}
 const update=(k,v)=>{const next=s&&typeof s==='object'&&s.request&&typeof s.request==='object'?{...s.request,[k]:v}:{[k]:v};if(s&&typeof s==='object')s.request=next;setDraft(next);s.letter=false;s.designDone=false;s.visitDone=false;setWarn('')}
 const titles=en?['Scope','Contact','Design','Hospital','Review','Letter','Pricing']:['标定项目','联系资料','造型与偏好','到访医院','核对预约','预约函','线下定价']
 const headlines=en?['Calibration scope','Your contact details','Design preferences','Your hospital visit','Review your request','Letter of intent','Private consultation']:['标定项目','如何与您联系','专属造型','医院与到访时间','核对预约意向','神经图谱标定预约函','线下面谈与定价']
 const rename=en?['Visor profile','Membrane contours','Canopy profile']:['面罩轮廓','传感膜线条','舱口造型']
 const options=en?[['Contoured','Straight brow line','Discuss in person'],['Follow the body','Vertical lines','Discuss in person']]:[['贴合面部轮廓','沿眉弓平直延展','与设计师面谈'],['沿身体曲线延伸','强调纵向线条','与设计师面谈']]
 const place=(Array.isArray(places)?places:[]).find(x=>x.id===draft.hospital)
 const hospital=place?((en?place.city?.en:place.city?.zh)+'　/　'+(en?place.name?.en:place.name?.zh)):draft.hospital==='other'?draft.alternative:t('由团队建议医院','Hospital to be proposed by the team')
 const date=draft.day?new Date(draft.day+'T12:00:00').toLocaleDateString(en?'en-GB':'zh-CN',{dateStyle:'long'}):t('与团队商定','Flexible dates')
 const slots=en?['Any time','Morning','Afternoon']:['全天均可','上午','下午']
 const when=draft.day?date+' · '+slots[draft.slot||0]:date
 const ref='SE / '+String(s.memberNo||s.id).replace(/[ ·]/g,'').slice(-8)
 const contacts=[[t('预约姓名','Name'),who.fullName],[t('称呼','Preferred name'),who.preferredName],[t('常住地','Residence'),[who.city,who.country].filter(Boolean).join(', ')],[t('电话','Phone'),who.phone],[t('邮箱','Email'),who.email],[t('首选联络方式','Preferred contact'),(who.channel==='phone'?t('电话','Phone'):t('邮件','Email'))+' · '+who.language],[t('联络时段','Availability'),(who.window==='any'?t('灵活','Flexible'):who.window)+' · '+who.timeZone]]
 const styles=en?['Panoramic','Wide','Circular']:['全景舱口','宽幅舱口','环形舱口']
 const designs=[[rename[0],options[0][draft.visor]],[rename[1],options[1][draft.suit]],[rename[2],draft.discuss?t('与设计师面谈','Discuss in person'):styles[canopy]],[t('补充说明','Design notes'),draft.notes]]
 const visits=[[t('意向医院','Preferred hospital'),hospital],[t('到访时间','Preferred date'),when],[t('会谈语言','Language'),who.language]]
 const goto=i=>{const next=steps[i];if(s&&typeof s==='object'){s.scopeSeen=true;if(i<=1)s.designDone=false;if(i<=2)s.visitDone=false;if(i<=4)s.letter=false};setForce(i);go(next);}
 const act=(i,label,handler)=> <button className="bookNext" data-step={i} onClick={handler||(()=>goto(i))} disabled={saving}>{label}<span>→</span></button>
 function block(i,rows){return <section className="verify" key={i}><h3>{titles[i]}{stage===4&&<button onClick={()=>goto(i)}>{t('修改','Edit')} ↗</button>}</h3><dl>{rows.filter(r=>r[1]).map(([k,v])=><div key={k}><dt>{k}</dt><dd>{v}</dd></div>)}</dl></section>}
 function pick(caption,values,k,idx,fn){return <fieldset className="vChoice"><legend>{caption}</legend><div>{(Array.isArray(values)?values:[]).map((v,i)=><button type="button" data-choice={k+i} aria-pressed={i===idx} key={i} onClick={()=>fn?fn(i):update(k,i)}>{v}</button>)}</div></fieldset>}
 const preview=t('预约意向由服务端保存，医院与日期须经团队确认。','Your preferences are saved by the server. The hospital and date are confirmed by the team.')
 const info=t('SecondEvolution 团队会先与您确认意向，再与院方协调。具体项目、费用与时间以医院回复为准。','The SecondEvolution team reviews your preferences with you before contacting the hospital. The hospital confirms the procedures, fees and dates.')
 const first=new Date();first.setDate(first.getDate()+1)
 const tomorrow=[first.getFullYear(),String(first.getMonth()+1).padStart(2,'0'),String(first.getDate()).padStart(2,'0')].join('-')
 async function persist(patch){
  setSaving(true)
  try{if(typeof onSaveBooking==='function')await onSaveBooking(patch);else await api('/me/booking','PUT',patch);setWarn('');return true}
  catch{setWarn(t('保存失败，请稍后重试。','Could not save. Please try again.'));return false}
  finally{setSaving(false)}
 }
 const content=()=>{
 switch(stage){
 case 0:return <>
 <p>{t('同一个人，在不同时间、不同状态下，神经活动也会变化。标定从建立您的个人基线开始。哪些信号值得长期观察，由您与接诊团队在会谈中讨论。','Neural activity varies even within the same person. Calibration begins with a personal baseline. Your first conversation with the clinical team explores which signals are worth following over time.')}</p>
 <div className="bookScope">{(Array.isArray(groups)?groups:[]).map((row,i)=>{const [name,area,items]=Array.isArray(row)?row:[];return <details key={i} open={i===0} name="scope"><summary><small>0{i+1}</small>{lang(name)}</summary><p>{lang(area)}</p><p>{t('项目举例　','Examples　')}{lang(items)}</p></details>})}</div>
 <p className="bookNote">{t('以上为可能涉及的项目。预约阶段无需填写病史或上传检查报告。','These are examples. No medical history or test reports are needed to request a visit.')}</p>
 {act(1,t('填写联络资料','Contact details'),async()=>{if(s&&typeof s==='object')s.scopeSeen=true;goto(1)})}</>
 case 1:return <><p>{t('预约仅需联络资料。出生日期、性别与会谈前的三问均可略过。','We need your contact details to plan a visit. Your date of birth, gender and reflections are optional.')}</p><Contact en={en} session={s} owner={false} go={go} t={t}/></>
 case 2:return <>
 <p>{t('全维神经传感膜与全维神经生命舱均为您单独设计。您可先选定面罩、传感膜与舱口的轮廓，细节留待面谈。','The neural sensing membrane and life capsule are designed individually for you. Your preferences for the visor, membrane and canopy will guide your first conversation with the designer.')}</p>
 {pick(rename[0],options[0],'visor',draft.visor)}
 {pick(rename[1],options[1],'suit',draft.suit)}
 {pick(rename[2],[...(Array.isArray(styles)?styles:[]),t('面谈后决定','Decide later')],'pod',draft.discuss?3:canopy,i=>{update('discuss',i===3);if(i<3)setCanopy(i)})} <label className="extra">{t('其他造型意向 · 选填','Further design notes · Optional')}<textarea value={draft.notes||''} rows="2" maxLength="350" placeholder={t('仅填写设计偏好，请勿填写健康资料。','Design preferences only. Please omit medical details.')} onChange={e=>update('notes',e.target.value)}/></label>
 {act(3,t('选择医院与时间','Plan your visit'),async()=>{if(draft.visor==null||draft.suit==null)return setWarn(t('请为面罩和传感膜选择造型，也可留待面谈。','Select both preferences or choose to discuss them in person.'));if(await persist({...draft,scopeSeen:true,designDone:true,pod:draft.discuss?3:canopy}))goto(3)})}</>
 case 3:return <>
 <p>{info}</p>
 <label className="extra">{t('意向医院','Hospital preference')}<select id="hospital" value={draft.hospital||''} onChange={e=>update('hospital',e.target.value)}><option value="">{t('选择城市与医院','Choose a city and hospital')}</option>{(Array.isArray(places)?places:[]).map(x=><option key={x.id} value={x.id}>{(en?x.city?.en:x.city?.zh)} · {(en?x.name?.en:x.name?.zh)}</option>)}<option value="other">{t('其他医院','Other hospital')}</option><option value="team">{t('请团队建议医院','Ask the team to suggest a hospital')}</option></select></label>
 {draft.hospital==='other'&&<label className="extra">{t('医院与城市','Hospital and city')}<input maxLength="110" value={draft.alternative||''} onChange={e=>update('alternative',e.target.value)}/></label>}
 {place&&<div className="clinic"><span>{en?place.city?.en:place.city?.zh}</span><h3>{en?place.name?.en:place.name?.zh}</h3><a href={place.url} target="_blank" rel="noreferrer noopener">{t('查看院方资料','Hospital information')} ↗</a></div>}
 <p className="bookNote">{t('医院名单供表达意向，不代表合作关系或已开放预约。','The directory records your preference. Inclusion does not imply affiliation or availability.')}</p>
 <label className="extra">{t('首选到访日期 · 医院当地时间','Preferred date · Hospital local time')}<input type="date" id="visitDate" min={tomorrow} disabled={draft.flex} value={draft.day||''} onChange={e=>update('day',e.target.value)}/></label>
 <label className="check17"><input type="checkbox" checked={!!draft.flex} id="flex" onChange={e=>{const v=e.target.checked;const next={...draft,day:'',flex:v};if(s&&typeof s==='object')s.request=next;setDraft(next);s.visitDone=false;s.letter=false;setWarn('')}}/>{t('日期与团队商定','Arrange a date with the team')}</label>
 {!draft.flex&&pick(t('首选时段','Time of day'),Array.isArray(slots)?slots:[],'slot',draft.slot||0)}
 {act(4,t('核对预约意向','Review request'),async()=>{if(!draft.hospital||draft.hospital==='other'&&!draft.alternative?.trim())return setWarn(t('请选择医院或请团队建议。','Choose a hospital or request a suggestion.'));if(!draft.flex&&(!draft.day||draft.day<tomorrow))return setWarn(t('请选择未来日期或与团队商定。','Choose a future date or flexible dates.'));if(await persist({...draft,scopeSeen:true,designDone:true,visitDone:true}))goto(4)})}</>
 case 4:return <>
 <p>{t('请核对以下内容。您可以在面谈时再决定设计细节。','Please review the details below. You can refine the design when you meet the team.')}</p>
 {block(1,contacts)}{block(2,designs)}{block(3,visits)}
 <details className="terms17"><summary>{t('预约资料使用说明','How your details are used')}</summary><p>{t('联络资料用于安排会谈。设计偏好仅供设计团队参考。向医院提供资料前，团队会另行核对接收方、内容和您的授权。','Contact details are for arranging your consultation. Design notes are for the design team. The team will confirm the recipient and scope with you before requesting permission to share any details with a hospital.')}</p></details>
 <label className="check17"><input id="agree17" type="checkbox" checked={consent} onChange={e=>{agree(e.target.checked);setWarn('')}}/>{t('我已核对预约意向，同意团队就本次到访与我联系。','I have reviewed my request and agree to be contacted about this visit.')}</label>
 {act(5,t('生成预约函','Prepare letter'),async()=>{if(!consent)return setWarn(t('请先核对意向并确认联络许可。','Please confirm your contact preference above.'));if(await persist({...draft,scopeSeen:true,designDone:true,visitDone:true,letter:true}))goto(5)})}
 <p className="bookNote">{preview}</p></>
 case 5:return <>
 <div className="letter17"><small>{ref}</small><h3>{who.preferredName||who.fullName}</h3>
 <p>{t('SecondEvolution 将与您核实到访意向，随后为您联系医院。请在收到院方确认后再安排行程。','Your preferences are ready for review with the team. Please wait for confirmation from the hospital before arranging travel.')}</p>
 {block(3,visits)}{block(2,designs.slice(0,3))}<p className="bookNote">{preview}</p></div>
 <div className="act17"><button onClick={()=>goto(4)}>{t('修改意向','Edit request')} ↗</button></div>
 {act(6,t('了解线下定价','View pricing'))}</>
 case 6:return <>
 <p>{t('全维神经传感膜与全维神经生命舱按一套设计。造型、服务范围与最终报价将在面谈时逐一确认。','The Omnidimensional Neural Sensing Membrane and the Omnidimensional Neural Life Capsule are designed as a pair. The design, scope and final quotation are agreed in person.')}</p>
 <section className="price17">
  <small>{t('整套参考定价 · 固定美元价','Indicative price for the complete set · fixed in USD')}</small>
  <h3>US$ {fmt(priceUSD)}</h3>
  <div className="priceFx">
   <small>{t('按实时汇率折算','Converted at live rates')}</small>
   {priceCNY>0&&<p><span>{t('人民币','CNY')}</span><b>{en?'≈ '+fmt(priceCNY):'≈ 人民币 '+fmt(priceCNY)+' 元'}</b></p>}
   {priceBTC>0&&<p><span>{t('比特币','Bitcoin')}</span><b>≈ {fmtBTC(priceBTC)} BTC</b></p>}
  </div>
  {(!priceCNY||!priceBTC)&&<p className="bookNote">{t('实时汇率暂不可用，请稍后重试。','Live exchange rates are temporarily unavailable. Please try again shortly.')}</p>}
  {rateAt&&<small className="priceStamp">{t('汇率更新于','Rates updated')} {new Date(rateAt).toLocaleString(en?'en-GB':'zh-CN',{month:'short',day:'numeric',hour:'2-digit',minute:'2-digit'})}{usdCny>0?'　·　1 USD = '+usdCny.toFixed(4)+' CNY':''}{btcUsd>0?'　·　1 BTC = '+fmt(Math.round(btcUsd))+' USD':''}{rateStale?'　·　'+t('缓存汇率','cached'):''}</small>}
 </section>
 <p>{t('签约与付款均在线下办理。预约无需支付费用。院方检查项目与费用由医院另行说明。','Contracts and payment are handled in person. No payment is due to request a visit. The hospital advises separately on procedures and fees.')}</p>
 <div className="act17"><button onClick={()=>goto(5)}>{t('返回预约函','Your letter')} ↖</button></div></>
 }}
 return <div className={'booking17 ncRoot ncStage'+stage}>
 <aside className="ncVisual">{stage===0?<img className="bookHero" src={ui?.visor} alt=""/>:stage===1?<div className="ncSeal" dangerouslySetInnerHTML={{__html:seal(0,true)}}/>:stage===3?<Globe focus={place||{lon:53,lat:27}} places={places}/>:stage===4?<img className="bookHero" src={ui?.textile} alt=""/>:stage===5?<div className="ncSeal" dangerouslySetInnerHTML={{__html:seal(1,true)}}/>:<Pod n={canopy} t={t}/>}
 <div className="ncLegend"><div className="overline">SecondEvolution　 /　 {ref}</div><h1>{stage===3&&place?(en?place.city?.en:place.city?.zh):t('神经图谱标定','Neural Map Calibration')}</h1></div></aside>
 <main className="bookBody"><div className="bookTop">{stage?<button onClick={()=>goto(stage-1)}>←　{titles[stage-1]}</button>:<span>{t('神经图谱标定','Neural Map Calibration')}</span>}<span>{stage<5?'0'+(stage+1)+'　/　05':ref}</span></div>
 {stage<5&&<nav className="progress17">{titles.slice(0,5).map((v,i)=><button key={i} aria-current={i===stage?'step':undefined} disabled={i>=stage} onClick={()=>goto(i)}>{v}</button>)}</nav>}
 {actionError&&<div className="ncServiceAlert" role="alert"><span>{actionError}</span><button type="button" onClick={dismissActionError}>×</button></div>}
 <h2>{headlines[stage]}</h2>{content()}{warn&&<p role="alert">{warn}</p>}</main></div>
}
