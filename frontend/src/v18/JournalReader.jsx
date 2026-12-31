import React,{useState} from 'react'
import './journal-reader.css'
const bi=(v,en)=>v&&(typeof v==='string'?JSON.parse(v||'{}')[en?'en':'zh']||'':(v[en?'en':'zh']||v.zh||''))||''

const topics=[
 ['all','全部','All disciplines'],
 ['life','生命科学','Life sciences'],
 ['neuro','神经科学','Neuroscience'],
 ['bci','脑机接口','Brain–computer interfaces'],
 ['ai','人工智能','Artificial intelligence']
]
function Arrow(){
 return <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.1" aria-hidden="true"><path d="M5 19 19 5M7 5h12v12"/></svg>
}
export function JournalSection({t,en,papers=[],initialTopic=history.state?.discipline}){
 const [topic,setTopic]=useState(topics.some(x=>x[0]===initialTopic)?initialTopic:'all')
 const [order,setOrder]=useState('recent')
 const [year,setYear]=useState('all')
 const [term,setTerm]=useState('')
 const [limit,setLimit]=useState(12)
 const [open,setOpen]=useState('first')
 const zh=!en
 const norm=s=>s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g,'').replace(/[–—‐-]/g,' ')
 const years=[...new Set(papers.map(p=>p.year))].sort((a,b)=>b-a)
 const search=norm(term.trim()).replace(/\s+/g,' ')
 const matches=papers.filter(p=>norm([bi(p.title,en),p.author,p.journal,p.doi||''].join(' ')).includes(search))
 const inScope=matches.filter(p=>year==='all'||String(p.year)===year)
 const count=k=>inScope.filter(p=>k==='all'||p.topic===k).length
 const stamp=p=>p.date||String(p.year)
 const filtered=inScope.filter(p=>topic==='all'||p.topic===topic).sort((a,b)=>(order==='recent'?-1:1)*stamp(a).localeCompare(stamp(b)))
 function change(set,val){set(val);setLimit(12);setOpen('first');if(scrollY>100)window.scrollTo({top:0,behavior:'instant'})}
 return <div className="editorial seReader researchPage edJournal">
  <div className="edMast"><h1>{t('前沿研究','Research')}</h1></div>
  <div className="rfSpread">
   <aside className="rfAside">
    <nav aria-label={t('研究领域','Research disciplines')}>
     {topics.map(([key,cn,en])=><button key={key} type="button" aria-pressed={topic===key} onClick={()=>change(setTopic,key)}><span>{t(cn,en)}</span><span>{count(key)}</span></button>)}
    </nav>
    <label className="rfSearch"><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" strokeWidth="1.3" aria-hidden="true"><circle cx="10" cy="10" r="7"/><path d="m15 15 6 6"/></svg>
     <input type="search" value={term} placeholder={t('标题、作者、期刊或 DOI','Title, author, journal or DOI')} aria-label={t('检索论文','Search papers')} onChange={e=>change(setTerm,e.target.value)}/></label>
   </aside>
   <section className="rfMain" aria-label={t('论文','Papers')}>
    <div className="rfIndexBar">
     <span role="status">{filtered.length} {t('篇论文',filtered.length===1?'paper':'papers')}</span>
     <label><select className="rfYear" aria-label={t('发表年份','Publication year')} value={year} onChange={e=>change(setYear,e.target.value)}><option value="all">{t('全部年份','All years')}</option>{years.map(y=><option value={y} key={y}>{y} · {matches.filter(p=>(topic==='all'||p.topic===topic)&&p.year===y).length}</option>)}</select></label>
     <label><select className="rfSort" aria-label={t('排序','Sort')} value={order} onChange={e=>change(setOrder,e.target.value)}><option value="recent">{t('最新发表','Newest first')}</option><option value="oldest">{t('最早发表','Oldest first')}</option></select></label>
    </div>
    <div className="rfList">
     {filtered.slice(0,limit).map((p,i)=>{
      const expanded=open==='first'?i===0:open===p.id
      return <article key={p.id} className="rfRecord">
       <div className="rfMeta"><span>{p.journal}</span><time dateTime={stamp(p)}>{p.date?new Date(p.date+'T00:00:00Z').toLocaleDateString(zh?'zh-CN':'en-GB',{month:'short',day:'numeric',year:'numeric',timeZone:'UTC'}):p.year}</time>{topic==='all'&&<span className="rfDiscipline">{t(...(topics.find(row=>row[0]===p.topic)||topics[0]).slice(1))}</span>}</div>
       <a className="rfTitle" href={p.url} target="_blank" rel="noopener noreferrer"><h2>{bi(p.title,en)}</h2><Arrow/></a>
       {zh&&bi(p.title,true)&&bi(p.title,true)!==bi(p.title,en)&&<p className="rfOriginal" lang="en">{bi(p.title,true)}</p>}
       <div className="rfLine"><span className="rfAuthor">{p.author}</span><button className="rfToggle" aria-expanded={expanded} aria-controls={'abs-'+p.id} onClick={()=>setOpen(expanded?'':p.id)}>{t('摘要','Abstract')}<span aria-hidden="true">{expanded?'−':'+'}</span></button></div>
       <div className="rfAbstract" id={'abs-'+p.id} hidden={!expanded}><p>{bi(p.abstract,en)}</p><div><span>{t('据原文摘要编译','Condensed from the original abstract')}</span><a href={p.url} target="_blank" rel="noopener noreferrer">{t('查看原文','View paper')} ↗</a></div></div>
      </article>})}
     {!filtered.length&&<div className="rfEmpty">{t('没有符合条件的论文。','No papers match your search.')} <button onClick={()=>{change(setTopic,'all');setYear('all');setTerm('')}}>{t('清除筛选','Clear filters')}</button></div>}
     {filtered.length>limit&&<button type="button" className="rfMore" onClick={()=>setLimit(n=>n+12)}>{t('更多论文','Show more')}　+　{limit} / {filtered.length}</button>}
    </div>
   </section>
  </div>
 </div>
}
