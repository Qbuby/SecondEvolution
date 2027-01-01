import React,{useState,useRef,useLayoutEffect} from 'react'
import {mediaURL} from './api.js'
import {Calibration,Fees} from './Calibration.jsx'
import {Editorial} from './Editorial.jsx'
import './collection.css'
export {House} from './House.jsx'
const num=i=>String(i).padStart(2,'0')
function Sequence({t,go,content}){
 const images={commission:mediaURL('commission'),cocoon:mediaURL('cocoon'),neurasilk:mediaURL('neurasilk'),canopies:mediaURL('canopies')}
 const wrap=useRef(null)
 const [focus,set]=useState(0)
 const story=[
 ['01','NeuraSilk',t('全身穿戴式脑机接口','A full-body brain–computer interface'),t('NeuraSilk 与全维神经生命舱共同构成一套个人训练设备。穿戴者在舱内训练，贴身电极同步记录头皮脑电和体表电位。','NeuraSilk and the Omnidimensional Neural Life Capsule form a personal training system. Textile electrodes are designed to record scalp EEG and body surface potentials together.'),images.commission,t('NeuraSilk 头部概念图，黑色面罩与银白织物相接。','Concept detail of the black visor set into the silver fabric.')],
 ['02',t('从头部到指尖','From head to fingertip'),t('全身视图','Full-body view'),t('从头皮到指尖，每处电极的位置都要随穿戴者的身体轮廓调整。肘部弯曲、手指舒展时，接触面仍需贴合皮肤。','Electrode placement follows the contours of the wearer, from scalp to fingertips. Each contact must stay close to the skin as the elbow bends and the fingers extend.'),images.cocoon,t('NeuraSilk 全身覆盖与侧卧姿态示意','Full-length side view of the NeuraSilk concept.')]]
 const jump=n=>{const target=wrap.current.querySelectorAll('.look')[n];target?.scrollIntoView({behavior:matchMedia('(prefers-reduced-motion:reduce)').matches?'instant':'smooth'})}
 useLayoutEffect(()=>{
 const rows=wrap.current.querySelectorAll('.look')
 const obs=new IntersectionObserver(es=>{for(const e of es)if(e.isIntersecting)set(+e.target.dataset.seq)},{rootMargin:'-35% 0px -35% 0px'})
 rows.forEach(x=>obs.observe(x));return()=>obs.disconnect()
 },[])
 return <section ref={wrap} data-location="neurasilk" className="lookbook">
 <div className="lookArt">{story.map(([n,h,s,p,url,alt],i)=><img key={n} className={focus===i?'show':''} src={url} alt={alt} aria-hidden={focus!==i}/>)}</div>
 {story.map(([n,h,s,p,url,alt],i)=><section key={n} data-seq={i} className="look">
 <div><div className="overline">0{i+1}　 /　 {t('概念产品','Concept')}</div>
 <h2>{h}</h2><h3>{s}</h3><p>{p}</p>
 <button className="under14" onClick={()=>i?document.getElementById('sensors').scrollIntoView():jump(1)}>{i?t('查看贴身层','Explore the inner layer'):t('全身视图','Full-body view')}　↓</button>
 {!i&&<button className="aux14" onClick={()=>go('capsule')}>{t('全维神经生命舱','View the capsule')}　↘</button>}</div>
 <img className="portable" src={url} alt={alt}/></section>)}
 </section>
}
function Fabric({t,go,content,en}){
 const p=content?.product||{},ns=p.neurasilk||{},tr=o=>(o&&(o[en?'en':'zh']||o.zh||''))||''
 const images={neurasilk:mediaURL('neurasilk')}
 const [zone,set]=useState(0)
 const items=[
 [t('电极阵列','Electrode array'),t('头部电极用于采集头皮脑电。躯干与四肢的电极用于记录体表电位。','Scalp electrodes are designed to capture EEG. Those at the torso and limbs record electrical potentials at the skin.')],
 [t('柔性电路','Flexible circuits'),t('在贴身层，导电细线连接各处电极。线路随织物弯曲，靠近关节处的弯折余量是设计重点。','Fine conductors connect electrodes within the lining. The design allows room for each path to bend where the fabric crosses a joint.')],
 [t('训练研究','Training research'),t('同一个人尝试不同训练时，哪些变化会反复出现？我们计划用个人模型对照相同条件下的脑电节律与体表电位。反馈方式仍在研究中。','Which changes recur across sessions? Our research compares a person’s EEG rhythms and surface potentials under similar conditions. Feedback methods remain under study.')]]
 return <section className="fabric14" id="sensors" data-detail={zone}>
 <div className="fabricArt"><img key={zone} src={images.neurasilk}  alt={t('贴身层电极与柔性线路概念图','Concept detail of textile electrodes and flexible circuits')}/> {zone!==2&&<div className={'callout14 c'+zone} aria-hidden="true"><i/>{items[zone][0]}</div>}<small>{t('结构示意','Concept illustration')}　 /　 0{zone+1}</small></div>
 <div className="fabricBody"><div className="overline">03　 /　 {t('贴身层','Inner layer')}</div><h2>{tr(ns.techCount)||'720+'}</h2>
 <h3>{t('生命神经感触器','Neural sensors')}</h3><small>{t('设计目标。实际数量与独立采集通道数待核定。','Design target. Sensor and channel counts are subject to verification.')}</small>
 <div className="rail14">{items.map(([s],i)=><button key={i} aria-pressed={zone===i} onClick={()=>set(i)}>{s}</button>)}</div>
 <p aria-live="polite">{items[zone][1]}</p>
 <button className="under14" onClick={()=>go('papers')}>{t('织物脑电电极研究','Textile EEG research')}　↗</button></div>
 </section>
}
export function Pod({t,n,content}){return <div className="frame" key={n} data-picture={n}><img src={mediaURL('canopies')} alt={t(['全景舱口','宽幅舱口','环形舱口','舱内视图'],['Panoramic','Wide','Circular','Interior'])[n]}/></div>}
const fmt = n => Number(n||0).toLocaleString('en-US')
function Product(d){
 const {t,en,go,canopy,setCanopy,owner,session,content}=d
 const p=content?.product||{},cp=p.capsule||{},ns=p.neurasilk||{},cal=p.calibration||{},tr=o=>(o&&(o[en?'en':'zh']||o.zh||''))||''
 const images={canopies:mediaURL('canopies'),cocoon:mediaURL('cocoon'),commission:mediaURL('commission'),neurasilk:mediaURL('neurasilk')},sensor=tr(ns.techCount)||'720+'
 const [inside,toggle]=useState(false),[view,show]=useState(canopy)
 const chosen=owner?session.canopy:canopy
 const caps=t(['全景舱口','宽幅舱口','环形舱口'],['Panoramic','Wide','Circular'])
 const name=t('全维神经生命舱','Omnidimensional Neural Life Capsule')
 const target=owner?'visit':'baseline'
 return <div className="collection">
 <Sequence {...d}/><Fabric {...d}/>
 <section data-location="capsule" className="room14"><div className="interior13"><Pod t={t} n={3} content={content}/></div><div className="roomTitle13"><div className="overline">04　 /　 {t('舱内视图','Interior')}</div><h2>{name}</h2>
 <p>{t('穿上 NeuraSilk，在舱内进行个人训练。','A personal space for training in NeuraSilk.')}</p>
 <button className="under14" onClick={()=>document.getElementById('shell14').scrollIntoView()}>{t('查看舱口配置','Explore canopies')}　↓</button></div></section>
 <section className="install14" id="shell14"><div className="podDisplay">
 <Pod t={t} n={inside?3:view} content={content}/>
 <div className="rail14">{[2,1,0].map(n=><button key={n} aria-pressed={view===n} onClick={()=>{toggle(false);show(n);if(!owner)setCanopy(n)}}>{caps[n]}</button>)}<button aria-pressed={inside} onClick={()=>toggle(!inside)}>{inside?t('返回外观','Exterior'):t('查看舱内','Interior')}</button></div></div>
 <div className="podDetails"><div className="overline">NeuraSilk　 /　 {t('设备设计','Design')}</div><h2>{inside?t('舱内空间','Inside the capsule'):caps[view]}</h2>
 <p>{t('按当前设计，训练记录在舱内加密保存。用于个人模型前，我们会逐次征得您的同意。','The design stores encrypted records locally in the capsule. Use in a personal model requires separate consent.')}</p>
 <details><summary>{t('舱内空间与安装','Space and installation')}</summary><p>{t('侧卧与翻身所需的肩、髋、膝部空间尚待实测。图为设计示意。下单前需核定舱内净宽、舱盖开启高度、入户通道及供电条件。','Room to turn at the shoulders, hips and knees is subject to measurement. Interior clearance, canopy travel, access and electrical requirements need confirmation before ordering.')}</p></details>
 <details><summary>{t('首次入舱须知','First session')}</summary><p>{t('首次入舱前，团队会协助您穿好 NeuraSilk，确认电极位置。您将先熟悉如何进出舱、开始训练和随时中止。具体操作以最终设备说明为准。','Before your first session the team reviews garment fit, entry, exit and how to stop a session with you.')}</p></details>
 <button className="under14" onClick={()=>go('commission')}>{owner?t('查看原订单配置','Review ordered configuration'):t('查看所选配置与价格','Review configuration and price')}　↓</button></div></section>
 <section className="offer14" data-location="commission">
 <div className="suite14"><Pod t={t} n={chosen} content={content}/><span>{t('您选择的配置','Your configuration')}　 /　 {caps[chosen]}</span></div>
 <div className="quote14"><div className="overline">NeuraSilk　 /　 {t('整套设备价格','Equipment set')}</div>
 <h2><small>US$</small> {(p.priceUSD||0).toLocaleString('en-US')}</h2>
 <p>{t('含 NeuraSilk 与全维神经生命舱。','Includes NeuraSilk and the Omnidimensional Neural Life Capsule.')}</p>
 <div className="split14"><span>{t('按实时汇率折算','Converted at live rates')}</span><span>{p.priceCNY?((en?'≈ CNY ':'≈ 人民币 ')+fmt(p.priceCNY)+(en?'':' 元')):''}{p.priceBTC?(p.priceCNY?' · ':'')+('≈ '+Number(p.priceBTC).toLocaleString('en-US',{minimumFractionDigits:2,maximumFractionDigits:4})+' BTC'):''}</span></div>
 <div className="split14"><span>{t('设备定金','Deposit')}　{(p.depositPercent||10)}%</span><span>CNY {fmt(Math.round((p.priceCNY||0)*(p.depositPercent||10)/100))}</span></div><div className="split14"><span>{t('抵扣后余款','Balance')}</span><span>CNY {fmt((p.priceCNY||0)-Math.round((p.priceCNY||0)*(p.depositPercent||10)/100))}</span></div>
 <Fees t={t} content={d.content} en={d.en}/>
 <p>{tr(d.content?.product?.calibration?.deliveryIntro)||t('定金到账后，标定团队将与您商定地点和日期，为您预约医院。检查项目由院方确定。','Once your deposit clears, our team will discuss dates and locations with you, then arrange the hospital visit. The hospital determines the examinations.')}</p>
 <button className="primary14" onClick={()=>go(target)}>{owner?t('查看到访进度','View visit status'):t('神经图谱标定','Neural Map Calibration')}　↗</button>
 <button className="aux14" onClick={()=>owner?go('deposit'):document.getElementById('shell14').scrollIntoView()}>{owner?t('定金明细','Deposit'):t('更改舱口','Change canopy')}</button></div>
 </section><div className="end14"><span>SecondEvolution</span><button onClick={()=>go('home')}>{t('回到首页','Home')}　↑</button></div></div>
}
export function Exhibit(d){
 if(['baseline','contact','deposit','visit'].includes(d.page))return <Calibration key={d.page} {...d}/>
 if(['partners','journal','papers'].includes(d.page))return <Editorial key={d.page} {...d}/>
 return <Product {...d}/>
}
