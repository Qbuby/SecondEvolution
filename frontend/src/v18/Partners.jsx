import React,{useState,useEffect,useRef} from 'react'
import {mediaURL} from '../api.js'
import './exhibition.css'

const arrow=<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.05" aria-hidden="true"><path d="M3 12H21M14 5L21 12L14 19"/></svg>
const two=n=>String(n).padStart(2,'0')
const tr=(o,en)=>(o&&(o[en?'en':'zh']||o.zh||''))||''
function Photo({p,en}){
 return <div className="edPlate" role="region" aria-label={en?'Partner photographs':'合作伙伴影像'}>
  <img draggable="false" src={mediaURL(String(p?.id||'').replace(/\.webp$/,''))} alt={tr(p?.label,en)} style={{objectPosition:p?.focus||'50% 50%'}}/>
 </div>
}
export function Partners({t,en,content,openStory}){
 const list=(content?.partners||[])
 const [index,set]=useState(0)
 const [paused,setPaused]=useState(false)
 const shuffle=useRef(false)
 const rows=list.map(p=>({id:p.id,name:tr(p.name,en),country:tr(p.country,en),field:tr(p.field,en),question:tr(p.research,en),photo:p.photo,newsId:p.newsId}))
 const row=rows[index]
 const story=(content?.news||[]).find(n=>n.id===row?.newsId)
 useEffect(()=>{
  if(paused||shuffle.current)return
  const id=setTimeout(()=>set(i=>(i+1)%rows.length),8000)
  return()=>clearTimeout(id)
 },[index,paused,rows.length])
 useEffect(()=>{shuffle.current=true;set(0);const id=setTimeout(()=>shuffle.current=false,100);return()=>clearTimeout(id)},[])
 if(!row)return null
 return <div className="editorial partners">
  <Photo p={row.photo} en={en}/>
  <div className="edMembers readingList">
   <div className="edMemberTitle"><div className="edKicker">SECONDEVOLUTION　/　PARTNERS</div><h1>{t('合作伙伴','Partners')}</h1></div>
   <div className="edNames">
    {rows.map((r,i)=><article key={r.id}>
     <button type="button" onClick={()=>set(i)} aria-pressed={i===index}>
      <span className="edOrd">{two(i+1)}</span>
      <span className="edWho">{r.name}<small>{r.field}</small></span>
      <span className="edWhere">{r.country}</span><span className="edMark">{arrow}</span>
     </button>
    </article>)}
   </div>
   <div className="edInscription" key={index} aria-live={paused?'polite':'off'}>
    <div className="edBig">{row.name}</div>
    <span className="edCaption">{tr(row.photo?.label,en)}</span>
   </div>
   <div className="edTransport">
    <button type="button" className="edPrev" aria-label={t('上一张','Previous slide')} onClick={()=>set((index-1+rows.length)%rows.length)}><span style={{transform:'rotate(180deg)',display:'inline-flex'}}>{arrow}</span></button>
    <span>{two(index+1)}</span>
    <div className="edTicks" aria-hidden="true">{rows.map((r,i)=><i className={i===index?'here':''} key={i}/>)}</div>
    <span className="edTotal">{two(rows.length)}</span>
    <button type="button" className="edNext" aria-label={t('下一张','Next slide')} onClick={()=>set((index+1)%rows.length)}>{arrow}</button>
    <button type="button" className="edTimer" aria-label={paused?t('开始轮播','Start slideshow'):t('暂停轮播','Pause slideshow')} onClick={()=>setPaused(!paused)}>{paused?'▶':'Ⅱ'}</button>
   </div>
   <div className="research14" aria-live="polite">{row.question}<small>{t('以下为机构公开资料，合作范围以双方公告为准。','Public material from the organisation. Partnership scope is subject to joint announcements.')}</small></div>
   {story&&<button type="button" className="edReport" onClick={()=>openStory?.(story.id)}>{tr(story.headline,en)}　↗</button>}
  </div>
 </div>
}
