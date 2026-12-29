import React,{useEffect,useMemo,useRef,useState} from 'react'
import {getCountries,getCountryCallingCode,parsePhoneNumberFromString} from 'libphonenumber-js/min'
import {api} from './api.js'
import './contact.css'

const countries=['AE','AU','CA','CH','CN','DE','FR','GB','HK','JP','SG','TW','US']
const languages=['中文','English','日本語','한국어','Français','Deutsch','Italiano','Español','Português','Русский','العربية','हिन्दी','Türkçe','Bahasa Indonesia','ไทย','Tiếng Việt','Nederlands','Polski','Svenska','繁體中文','粵語']
const times=['any','09:00 – 12:00','12:00 – 15:00','15:00 – 18:00','18:00 – 20:00']
const localZone='UTC'
const zones=['UTC','Asia/Shanghai','Asia/Hong_Kong','Asia/Tokyo','Asia/Singapore','Europe/Zurich','Europe/London','America/New_York','Australia/Sydney','Asia/Dubai']
const personal=['preferredName','dateOfBirth','gender','evolutionSince','evolutionMoment','evolutionGoal']
const keys=['fullName',...personal,'country','city','phone','email','language','channel','window','timeZone']
const genders=['','female','male','nonbinary','other','undisclosed']
const limits={preferredName:60,evolutionSince:64,evolutionMoment:240,evolutionGoal:240}
function today(){
 const d=new Date()
 return [d.getFullYear(),String(d.getMonth()+1).padStart(2,'0'),String(d.getDate()).padStart(2,'0')].join('-')
}
function validBirthDate(x){
 if(!/^\d{4}-\d{2}-\d{2}$/.test(x)||x.startsWith('0000')||x>today())return false
 const d=new Date(x+'T00:00:00Z')
 return Number.isFinite(d.valueOf())&&d.toISOString().slice(0,10)===x
}
const copyFields=obj=>Object.fromEntries(keys.map(k=>[k,typeof obj?.[k]==='string'?obj[k].trim():'']))
function empty(en){
 return {...copyFields(),language:en?'English':'中文',window:'any',timeZone:'UTC',channel:'phone'}
}
function example(en){
 return {...empty(en),fullName:en?'Avery Chen':'陈安',preferredName:en?'Avery':'陈女士',
  dateOfBirth:'1987-06-18',gender:'female',
  evolutionSince:en?'When I was seventeen.':'十七岁那年。',
  evolutionMoment:en?'I was conducting for the first time. I was listening so closely to the violins that I missed the oboe’s entrance.':'第一次指挥乐团。我只顾听小提琴，错过了给双簧管的起拍。',
  evolutionGoal:en?'I want to hear each individual part while listening to the orchestra as a whole.':'我想在听见整支乐团的同时，听清每个声部的细节。',
  country:'GB',city:en?'London':'伦敦',phone:'+44 7700 900128',email:'avery@example.test',channel:'phone',timeZone:'Europe/London',window:times[3]}
}
const channels=['phone','email']
function check(values){
 const x=copyFields(values),e={}
 if(!x.fullName||x.fullName.length>90||!/\p{L}/u.test(x.fullName))e.fullName=['请填写姓名','Enter your full name']
 if(x.dateOfBirth&&!validBirthDate(x.dateOfBirth))e.dateOfBirth=['请核对出生日期','Check your date of birth']
 if(!genders.includes(x.gender))e.gender=['请重新选择或留空','Select again or leave blank']
 for(const [k,max] of Object.entries(limits)){
  if(x[k].length>max)e[k]=['请控制在 '+max+' 字以内','Limit your answer to '+max+' characters']
 }
 const year=x.evolutionSince.match(/^(\d{4})\s*年?$/)?.[1]
 if(year&&(year>today().slice(0,4)||year==='0000'||(!e.dateOfBirth&&year<x.dateOfBirth.slice(0,4))))e.evolutionSince=['请核对年份','Check the year']
 if(!countries.includes(x.country))e.country=['请选择国家或地区','Select your country or region']
 if(!x.city||x.city.length>90||!/\p{L}/u.test(x.city))e.city=['请填写常住城市','Enter your city']
 const phone=parsePhoneNumberFromString(x.phone,{defaultCountry:countries.includes(x.country)?x.country:undefined,extract:false})
 if(!phone?.isPossible()||!/^[+\d\s().-]+$/.test(x.phone)||phone.ext)e.phone=['请核对号码及国际区号','Check the number and country code']
 else x.phone=phone.number
 if(!/^[^\s@]+@[^\s@.]+(?:\.[^\s@.]+)+$/u.test(x.email)||x.email.length>254)e.email=['请核对电子邮箱','Check your email address']
 if(!channels.includes(x.channel))e.channel=['请选择联系方式','Select how to reach you']
 if(!languages.includes(x.language))e.language=['请选择语言','Select a language']
 if(!times.includes(x.window))e.window=['请选择时段','Choose a time']
 if(!zones.includes(x.timeZone))e.timeZone=['请选择时区','Choose a time zone']
 return {errors:e,contact:x}
}

async function contactAPI(signal,contact){
 const body=contact?Object.fromEntries(Object.entries(copyFields(contact)).filter(([k])=>!k.startsWith('evolution'))):undefined
 const data=contact?await api('/me/calibration/contact','PUT',body):await api('/me/calibration/contact')
 if(contact)return data.contact
 if(!contact&&data.contact===null)return null
 const result=check(data.contact||contact)
 if(Object.keys(result.errors).length)throw new Error('invalid contact')
 return result.contact
}
export function maskedContact(contact){
 if(!contact)return ''
 if(contact.channel==='phone')return '••• ••• '+contact.phone.slice(-4)
 const [name,host]=contact.email.split('@')
 return name.slice(0,1)+'•••@'+host
}
export function Contact({en,t,session,owner,go}){
 const initial=useMemo(()=>session.contact||empty(en),[])
 const [merged,setMerged]=useState(initial)
 const [v,set]=useState(initial)
 const story=useRef(null),personalRef=useRef(null)
 const [errors,mark]=useState({})
 const [state,status]=useState('ready')
 const [consent,allow]=useState(session.shareAnswers===true)
 const [attempt,retry]=useState(0)
 const request=useRef(null)
 const busy=state==='saving'
 const countriesLocal=useMemo(()=>{
  const locale=en?'en':'zh-CN', names=new Intl.DisplayNames([locale],{type:'region'})
  return countries.map(code=>[code,names.of(code)]).sort((a,b)=>a[1].localeCompare(b[1],locale))
 },[en])
 async function save(event){
  event.preventDefault()
  if(request.current?.saving)return
  const result=check({...empty(en),...merged})
  if(event.currentTarget.elements.namedItem('dateOfBirth')?.validity.badInput)
   result.errors.dateOfBirth=['请填写完整的出生日期，或将其留空','Enter the full date or leave it blank']
  mark(result.errors)
  const first=keys.find(k=>result.errors[k])
  if(first){if(personal.includes(first))(first.startsWith('evolution')?story:personalRef).current.open=true
   document.getElementById('ct-'+first)?.focus();return}
  const ctrl=request.current=new AbortController()
  ctrl.saving=true
  status('saving')
  try{
   const next=await contactAPI(ctrl.signal,result.contact)
   if(session.contact)Object.assign(session.contact,next)
   if(ctrl.signal.aborted)return
   for(const k of personal.slice(3))next[k]=result.contact[k]
   session.contact=next;delete session.draftContact;session.shareAnswers=false;session.reviewing=false
   session.scopeSeen=true;go(owner?'visit':'deposit')
  }catch{if(!ctrl.signal.aborted)status('failed')}
  finally{ctrl.saving=false}
 }
 function onChange(e){
  const {name,value}=e.target
  const next={...merged,[name]:value}
  setMerged(next);set(next)
  mark(prev=>({...prev,[name]:null}))
  if(state==='failed')status('ready')
 }
 function field(k,label,attrs,options){
  const id='ct-'+k
  const props={id,name:k,value:v[k],onChange,required:!personal.includes(k),'aria-invalid':!!errors[k],'aria-describedby':errors[k]?id+'-error':undefined,...attrs}
  return <div className={'ctField ct-'+k}>
   <label htmlFor={id}>{label}{personal.includes(k)&&!k.startsWith('evolution')&&<span className="ctOptional">{t('选填','Optional')}</span>}</label>
   {options?<div className="ctSelect"><select {...props}>{options.map(([code,text])=><option value={code} key={code}>{text}</option>)}</select></div>:attrs.rows?<textarea {...props}/>:<input {...props}/>}
   {errors[k]&&<small id={id+'-error'}>{t(...errors[k])}</small>}
  </div>
 }
 if(false&&state==='loading')return <p role="status" className="ncIntro">{t('正在读取个人资料…','Loading personal details…')}</p>
 if(state==='loadFailed')return <><p role="alert" className="ncIntro">{t('暂时无法读取个人资料。','Personal details are temporarily unavailable.')}</p><button className="ncButton link" onClick={()=>retry(x=>x+1)}>{t('重新加载','Retry')}</button></>
 return <>
  <p className="ncIntro">{t('先填写预约资料。出生日期、性别与三道问答均可稍后补充。无需提供病历或检查报告。','Start with contact details. Date of birth, gender and personal reflections can wait. No health records are needed.')}</p>
  <form className="ctForm" onSubmit={save} noValidate autoComplete="on">
   {false&&<div className="ctExample"><span>{t('预览时请使用虚构资料。','Preview only. Please use fictional details.')}</span><button type="button" data-nc="example" onClick={()=>{const demo=example(en),next={...v};for(const k of keys)if(!v[k].trim())next[k]=demo[k];set(next);session.draftContact=next;mark({})}}>{t('仅为空白项填入示例','Fill blank fields only')}</button></div>}
   <fieldset className="ctGrid ctIdentity" aria-label={t('个人资料','Personal details')} disabled={busy}>
    {field('fullName',t('预约姓名','Name for the appointment'),{maxLength:90,autoComplete:'name',placeholder:t('您的姓名','Full name')})}
    {field('preferredName',t('称呼','Preferred name'),{maxLength:limits.preferredName,autoComplete:'off',placeholder:t('您希望我们如何称呼您？','How to address you')})}
   </fieldset>
   <div className="ctHeading">
    <h3 id="ct-reach">{t('联系方式','Contact details')}</h3>
   </div>
   <p className="ctNote">{t('定金到账后，SecondEvolution 团队将按您选择的方式和时段联系您。','Once your deposit clears, the SecondEvolution team will contact you by your preferred method, at a time that suits you.')}</p>
   <fieldset className="ctGrid ctReach" aria-labelledby="ct-reach" disabled={busy}>
    {field('country',t('常住国家或地区','Country or region'),{autoComplete:'country'},[['',t('请选择','Select')],...countriesLocal])}
    {field('city',t('常住城市','City of residence'),{maxLength:90,autoComplete:'address-level2',placeholder:t('城市','City')})}
    {field('phone',t('联系电话','Phone number'),{type:'tel',autoComplete:'tel',placeholder:(v.country?'+'+getCountryCallingCode(v.country)+'  ':'')+t(v.country?'电话号码':'国际区号及号码',v.country?'Phone number':'Include country code'),maxLength:40})}
    {field('email',t('联系邮箱','Email address'),{type:'email',autoComplete:'email',placeholder:'name@example.com',maxLength:254,autoCapitalize:'off',spellCheck:false})}
    {field('language',t('沟通语言','Preferred language'),{},languages.map(x=>[x,x]))}
    {field('channel',t('优先联系方式','Contact me by'),{},[['phone',t('电话','Phone')],['email',t('电子邮件','Email')]])}
    {field('window',t('方便联系的时段','Best time to reach you'),{},times.map(x=>[x,x==='any'?t('时间灵活','Flexible'):x]))}
    {field('timeZone',t('联系时区','Time zone'),{},zones.map(z=>[z,z.replaceAll('_',' ')]))}
   </fieldset>
   <details className="option14" ref={personalRef}><summary>{t('出生日期与性别','Date of birth and gender')}<small>{t('选填','Optional')}</small></summary><fieldset className="ctGrid" disabled={busy}>
    {field('dateOfBirth',t('出生日期','Date of birth'),{type:'date',max:today(),autoComplete:'off'})}
    {field('gender',t('性别','Gender'),{autoComplete:'off'},genders.map((g,i)=>[g,t(['请选择','女','男','非二元性别','其他','不愿透露'],['Select','Woman','Man','Non-binary','Other','Prefer not to say'])[i]]))}
   </fieldset>
   </details>
   <details className="option14" ref={story}><summary id="ct-perspective">{t('关于进化','Your perspective')}<small>{t('三问 · 选填','Optional')}</small></summary>
   <p className="ctNote">{t('请勿填写病史或检查结果。','Please leave out medical history and test results.')}</p>
   <p className="ctNote">{t('这三问留给您在初次会谈前思考。请勿填写病史或检查结果。','These reflections are private unless you choose to share them. Please leave out medical history and test results.')}</p>
   <fieldset className="ctGrid ctStory" aria-labelledby="ct-perspective" disabled={busy}>
    {field('evolutionSince',t('您从何时开始渴望进化？','When did you first feel the desire to evolve?'),{maxLength:limits.evolutionSince,autoComplete:'off',placeholder:t('可以只写一个年龄，或一段经历。','A year, an age or a time in your life')})}
    {field('evolutionMoment',t('当时发生了什么？','What happened at the time?'),{maxLength:limits.evolutionMoment,rows:2,autoComplete:'off'})}
    {field('evolutionGoal',t('在您最熟悉的领域，还有什么是您想做到、却尚未做到的？','In the field you know best, what have you yet to achieve?'),{maxLength:limits.evolutionGoal,rows:2,autoComplete:'off'})}
   </fieldset>
   {false&&<label className="consent14"><input type="checkbox" checked={consent} onChange={e=>allow(e.target.checked)}/>{t('允许标定团队在会谈前阅读这三项回答','Allow the team to read these answers before we meet')}</label>}
   </details>
   <p className="ctNote">{t('预约资料与会员名片分开保存。选填内容不会随预约转交医院。','Your contact details are separate from your public profile. Optional answers do not accompany a hospital booking.')}</p>
   {state==='failed'&&<p className="ctAlert" role="alert" data-debug={JSON.stringify(errors)}>{t('资料未保存，请稍后再试。','We could not save these details. Please retry.')}</p>}
   <div className="ncActions">
    <button className="ncButton primary" type="submit" disabled={busy} data-nc="save-contact">{busy?t('正在保存…','Saving…'):owner?t('保存更改','Save changes'):t('保存并核对定金','Save and review deposit')}<span aria-hidden="true">→</span></button>
    {session.contact&&<button type="button" disabled={busy} className="ncButton link" data-nc="discard-contact" onClick={()=>{delete session.draftContact;go(owner?'visit':'deposit')}}>{t('放弃更改','Discard changes')}</button>}
   </div>
  </form>
 </>
}
