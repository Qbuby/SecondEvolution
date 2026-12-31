import proposal from './proposal.json'
import copy17 from './copy17.json'
import React from 'react'


const {useState,useRef,useEffect}=React
import {mediaURL} from '../api.js'
const book={...copy17,...proposal}
const label=(t,key)=>t(...book[key])
const reduced=()=>window.matchMedia('(prefers-reduced-motion:reduce)').matches
const arrow=<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.05" aria-hidden="true"><path d="M3 12H21M14 5L21 12L14 19"/></svg>
function placeAtField(){
 const desk=document.getElementById('field18')
 if(!desk)return
 desk.scrollIntoView({behavior:reduced()?'instant':'smooth',block:'start'})
 desk.focus({preventScroll:true})
}
const routeOf=page=>['contact','atelier','visit','review','letter','terms'].includes(page)?'commission':['atlas','circle'].includes(page)?'private':page==='papers'?'journal':page
const slug=k=>k==='commission'?'calibration':k
function siteAction(e,callback){
 if(e.metaKey||e.ctrlKey||e.altKey||e.shiftKey||e.button>0)return
 e.preventDefault()
 callback()
}
function followRoute(e,go,key,portal=false){
 siteAction(e,()=>{
   const origin=e.currentTarget.getBoundingClientRect()
   const cx=origin.left+origin.width/2,cy=origin.top+origin.height/2
   const motion=!reduced()
   const prev=document.documentElement.dataset.view
   if(prev===key){window.scrollTo({top:0,behavior:motion?'smooth':'instant'});return}
   go(key)
   let wait=0
   const ready=()=>{
     if(document.documentElement.dataset.view!==key){
       if(++wait<12)requestAnimationFrame(ready)
       return
     }
     const main=document.querySelector('main:not([hidden])')
     if(main){main.tabIndex=-1;main.focus({preventScroll:true})}
     const view=key==='capsule'?document.querySelector('#shell14'):key==='neurasilk'?document.querySelector('#sensors'):null
     if(portal&&view&&motion&&view.animate){
       const rect=view.getBoundingClientRect()
       const x=cx-rect.left,y=cy-rect.top
       const radius=Math.ceil(Math.hypot(Math.max(Math.abs(x),Math.abs(rect.width-x)),Math.max(Math.abs(y),Math.abs(rect.height-y))))
       const at='px at '+x+'px '+y+'px)'
       view.animate([{clipPath:'circle('+Math.round(origin.width*.39)+at,opacity:.8},{clipPath:'circle('+radius+at,opacity:1}],{duration:655,easing:'cubic-bezier(.4,.08,.16,1)'})
     }
   }
   requestAnimationFrame(ready)
 })
}
export function Header({brand,t,go,language,en:eng,logged,login,page}){
 const [reading,setReading]=useState(false)
 useEffect(()=>{
   if(page!=='home'||!logged){setReading(false);return}
   const update=()=>{
     const field=document.querySelector('#field18')
     setReading(!!field&&field.getBoundingClientRect().top<innerHeight*.48)
   }
   update()
   window.addEventListener('scroll',update,{passive:true})
   window.addEventListener('resize',update)
   return()=>{window.removeEventListener('scroll',update);window.removeEventListener('resize',update)}
 },[page,logged])
 const current=routeOf(page)
 const parent=['neurasilk','capsule'].includes(current)
 const sections=[
   ['membrane',label(t,'membrane'),t('全维神经传感膜','Neural Sensing Membrane'),t('全维神经传感膜','Sensing Membrane')],
   ['capsule',label(t,'capsule'),t('全维神经生命舱','Life Capsule'),t('全维神经生命舱','Life Capsule')],
   ['neurasilk','NeuraSilk'],
   ['partners',label(t,'partners')],
   ['journal',label(t,'前沿研究')],
   ['commission',label(t,'神经图谱标定'),label(t,'神经图谱标定'),t('神经图谱标定','Calibration')],
   ['private',label(t,'我的')]
 ]
 return <header className={'mast18'+(logged?' signed183':'')}>
   <a className="signature" href="#home" aria-label="SecondEvolution" onClick={e=>followRoute(e,go,'home')} dangerouslySetInnerHTML={{__html:brand}}/>
   {logged&&<nav className="main183" aria-label={t('主导航','Main navigation')}>
     {[sections.slice(0,3),sections.slice(3)].map((items,idx)=>
     <div key={idx} className={idx?'services184':'products184'}>
     {items.map(([key,full,desk=full,short=desk])=>{
       const back=key==='membrane'&&parent
       const title=back?t('返回全维神经传感膜','Back to the neural sensing membrane'):full
       return <a key={key} data-page={key} className={back?'parent183':''} aria-label={title} title={title} href={'#'+slug(key)} onClick={e=>followRoute(e,go,key)} aria-current={key===current?'page':page==='home'&&key==='membrane'&&reading?'location':undefined}>
         {back&&arrow}<span className="long183">{desk}</span><span className="short183">{short}</span>
       </a>
     })}
     </div>)}
   </nav>}
   <div className="links18">
    <button className="se-lang" aria-label={t('Switch to English','切换为中文')} onClick={language}>{eng?'中文':'EN'}</button>
    {!logged&&<button className="menu18" onClick={login}>{label(t,'login')}<i/></button>}
   </div>
 </header>
}
export function Film({t,logged,login}){
 return <div className="hero18">
 <div className="question18" data-identity>
 <div className="ey18">{label(t,'philosophy')}</div>
 <h1 id="intro-title" tabIndex="-1">{label(t,'brand')}</h1>
 <p>{t(book.statement[0].match(/[^，。]+[，。]/g).map((part,i)=><span key={i}>{part}</span>),book.statement[1])}</p>
 </div>
 <div className="edge18"><button className="enter18" onClick={logged?placeAtField:login}><b>{arrow}</b>{label(t,logged?'explore':'login')}</button>
 <span>{label(t,'film')}</span></div>
 </div>
}
function Dial(){
 return <svg className="dial18" viewBox="0 0 300 300" aria-hidden="true">
 <circle cx="150" cy="150" r="148" fill="none" stroke="currentColor" strokeWidth=".5" opacity=".65"/>
 <circle cx="150" cy="150" r="129" fill="none" stroke="currentColor" strokeWidth=".8"/>
 {Array.from({length:120},(_,i)=><path d={'M150 6v'+(i%10===0?11:i%5===0?7:3)} transform={'rotate('+i*3+' 150 150)'} stroke="currentColor" opacity={i%10===0?1:.63} strokeWidth={i%10===0?1.15:.65} key={i}/>)}
 </svg>
}
function Portal({t,go,kind,textile,Pod,style}){
 const shell=kind==='capsule'
 const name=shell?t('全维神经生命舱','Life Capsule'):'NeuraSilk'
 const face=useRef(null)
 function drift(e){
   if(reduced()||e.pointerType==='touch')return
   const rect=face.current.getBoundingClientRect()
   const x=(e.clientX-rect.left)/rect.width-.5
   const y=(e.clientY-rect.top)/rect.height-.5
   face.current.style.setProperty('--dx',x*14+'px')
   face.current.style.setProperty('--dy',y*14+'px')
 }
 function reset(){face.current.style.removeProperty('--dx');face.current.style.removeProperty('--dy')}
 return <a href={'#'+kind} className={'portal183 '+(shell?'podPortal':'materialPortal')} data-portal={kind} aria-label={name}
   onPointerMove={drift} onPointerLeave={reset} onClick={e=>followRoute(e,go,kind,true)}>
   <span className="glass183" ref={face} aria-hidden="true">
     <span className="plate183">
       {shell?<><span className="shellplate183"><Pod n={style} t={t}/></span><span className="interior183"><Pod n={3} t={t}/></span></>:<span className="mesh183" style={{backgroundImage:'url('+textile+')'}}/>}
     </span>
     <Dial/>
   </span>
   <span className="cap183"><span>{name}</span>{arrow}</span>
 </a>
}
export function Field({t,page,visor,textile,go,Pod,canopy,session}){
 const root=useRef(null)
 useEffect(()=>{
   const el=root.current
   const move=()=>{const r=el.getBoundingClientRect();el.style.setProperty('--travel',reduced()?0:Math.min(1,Math.max(0,r.top/innerHeight)))}
   move();window.addEventListener('scroll',move,{passive:true})
   return()=>window.removeEventListener('scroll',move)
 },[])
 return <section id="field18" tabIndex="-1" ref={root} className="field18 membrane184" data-where={page} aria-labelledby="membrane-title">
   <div className="scene18"><div className="suit18"><img alt={label(t,'alt')} src={visor}/></div></div>
   <div className="story18">
    <div className="ey18">01　/　{label(t,'folio')}</div>
    <h2 id="membrane-title">{label(t,'membrane')}</h2>
    <p>{label(t,'interface')}</p>
    <p>{label(t,'bio')}</p>
    <p>{label(t,'custom')}</p>
    <p>{label(t,'training')}</p>
   </div>
   <div className="pair183">
     <Portal t={t} go={go} kind="neurasilk" textile={textile}/>
     <Portal t={t} go={go} kind="capsule" Pod={Pod} style={session?.podPreview183??canopy??0}/>
   </div>
 </section>
}
export function Material({t,image,rows}){
 const firm=name=>name==='高烯科技'?t(name,'Gaoxi Tech'):name
 function show(e){
   const row=e.currentTarget
   if(row.open&&row.getBoundingClientRect().bottom>window.innerHeight-20){
     row.scrollIntoView({block:'nearest',behavior:reduced()?'instant':'smooth'})
   }
 }
 return <section id="sensors" className="seTextile" aria-labelledby="textile-heading">
    <div className="seSilkArt">
      <img src={image} alt={label(t,'textileAlt')}/>
      <small>{label(t,'illustration')}　 /　 03</small>
    </div>
    <div className="seSilkText">
     <div className="seSilkIndex"><i/>03 <span>/</span> {label(t,'material')}</div>
     <h1 id="textile-heading">Neura<i>Silk</i></h1>
     <h2 className="process184">{label(t,'textile')}</h2>
     <p className="seSilkLead">{label(t,'lead')}</p>
     <div className="seSilkRows">
     {rows.map(({title,note,sources,paper})=>
       <details key={paper[0]} className="seSilkDetail" onToggle={show}>
        <summary>
          <span className="seSilkHead">
            <span className="seSilkTerm">{t(...title)}</span>
            <span className="seSilkFirms">{firm(sources[0][0])}<span> / </span>{firm(sources[1][0])}</span>
            <i aria-hidden="true"/>
          </span>
          <span className="seSilkNote">{t(...note)}</span>
        </summary>
        <div className="seSilkRefs">
         {sources.map(([company,cn,en,zhInfo,enInfo,url])=>
          <a key={company} href={url} target="_blank" rel="noopener noreferrer">
           <span>{firm(company)} <em>{t(cn,en)}</em></span>
           <span>{t(zhInfo,enInfo)}</span><b aria-hidden="true">↗</b>
          </a>)}
         <a className="seSilkPaper" href={paper[3]} target="_blank" rel="noopener noreferrer">{t('相关论文','Related paper')}　{t(paper[1],paper[2])}　↗</a>
         <small>{t('资料来自相关机构与独立研究。NeuraSilk 的材料组合尚未定型。','These sources describe the underlying technologies. Material selection for NeuraSilk is still in development.')}</small>
        </div>
       </details>)}
     </div>
    </div>
 </section>
}
const openings=[
 ['全景舱口','Panoramic'],
 ['宽幅舱口','Wide'],
 ['环形舱口','Circular'],
 ['舱内空间','Interior']
]
const canopyText=[
 ['舱罩从头部延伸至足端，躺下后仍有完整的上方视野。','The canopy extends from head to foot, with a full overhead view.'],
 ['开口延伸至上身。头肩处视野开阔，下半部由舱罩覆盖。','A wider opening frames the head and shoulders. The shell covers the lower body.'],
 ['头部上方保留一处环形开口，舱罩沿身体两侧向足端收拢。','A circular opening above the head, with the shell tapering towards the feet.'],
 ['图示采用开放式舱底，肩、髋与膝部均预留翻身空间。舱内净宽与净高待实测。','The illustrated base is open at the sides. Clearance at the shoulders, hips and knees is subject to testing.']
]
function Opening({n}){
 return <svg aria-hidden="true" viewBox="0 0 60 26">
   <path d="M2 17C3 6 10 3 21 4S52 14 57 20Q59 24 50 24H14Q1 24 2 17Z" fill="none" stroke="currentColor" strokeWidth="1.5"/>
   <ellipse cx={[26,20,14][n]} cy="14" rx={[20,13,6][n]} ry="5" fill="currentColor" opacity=".75" transform="rotate(10 24 15)"/>
 </svg>
}
export function Capsule({t,session,Pod,canopy}){
 const [chosen,choose]=useState(session?.podPreview183??canopy??0)
 const [percent,setPercent]=useState(0)
 const [dragging,setDragging]=useState(false)
 const stage=useRef(null)
 const input=useRef(null)
 const pointer=useRef(null)
 const index=percent===100?3:chosen
 function pick(n){session.podPreview183=n;choose(n);setPercent(0)}
 // A fast swipe can suppress the browser's next synthetic click.
 // Handle touch release only when it lands on the original endpoint.
 function endpoint(value){
   function activate(){setPercent(value)}
   return {
     onClick:activate,
     onPointerUp(e){
       if(e.pointerType!=='touch'||!e.isPrimary)return
       if(e.currentTarget.contains(document.elementFromPoint(e.clientX,e.clientY)))activate()
     }
   }
 }
 function start(e){
   if(e.button!==0||!e.isPrimary)return
   pointer.current={id:e.pointerId,x:e.clientX}
   stage.current.setPointerCapture(e.pointerId)
   input.current.focus({preventScroll:true})
 }
 function drag(e){
   const pos=pointer.current
   if(!pos||e.pointerId!==pos.id)return
   if(!dragging&&Math.abs(pos.x-e.clientX)<3)return
   const rect=stage.current.getBoundingClientRect()
   setDragging(true)
   setPercent(Math.round(100*Math.min(1,Math.max(0,(e.clientX-rect.left)/rect.width))))
 }
 function end(e){
   if(pointer.current?.id!==e.pointerId)return
   pointer.current=null
   setDragging(false)
 }
 const value=percent===100?t('舱内','Interior'):percent===0?t('外观','Exterior'):t('舱内显露 '+percent+'%','Interior revealed '+percent+'%')
 return <section id="shell14" data-location="capsule" className="shell183" aria-labelledby="podName183">
   <div className="podTitle183">
    <div className="ey18">02　/　{t('舱体造型定制','Bespoke capsule design')}</div>
    <h1 id="podName183">{label(t,'capsule')}</h1>
    <p>{t('舱体轮廓与舱罩弧度均按您的偏好设计。三种舱口仅作造型参考。','We shape the shell and canopy to your preferences. The three canopy designs are shown for reference.')}</p>
   </div>
   <div className="podViewer183" style={{'--reveal':percent+'%'}} data-dragging={dragging}>
    <div className="window183" ref={stage} onPointerDown={start} onPointerMove={drag} onPointerUp={end} onLostPointerCapture={end} onPointerCancel={end} aria-hidden="true">
     <div className="exterior183" key={chosen}><Pod t={t} n={chosen}/></div>
     <div className="base183"><Pod t={t} n={3}/></div>
     <div className="split183" style={{opacity:percent>0&&percent<100?1:0}}/>
    </div>
    <div className="scan183">
     <button className="outer183" type="button" aria-pressed={percent===0} {...endpoint(0)}>{t('外观','Exterior')}</button>
     <div className="range183">
      <div className="track183"><span/><b><svg viewBox="0 0 36 22" fill="none" stroke="currentColor" strokeWidth="1.2" aria-hidden="true"><path d="m13 5-6 6 6 6m10-12 6 6-6 6"/></svg></b></div>
      <input ref={input} type="range" min="0" max="100" step="1" value={percent} aria-label={t('滑动查看舱内','Slide to reveal the interior')} aria-valuetext={value} onChange={e=>setPercent(Number(e.target.value))} onPointerDown={()=>setDragging(true)} onPointerUp={()=>setDragging(false)} onLostPointerCapture={()=>setDragging(false)} onPointerCancel={()=>setDragging(false)} onBlur={()=>setDragging(false)}/>
     </div>
     <button className="inside183" type="button" aria-pressed={percent===100} {...endpoint(100)}>{t('舱内','Interior')}</button>
    </div>
    <div className="canopies183" role="group" aria-label={t('舱口造型','Canopy styles')}>
      {[2,1,0].map(n=><button key={n} type="button" aria-pressed={n===chosen} onClick={()=>pick(n)}><Opening n={n}/>{t(...openings[n])}</button>)}
    </div>
   </div>
   <div className="podData183">
    <div className="folio183">{index===3?t('舱底示意','Base illustration'):t('造型参考　','Design reference　')+'0'+(3-chosen)+'　/　03'}</div>
    <div aria-live="polite" aria-atomic="true"><h2>{t(...openings[index])}</h2><p>{t(...canopyText[index])}</p></div>
    <details><summary>{t('训练记录 · 舱内加密存储','Encrypted storage in the capsule')}</summary><p>{t('按设计，训练记录在舱内加密保存。如需用于训练个人 AI 模型，我们会另行征得您的同意。','The design calls for locally encrypted session records and separate consent before training a personal AI model.')}</p></details>
    <details><summary>{t('舱内空间','Interior')}</summary><p>{t('舱体设计为肩、髋与膝部留出改变卧姿的空间。','The interior is designed to leave space for the shoulders, hips and knees as you turn.')}</p></details>
   </div>
 </section>
}
