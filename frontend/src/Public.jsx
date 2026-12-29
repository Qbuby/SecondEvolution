import React,{useState,useRef,useEffect} from 'react'
const labels=t=>({home:t('第二次进化','SecondEvolution'),neurasilk:'NeuraSilk',capsule:t('全维神经生命舱','Omnidimensional Neural Life Capsule'),commission:t('神经图谱标定','Neural Map Calibration'),partners:t('合作伙伴','Partners'),journal:t('新闻与论文','News & Papers'),private:t("会员档案","My membership")})
function Arrow({turn=0}){return <svg className="se-arr" style={{transform:'rotate('+turn+'deg)'}} viewBox="0 0 26 26" aria-hidden="true"><path d="M2 13H23M15 5l8 8-8 8"/></svg>}
const Wordmark=({brand})=><span className="signature" dangerouslySetInnerHTML={{__html:brand}}/>
function BrandLink({d,close}){
 return <a href="#home" className="logo" aria-label="第二次进化 SecondEvolution" onClick={e=>{e.preventDefault();close?.();d.go('home')}}><Wordmark brand={d.brand}/></a>
}
export function Navigation(d){
 const {t,en,logged,login,language,page,go}=d, names=labels(t)
 const [opened,setOpen]=useState(false)
 const toggle=useRef(null), bar=useRef(null)
 const close=()=>setOpen(false)
 useEffect(close,[page,logged])
 useEffect(()=>{
  const lose=e=>{if(!bar.current?.contains(e.target))close()}
  const escape=e=>{if(opened&&e.key==='Escape'){close();toggle.current?.focus()}}
  document.addEventListener('keydown',escape)
  document.addEventListener('pointerdown',lose)
  document.addEventListener('focusin',lose)
  return ()=>{document.removeEventListener('keydown',escape);document.removeEventListener('pointerdown',lose);document.removeEventListener('focusin',lose)}
 },[opened])
 const link=(k,style='')=><a key={k} href={'#'+(k==='commission'?d.owner?'visit':'calibration':k)} className={k==='capsule'?'subpage':style} aria-current={(page===k||k==='commission'&&['baseline','contact','deposit','visit'].includes(page)||k==='journal'&&page==='papers'||k==='private'&&['circle','atlas'].includes(page))?'page':undefined} onClick={e=>{e.preventDefault();close();go(k==='commission'&&d.owner?'visit':k)}}>{names[k]}{k==='commission'&&<Arrow turn={-45}/>}</a>
 const lang=<button onClick={()=>{close();language()}} className="se-lang" aria-label={t('切换为英文','Switch to Chinese')}>{en?'中文':'EN'}</button>
 return <header ref={bar} className={'se-top'+(opened?' expanded':'')} data-role={logged?'members':'public'}>
 <BrandLink d={d} close={close}/>
 {logged?<><nav className="wideLinks" aria-label={t('主导航','Navigation')}>
 {link('neurasilk')}{link('partners')}{link('journal')}{lang}{link('private','account-link')}{link('commission','keyLink')}
 </nav>
 <div className="smallLinks">{lang}<button ref={toggle} aria-label={t('菜单','Menu')} className="hamb" aria-expanded={opened} onClick={()=>setOpen(!opened)}><i/><i/></button></div>
 {opened&&<nav className="dropLinks" aria-label={t('站内导航','Site navigation')}>{['neurasilk','capsule','commission','partners','journal','private'].map(k=>link(k))}</nav>}</>:
 <div className="guestLinks">{lang}<button className="access-link" onClick={login}>{t('注册 / 登录','Register / Sign in')}<Arrow turn={-45}/></button></div>}
 </header>
}
export function Manifesto({t,en,logged,login,go}){
 const philosophy=document.querySelector('meta[name="description"]').content
 return <div className="filmType">
 <div className="filmContent">
 <div className="overline">{t('品牌理念','Our philosophy')}</div>
 <h1 id="intro-title" tabIndex="-1">{t('第二次进化',<>SecondEvolution</>)}</h1>
 <p className="credo">{en?'Our starting point is carbon-based life. We envision deep coupling between machines and the entire nervous system, central and peripheral, so that living beings can reshape their physiological balance, extend the limits of cognition and direct their own evolution.':
 [philosophy.slice(0,philosophy.indexOf('，')+1),philosophy.slice(philosophy.indexOf('，')+1,philosophy.indexOf('系统性')),philosophy.slice(philosophy.indexOf('系统性'))].map((s,i)=><span key={i}>{s}</span>)}</p>
 </div><span className="vfilm">{t("品牌概念影片","Concept film")}</span>
 {logged&&<button className="toSilk" onClick={()=>go('neurasilk')}><Arrow turn={90}/>{t('查看 NeuraSilk','View NeuraSilk')}</button>}
 </div>
}

