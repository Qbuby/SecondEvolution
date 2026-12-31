import React,{useRef,useEffect} from 'react'
import land from './earth.json'
export function Globe({focus,locations,places}){
 const canvas=useRef(null),position=useRef([focus.lon,focus.lat])
 useEffect(()=>{
  const el=canvas.current,ctx=el.getContext('2d')
  const [a,b]=position.current, dx=(focus.lon-a+540)%360-180,dy=focus.lat-b
  const rad=Math.PI/180, reduced=matchMedia('(prefers-reduced-motion:reduce)').matches
  let frame
  function paint(lon,lat){
   const w=el.width,R=w*.414
   ctx.setTransform(1,0,0,1,w/2,w/2);ctx.clearRect(-w/2,-w/2,w,w)
   const sin=Math.sin(lat*rad),cos=Math.cos(lat*rad)
   function point(x,y){
    const u=(x-lon)*rad,v=y*rad,p=Math.cos(v)*Math.cos(u),q=Math.sin(v)
    return [R*Math.cos(v)*Math.sin(u),R*(sin*p-cos*q),cos*p+sin*q]
   }
   function circle(x,y,r,ink,width){
    ctx.beginPath();ctx.arc(x,y,r,0,2*Math.PI)
    if(width){ctx.strokeStyle=ink;ctx.lineWidth=width;ctx.stroke()}
    else{ctx.fillStyle=ink;ctx.fill()}
   }
   const g=ctx.createRadialGradient(-R*.32,-R*.47,.04*R,0,0,R)
   g.addColorStop(0,'#38424a');g.addColorStop(.69,'#182029');g.addColorStop(.98,'#091015');g.addColorStop(1,'#52616b')
   circle(0,0,R,g);circle(0,0,R*1.07,'#e3caa14a',1);circle(0,0,R*1.16,'#e3caa12b',1)
   ctx.fillStyle='#d7c9b1aa'
   for(let i=0;i<360;i+=2){ctx.save();ctx.rotate(i*rad);ctx.fillRect(0,R*1.093,1.1,R*(i%10?.012:.035));ctx.restore()}
   ctx.beginPath()
   for(let j=-180;j<180;j+=15)for(const horizontal of [true,false]){
    if(horizontal&&Math.abs(j)>90)continue
    let pen=false
    for(let k=-180;k<=180;k+=3){
     if(!horizontal&&Math.abs(k)>90)continue
     const [x,y,z]=horizontal?point(k,j):point(j,k)
     if(z>0){if(pen)ctx.lineTo(x,y);else ctx.moveTo(x,y)}
     pen=z>0
    }
   }
   ctx.lineWidth=1;ctx.strokeStyle='#b0c6dc2a';ctx.stroke()
   ctx.fillStyle='#dfdacccc';ctx.beginPath()
   for(let k=0;k<land.length;k+=2){
    const [x,y,z]=point(land[k],land[k+1])
    if(z>0){const r=R*.007*(.45+.55*z);ctx.moveTo(x+r,y);ctx.arc(x,y,r,0,2*Math.PI)}
   }
   ctx.fill()
   for(const place of (Array.isArray(locations)?locations:Array.isArray(places)?places:[])){
    let [x,y,z]=point(place.lon,place.lat)
    if(z<=0)continue
    if(place.id===focus.id){
     ctx.shadowColor='#e4aa57';ctx.shadowBlur=24
     circle(x,y,.019*R,'#fff1c8');circle(x,y,.044*R,'#f1d698',2.1);ctx.shadowBlur=0
    }else circle(x,y,.01*R,'#e1c08d')
   }
  }
  const start=performance.now()
  function step(now){
   const k=reduced||(!dx&&!dy)?1:Math.max(0,Math.min(1,(now-start)/760)),q=k*k*(3-2*k)
   position.current=[a+dx*q,b+dy*q]
   paint(...position.current)
   if(k<1)frame=requestAnimationFrame(step)
   else position.current=[focus.lon,focus.lat]
  }
  step(start);return()=>cancelAnimationFrame(frame)
 },[focus])
 return <canvas width="970" height="970" ref={canvas} className="ncGlobe" aria-hidden="true"/>
}


export {Globe as default}
