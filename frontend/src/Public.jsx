import React from 'react'
const labels=t=>({
 home:t('第二次进化','SecondEvolution'),
 membrane:t('全维神经传感膜','Neural Sensing Membrane'),
 capsule:t('全维神经生命舱','Life Capsule'),
 neurasilk:'NeuraSilk',
 partners:t('合作伙伴','Partners'),
 journal:t('前沿研究','Research'),
 commission:t('神经图谱标定','Neural Map Calibration'),
 private:t('我的','My')
})
const Arrow=({turn=0})=><svg className="se-arr" style={{transform:'rotate('+turn+'deg)'}} viewBox="0 0 26 26" aria-hidden="true"><path d="M2 13H23M15 3L22 10L15 17" fill="none" stroke="currentColor" strokeWidth="1.1"/></svg>
const BrandLink=({d,close})=><a href="#home" className="logo" aria-label="第二次进化 SecondEvolution" onClick={e=>{e.preventDefault();close?.();d.go('home')}} dangerouslySetInnerHTML={{__html:d.brand}}/>
function siteAction(e,callback){
 if(e.metaKey||e.ctrlKey||e.altKey||e.shiftKey||e.button>0)return
 e.preventDefault()
 callback()
}
export function Navigation(d){
 const {t,en,logged,login,language,page,go}=d,names=labels(t)
 const [opened,setOpen]=React.useState(false)
 const bar=React.useRef(null),toggle=React.useRef(null)
 const close=()=>setOpen(false)
 React.useEffect(close,[page,logged])
 React.useEffect(()=>{
  const lose=e=>{if(!bar.current?.contains(e.target))close()}
  const escape=e=>{if(opened&&e.key==='Escape'){close();toggle.current?.focus()}}
  document.addEventListener('keydown',escape)
  document.addEventListener('pointerdown',lose)
  document.addEventListener('focusin',lose)
  return()=>{document.removeEventListener('keydown',escape);document.removeEventListener('pointerdown',lose);document.removeEventListener('focusin',lose)}
 },[opened])
 const current=['contact','atelier','visit','review','letter','terms'].includes(page)?'commission':['atlas','circle'].includes(page)?'private':page
 const sections=['membrane','capsule','neurasilk','partners','journal','commission','private']
 const isCurrent=k=>k===current||k==='commission'&&['baseline','contact','deposit','visit','atelier','review','letter','terms'].includes(page)||k==='journal'&&page==='papers'||k==='private'&&['circle','atlas'].includes(page)
 const link=(k,style='')=>{
  const href=k==='commission'?d.owner?'visit':'calibration':k
  const back=['neurasilk','capsule'].includes(current)&&k==='membrane'
  const title=back?t('返回全维神经传感膜','Back to the neural sensing membrane'):names[k]
  return <a key={k} href={'#'+href} className={(style?style+' ':'')+(back?'parent183':'')} title={title} aria-label={title}
   aria-current={isCurrent(k)?'page':undefined}
   onClick={e=>siteAction(e,()=>{close();go(k)})}>
   {back&&<Arrow turn={180}/>}{names[k]}{k==='commission'&&<Arrow turn={-45}/>}
  </a>
 }
 const lang=<button onClick={()=>{close();language()}} className="se-lang" aria-label={t('切换为英文','Switch to Chinese')}>{en?'中文':'EN'}</button>
 return <header ref={bar} className={'se-top'+(opened?' expanded':'')} data-role={logged?'members':'public'}>
 <BrandLink d={d} close={close}/>
 {logged?<><nav className="wideLinks" aria-label={t('主导航','Navigation')}>
  <span className="products184">{link('membrane')}{link('capsule')}{link('neurasilk')}</span>
  <span className="services184">{link('partners')}{link('journal')}{link('commission','keyLink')}{link('private','account-link')}{lang}</span>
 </nav>
 <div className="smallLinks">{lang}<button ref={toggle} aria-label={t('菜单','Menu')} className="hamb" aria-expanded={opened} onClick={()=>setOpen(!opened)}><i/><i/></button></div>
 {opened&&<nav className="dropLinks" aria-label={t('站内导航','Site navigation')}>{sections.map(k=>link(k))}</nav>}</>:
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
 {logged&&<button className="toSilk" onClick={()=>go('membrane')}><Arrow turn={90}/>{t('探索第二次进化','Explore SecondEvolution')}</button>}
 </div>
}
