import React,{useState,useRef,useEffect} from 'react'
import {mediaURL} from './api.js'
import './editorial.css'

const categories=[
 ['蛋白纤维','Protein fibres'],['丝蛋白工程','Silk protein engineering'],
 ['石墨烯纤维','Graphene fibres'],['导电聚合物','Conductive polymers'],
 ['功能纺织品','Technical textiles'],['织物传感','Textile sensing']
]
const two=i=>String(i).padStart(2,'0')
const reduce=()=>window.matchMedia('(prefers-reduced-motion: reduce)').matches
const external={target:'_blank',rel:'noreferrer noopener'}
function SymbolArrow({angle=0}){
 return <svg className="edArrow" viewBox="0 0 28 24" style={{transform:'rotate('+angle+'deg)'}} aria-hidden="true"><path d="M2 12H26M17 3L26 12L17 21"/></svg>
}
function DirectoryIcon(){
 return <svg className="edListIcon" viewBox="0 0 21 18" aria-hidden="true"><path d="M0 2H2M5 2H21M0 9H2M5 9H21M0 16H2M5 16H21"/></svg>
}
const research=[
 ['蛋白纱线如何应用于提花面料？','How can protein yarns be used in jacquard?'],
 ['丝蛋白纱线可以用于哪些产品？','What can be made from silk protein yarns?'],
 ['氧化石墨烯如何形成连续纤维？','How can graphene oxide form continuous fibres?'],
 ['如何让柔软的丝纤维导电？','How can soft silk fibres conduct electricity?'],
 ['如何在不同环境下测试功能面料？','How are textiles tested in different environments?'],
 ['织物电极如何记录日常活动中的心电？','How do textile electrodes record ECG in daily life?']
]
const tr=(o,en)=>(o&&(o[en?'en':'zh']||o.zh||''))||''
const bi=(s,en)=>tr(typeof s==='string'?JSON.parse(s||'{}'):s,en)

// Built entirely from the signed-in /api/v1/content payload.
function rowsFor(content,t,en,partners,papers){
 const c=content||{}
 const photo=p=>({src:mediaURL(String(p?.id||'').replace(/\.webp$/,'')),label:bi(p?.label,en),focus:p?.focus||'50% 50%',shape:p?.shape||''})
 if(partners)return (c.partners||[]).map((p,i)=>({
  id:p.id,photo:photo(p.photo),title:tr(p.name,en),line:tr(p.country,en),field:tr(p.field,en),
  question:t(research[i]||['',''],),headline:tr(p.expertise,en),newsId:p.newsId,
 }))
 const list=papers?(c.papers||[]):(c.news||[])
 return list.map(n=>({
  id:n.id,photo:photo(n.photo),caption:bi(n.photo?.label,en),headline:tr(n.headline||n.title,en),
  body:tr(n.blurb,en),title:tr(n.title,en),line:bi(n.source,en),source:bi(n.source,en),
  date:n.date||'',author:tr(n.author,en),href:n.url,doi:n.doi||'',
  context:bi(n.context,en),sourceNote:bi(n.sourceNote,en),
 }))
}
function Cite({t,doi}){
 const [done,set]=useState(0)
 return <div className="doi">DOI　<span style={{userSelect:'all'}}>{doi}</span>　<button type="button" onClick={async()=>{
  try{await navigator.clipboard.writeText(doi);set(1)}catch{set(2)}
 }}>{done===1?t('已复制','Copied'):done===2?t('请选择编号复制','Select DOI to copy'):t('复制 DOI','Copy DOI')}</button></div>
}
function Plate({rows,index,choose,partners,papers,t,en,paused,setPaused,turn,setTurn}){
 const record=rows[index],count=rows.length
 const finger=useRef()
 const gesture=e=>{
  if(!finger.current||e.changedTouches.length!==1)return
  const {clientX:x,clientY:y}=e.changedTouches[0],dx=x-finger.current.clientX,dy=y-finger.current.clientY
  finger.current=null
  if(Math.abs(dx)>43&&Math.abs(dx)>1.55*Math.abs(dy))choose(index+(dx<0?1:-1))
 }
 return <figure className="edPlate" role="region" aria-label={partners?t('合作伙伴影像','Partner photographs'):papers?t('论文作者肖像','Author portraits'):t('新闻图片','News photographs')}
  onTouchStart={e=>{finger.current=e.touches.length===1?e.touches[0]:null}} onTouchEnd={gesture} onTouchCancel={()=>finger.current=null}>
  <div className="edWindow">
  {rows.map(({photo},i)=><div className={'edFrame '+photo.shape+(i===index?' on':'')} key={photo.src} aria-hidden={i!==index}>
   <img draggable={false} src={photo.src} alt={photo.label} style={{objectPosition:photo.focus}} fetchPriority={i===0?'high':'auto'}/>
  </div>)}
  </div>
  <figcaption>
   <div className="edInscription" key={index} aria-live={paused?'polite':'off'}>
    {partners&&<div className="edBig">{record.title}</div>}
    {papers&&<span className="edPortraitLabel">{t('论文共同作者','Co-author')}</span>}
    <span className={papers?'edBig':'edCaption'}>{record.caption}</span>
   </div>
   <div className="edTransport">
    <button type="button" className="edPrev" aria-label={t('上一张','Previous slide')} onClick={()=>choose(index-1)}><SymbolArrow angle={180}/></button>
    <span>{two(index+1)}</span>
    <div className="edTicks" aria-hidden="true">
    {rows.map((r,i)=><i className={i===index?'here':''} key={i}>{i===index&&<b key={turn} style={{animationPlayState:paused?'paused':'running'}}/>}</i>)}
    </div>
    <span className="edTotal">{two(count)}</span>
    <button type="button" className="edNext" aria-label={t('下一张','Next slide')} onClick={()=>choose(index+1)}><SymbolArrow/></button>
    <button type="button" className="edTimer" aria-label={paused?t('开始轮播','Start slideshow'):t('暂停轮播','Pause slideshow')} onClick={()=>{setTurn(x=>x+1);setPaused(!paused)}}>{paused?<svg viewBox="0 0 16 16"><path d="M3 2L14 8L3 14Z"/></svg>:<svg viewBox="0 0 16 16"><path d="M5 2V14M11 2V14"/></svg>}</button>
   </div>
  </figcaption>
 </figure>
}
function PartnerList({t,rows,index,select,openStory}){
 const news=(openStory.news||[])
 return <div className="edMembers readingList">
  <div className="edMemberTitle"><div className="edKicker">SecondEvolution　/　Partners</div><h1>{t('合作伙伴','Partners')}</h1></div>
  <div className="edNames">
   {rows.map((r,i)=><article key={r.id}>
    <button type="button" onClick={()=>select(i)} aria-pressed={index===i}>
     <span className="edOrd">{two(i+1)}</span>
     <span className="edWho">{r.title}<small>{r.field}</small></span>
     <span className="edWhere">{r.line}</span><span className="edMark"><SymbolArrow angle={180}/></span>
    </button>
   </article>)}
  </div>
  <div className="research14" aria-live="polite">{rows[index]?.question}<small>{t('以下为机构公开资料，合作范围以双方公告为准。','Public material from the organisation. Partnership scope is subject to joint announcements.')}</small></div>
  <button type="button" className="edReport" onClick={()=>openStory(index,news.findIndex(a=>a.id===rows[index]?.newsId))}><span>{t('相关报道','In the news')}</span><span>{rows[index]?.headline}</span><SymbolArrow/></button>
 </div>
}
function Headline({text}){
 const words=text.split(/(高定系列|茧形晚礼服|脑机接口|织物电极|体表电位|氧化石墨烯|国际空间站|电刺激服装|复合电极|蛛丝蛋白|分子运动|导电线路|导电涂层|复合织物电极|居家心电监测|意大利提花面料|一体化针织|动物实验|纤维组装)/)
 return words.map((word,i)=>i%2?<span key={i}>{word}</span>:word)
}
function Journal({t,rows,index,choose,select,papers,openList,listRef,headingRef,leadRef,featured,openNewsCount,openPaperCount}){
 const r=rows[index]
 return <div className="edJournal readingList">
  <div className="edMast">
   <h1>{t('新闻与论文','News & Papers')}</h1>
   <nav className="arcTabs" aria-label={t('内容类别','Section')}>
    <a aria-current={!papers?'page':undefined} href="#journal">{t('新闻','News')}<sup>{two(openNewsCount)}</sup></a>
    <a aria-current={papers?'page':undefined} href="#papers">{t('论文','Papers')}<sup>{two(openPaperCount)}</sup></a>
   </nav>
  </div>
  <div className="edFront" ref={leadRef} tabIndex="-1">
   <div className="edFeature" key={r.id}>
    <div className="edKicker">{r.id===featured&&<span>{t('编辑精选','Featured')}</span>}{r.source}{r.date&&<time>{r.date}</time>}</div>
    <h2><Headline text={r.headline}/></h2>
    {papers&&<div className="edAuthor">{r.author}</div>}
    <p>{r.body}{r.context&&<small className="edBoundary">{t("外部研究　","External research · ")}{r.context}</small>}</p>
    {papers&&r.doi&&<Cite t={t} doi={r.doi}/>}
    <a className="edRead" href={papers?(r.doi?'https://doi.org/'+r.doi:r.href):r.href} {...external}>{papers?t('前往期刊页面','Visit journal'):t('阅读原文','Read article')}<SymbolArrow angle={-45}/></a>
   </div>
   <div className="edQuick">
    <div className="edThumbs">{rows.map((x,i)=><button type="button" key={i} onClick={()=>choose(i)} aria-label={x.title} title={x.title} aria-pressed={i===index}><img alt="" src={x.photo.src} style={{objectPosition:x.photo.focus}}/></button>)}</div>
    <button type="button" className="edOpen" onClick={openList}><DirectoryIcon/>{t('目录','Index')}<SymbolArrow angle={90}/></button>
   </div>
  </div>
  <div className="edIndex" ref={listRef}>
   <h2 tabIndex="-1" ref={headingRef}>{papers?t('论文目录','Paper index'):t('新闻目录','News index')}</h2>
   {rows.map((x,i)=>({x,i})).sort((a,b)=>b.x.date.localeCompare(a.x.date)).map(({x,i},ordinal)=><article key={x.id} onPointerMove={e=>{if(e.pointerType==='mouse'&&(e.movementX||e.movementY))preview(i)}}>
    <button type="button" onClick={()=>select(i)} onFocus={e=>{if(e.target.matches(':focus-visible'))preview(i)}} aria-current={index===i?'true':undefined}>
    <span className="edOrd">{two(ordinal+1)}</span>
    <span><small>{x.source}{x.date?'　'+x.date:''}</small>{x.title}</span>
    <SymbolArrow angle={-90}/></button>
   </article>)}
  </div>
 </div>
}
export function Editorial({page,t,en,content,openStory}){
 const partners=page==='partners',papers=page==='papers'
 const rows=rowsFor(content||{},t,en,partners,papers)
 if(!rows.length)return null
 const openNews=rowsFor(content||{},t,en,false,false)
 const entry=history.state?.plate
 const remembered=Number.isInteger(entry)&&!!rows[entry]
 const [index,setIndex]=useState(remembered?entry:partners||papers?0:Math.max(0,rows.findIndex(x=>x.id==='skiin')))
 const [paused,setPaused]=useState(()=>remembered||reduce())
 const [turn,setTurn]=useState(0),[hidden,hide]=useState(document.hidden)
 const listRef=useRef(null),headingRef=useRef(null),leadRef=useRef(null),root=useRef(null)
 useEffect(()=>{history.replaceState({...history.state,plate:index},'')},[index])
 const wrap=n=>(n+rows.length)%rows.length
 const choose=i=>{setIndex(wrap(i));setPaused(true);setTurn(x=>x+1)}
 const focusAt=(top,node)=>{node?.focus({preventScroll:true});window.scrollTo({top,behavior:reduce()?'instant':'smooth'})}
 const select=i=>{choose(i);if(!partners||scrollY>72)focusAt(0,leadRef.current)}
 const openList=()=>{setPaused(true);const mast=root.current.querySelector('.edMast');focusAt(listRef.current.getBoundingClientRect().top+scrollY-mast.getBoundingClientRect().bottom,headingRef.current)}
 useEffect(()=>{
  const motion=matchMedia('(prefers-reduced-motion: reduce)')
  const visibility=()=>hide(document.hidden)
  const motionChange=()=>{if(motion.matches)setPaused(true)}
  const key=e=>{
   if(e.defaultPrevented||e.altKey||e.ctrlKey||e.metaKey||!['ArrowRight','ArrowLeft'].includes(e.key)||document.querySelector('dialog[open],.se-top.expanded')||e.target.closest('input,textarea,select'))return
   e.preventDefault();setPaused(true);setIndex(i=>wrap(i+(e.key==='ArrowRight'?1:-1)));setTurn(x=>x+1)
  }
  const reading=()=>{if(scrollY>45)setPaused(true)}
  window.addEventListener('scroll',reading,{passive:true})
  document.addEventListener('keydown',key)
  document.addEventListener('visibilitychange',visibility)
  motion.addEventListener('change',motionChange)
  return ()=>{window.removeEventListener('scroll',reading);document.removeEventListener('keydown',key);document.removeEventListener('visibilitychange',visibility);motion.removeEventListener('change',motionChange)}
 },[rows.length])
 useEffect(()=>{
  if(paused||hidden)return
  const timer=setTimeout(()=>setIndex(i=>wrap(i+1)),partners?8000:12000)
  return ()=>clearTimeout(timer)
 },[index,turn,paused,hidden,rows.length])
 return <div ref={root} className={'editorial '+page}
  onMouseOver={e=>{if(e.target.closest('.edFeature,.edInscription,.edReport,.edNames,.edQuick,.edIndex')&&e.nativeEvent.relatedTarget!==null)setPaused(true)}}
  onPointerDownCapture={e=>{if(!e.target.closest('.edTimer')&&e.target.closest('.edFeature,.edInscription,.edReport,.edNames'))setPaused(true)}}
  onFocusCapture={e=>{if(!e.target.closest('.edTimer')&&e.target.matches(':focus-visible'))setPaused(true)}}>
  <Plate {...{t,en,rows,index,choose,partners,papers,paused,setPaused,turn,setTurn}}/>
  {partners?<PartnerList {...{t,rows,index,select,openStory:(i,n)=>openStory((content?.news||[])[n]?.id)}}/>
   :<Journal {...{t,rows,index,select,choose,papers,openList,listRef,headingRef,leadRef,featured:'skiin',openNewsCount:openNews.length,openPaperCount:(content?.papers||[]).length}}
     preview={i=>{setPaused(true);setIndex(i)}}/>}
 </div>
}
