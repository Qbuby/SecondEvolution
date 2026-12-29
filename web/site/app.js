'use strict';
const $=s=>document.querySelector(s),every=s=>Array.from(document.querySelectorAll(s));
let en=false, canopy=0, inner=false;
const t=(zh,eng)=>en?eng:zh;
const coat=()=>t('天丝茧服','Cocoon');
const cut=()=>t(['全舱口','大舱口','小舱口'],['Panoramic','Extended','Compact'])[canopy];
const money=x=>(en?'CNY ':'¥')+(x*5000000).toLocaleString('en-US');
const qty=$('#qty'),brief=$('#brief'),form=$('#request'),review=$('.review');
const visibleMotion=()=>!window.matchMedia('(prefers-reduced-motion: reduce)').matches;
function go(el){el.scrollIntoView({behavior:visibleMotion()?'smooth':'auto',block:'start'})}
function applyLanguage(){
 const lang=t('zh-CN','en');
 document.documentElement.lang=lang;
 document.title='SecondEvolution · 第二次进化';
 every('[data-locale]').forEach(b=>b.setAttribute('aria-pressed',b.dataset.locale===lang));
 for(const [key,property] of [['alt','alt'],['aria','aria-label'],['placeholder','placeholder']]){
  every('[data-'+key+']').forEach(el=>{
   if(!el.hasAttribute('data-base'))el.dataset.base=el.getAttribute(property);
   el.setAttribute(property,t(el.dataset.base,el.getAttribute('data-'+key)))
  })
 }
 $('#price').textContent=money(1);$('#status').textContent='';
 updateVisual();calc();toggleText()
}
function updateVisual(){
 const fig=$('.frame');
 fig.dataset.picture=inner?'3':String(canopy);
 fig.setAttribute('aria-label',inner?t('生命舱内舱','Life Capsule interior'):coat()+' · '+cut());
 every('[data-canopy]').forEach(b=>b.setAttribute('aria-pressed',+b.dataset.canopy===canopy));
 $('#interior').setAttribute('aria-pressed',inner);
 $('#viewlabel').textContent=inner?t('返回全貌','View capsule'):t('查看内舱','View interior');
 $('#choice').textContent=coat()+'  ·  '+t('生命舱','Life Capsule')+'  /  '+cut();
 if(!review.hidden)showSummary()
}
function toggleText(){
 $('#bespoke').setAttribute('aria-expanded',!brief.hidden);
 $('#actiontext').textContent=brief.hidden?t('私人定制','Bespoke'):t('收起定制','Close brief')
}
function calc(){
 const v=qty.valueAsNumber;
 const ok=Number.isSafeInteger(v)&&v>0&&Number.isSafeInteger(v*5000000);
 qty.setCustomValidity(ok?'':t('请填写有效的整数套数。','Enter a valid whole number.'));
 $('#total').textContent=ok?money(v):'—';
 $('[data-inc="-1"]').disabled=!ok||v<2;
 if(!review.hidden){if(ok)showSummary();else showForm(false)}
 return ok
}
function showSummary(){
 const v=qty.valueAsNumber;
 const titles=t(['称呼','城市','联系方式','定制偏好'],['Name','City','Contact','Preferences']);
 const fields=['client','city','contact','notes'].map((k,i)=>{const f=form.elements[k].value.trim();return f?titles[i]+'  /  '+f:''}).filter(Boolean);
 const values=['SecondEvolution    /    '+t('私人定制意向单','Bespoke brief'),'',
 coat()+'  ·  '+t('概念产品','Product concept'),t('生命舱','Life Capsule')+'  /  '+cut(),
 t('全套单价','Unit price')+'  /  '+money(1),t('套数','Quantity')+'  /  '+v,t('参考总额','Estimated total')+'  /  '+money(v),'',...fields,'',
 t('仅记录定制意向，未提交订单或付款。','A record of preferences only. No order or payment has been submitted.')];
 $('#summary').textContent=values.join('\n');
 $('#status').textContent=''
}
function showForm(focus){
 review.hidden=true;form.hidden=false;
 if(focus)form.elements.client.focus({preventScroll:true})
}
every('[data-locale]').forEach(b=>b.onclick=()=>{
 const next=b.dataset.locale==='en';if(next===en)return;
 const ref=every('main section').find(s=>s.getBoundingClientRect().bottom>innerHeight/3);
 const top=ref?ref.getBoundingClientRect().top:0;
 en=next;applyLanguage();refreshTitle();
 if(ref)window.scrollBy(0,ref.getBoundingClientRect().top-top)
});
every('[data-scroll]').forEach(b=>b.onclick=()=>go(document.getElementById(b.dataset.scroll==='opening'&&!$('#library').hidden?'library':b.dataset.scroll)));
every('[data-canopy]').forEach(b=>b.onclick=()=>{
 canopy=+b.dataset.canopy;inner=false;updateVisual();
});
$('#interior').onclick=()=>{inner=!inner;updateVisual()};
$('#bespoke').onclick=()=>{
 brief.hidden=!brief.hidden;toggleText();
 if(!brief.hidden){
  calc();$('#bespoke-title').focus({preventScroll:true});go(brief)
 }else go($('#capsule'))
};
qty.oninput=calc;
every('[data-inc]').forEach(b=>b.onclick=()=>{
 const last=Number(qty.value);
 qty.value=Number.isSafeInteger(last)&&last>0?Math.max(1,last+Number(b.dataset.inc)):1;
 calc()
});
form.onsubmit=e=>{
 e.preventDefault();if(!calc()){qty.reportValidity();return}
 showSummary();form.hidden=true;review.hidden=false;
 $('#summary').focus({preventScroll:true});go(brief)
};
$('#edit').onclick=()=>{showForm(true);go(brief)};
$('#save').onclick=()=>{
 const a=document.createElement('a');
 const url=URL.createObjectURL(new Blob(['\uFEFF'+$('#summary').textContent],{type:'text/plain;charset=utf-8'}));
 a.href=url;a.download='SecondEvolution-'+t('天丝茧服-定制意向单','Cocoon-Bespoke')+'.txt';document.body.appendChild(a);a.click();a.remove();setTimeout(()=>URL.revokeObjectURL(url),6000);
 $('#status').textContent=t('如未开始下载，请复制意向单。','If the download does not start, use Copy.')
};
$('#copy').onclick=async()=>{
 let ok=false;
 try{await navigator.clipboard.writeText($('#summary').textContent);ok=true}
 catch(_){const range=document.createRange(),sel=window.getSelection();range.selectNodeContents($('#summary'));sel.removeAllRanges();sel.addRange(range);try{ok=document.execCommand('copy')}catch(_){}}
 $('#status').textContent=ok?t('已复制意向单。','Brief copied.'):t('已选中文本，请手动复制。','Text selected. Please copy manually.')
};

const publication=$('#library'),mainProduct=$('#product'),menu=$('.menutoggle'),tabNames=['partners','press','research'];
const pageRoute=()=>location.hash.slice(1);
function flipMenu(state){
 menu.setAttribute('aria-expanded',state?'true':'false');
 document.body.classList.toggle('nav-open',state);
}
menu.onclick=()=>flipMenu(menu.getAttribute('aria-expanded')!=='true');
document.addEventListener('keydown',ev=>{
 if(ev.key==='Escape'&&menu.getAttribute('aria-expanded')==='true'){flipMenu(false);menu.focus()}
});
document.addEventListener('click',ev=>{if(!menu.contains(ev.target))flipMenu(false)});
document.addEventListener('focusin',ev=>{if(!ev.target.closest('.head-actions'))flipMenu(false)});
function refreshTitle(){
 const n=tabNames.indexOf(pageRoute());
 if(n>=0)document.title='SecondEvolution · 第二次进化';
 else document.title='SecondEvolution · 第二次进化'
}
function renderEdition(focus){
 const view=pageRoute(), publications=tabNames.includes(view), journal=publications&&view!=='partners';
 flipMenu(false);
 document.documentElement.dataset.view=publications?view:'home';
 mainProduct.hidden=publications;
 publication.hidden=!publications;
 $('.consult').hidden=publications;$('.to-silk').hidden=!publications;
 if(publications){
   if(!$('#index-art').hasAttribute('src'))$('#index-art').src=$('#textile-art').src;
   every('[data-items]').forEach(el=>el.hidden=el.dataset.items!==view)
 }
 every('[data-to],[data-list]').forEach(a=>{
  if(publications&&((a.dataset.to||a.dataset.list)===view||(journal&&a.dataset.to==='journal')))a.setAttribute('aria-current','page');
  else a.removeAttribute('aria-current');
 });
 refreshTitle();
 if(publications){
   if(focus)$('#edition-title').focus({preventScroll:true});
   window.scrollTo(0,0)
 }else if(view==='neurasilk'){
   if(focus){$('#material-title').tabIndex=-1;$('#material-title').focus({preventScroll:true})}
   $('#neurasilk').scrollIntoView()
 }else if(view==='home'||focus){
   window.scrollTo(0,0)
 }
}
window.addEventListener('hashchange',()=>renderEdition(true));
every('a[href^="#"]').forEach(a=>a.addEventListener('click',event=>{
 if(event.ctrlKey||event.metaKey||event.shiftKey||event.altKey)return;
 if(a.hash===location.hash){event.preventDefault();renderEdition(true)}
}));
applyLanguage();
renderEdition(false);

/* Concept film */
(()=>{
 const bg=$('#motion'),hero=$('#opening'),narrow=matchMedia('(max-width:760px) and (min-height:541px)');
 let movieURL,hasFallback=false;
 const data=id=>document.getElementById(id);
 function source(id,type){
   return {"original-reel":"/video/n11-reel.mp4","alternate-reel":"/video/n11-reel.webm"}[id]
 }
 function attach(alternative){
   hasFallback=alternative;
   const previous=movieURL;
   movieURL=alternative?source('alternate-reel','video/webm'):source('original-reel','video/mp4');
   bg.src=movieURL;
   if(previous)URL.revokeObjectURL(previous);
 }
 function playHero(){
   if(document.hidden||mainProduct.hidden||bg.hidden)return;
   if(bg.paused)bg.play().catch(()=>{});
 }
 function focusShot(){
   const time=bg.currentTime;
   const pos=narrow.matches
     ? time<4?58:time<8.38?62-Math.max(0,Math.min(1,(time-6.1)/1.35))*12:time<12.28?50+Math.max(0,Math.min(1,(time-10.25)/.95))*33:time<16.625?62:time<17.96?64:79-Math.max(0,time-18)*2.4
     : time<4?30:time<8.38?32:time<12.28?42+Math.max(0,Math.min(1,(time-10.25)/.95))*31:time<16.625?32:time<17.96?35:64;
   const framing=pos.toFixed(1)+'% 39%';
   if(bg.dataset.framing!==framing){bg.dataset.framing=framing;bg.style.objectPosition=framing}
 }
 function clock(){
   if(bg.currentTime>=21.75 && !bg.seeking){bg.currentTime=0}
   focusShot()
 }
 bg.muted=true;
 const backdrop=bg.parentElement;
 backdrop.style.backgroundImage='url("'+bg.poster+'")';
 bg.addEventListener('playing',()=>{backdrop.classList.add('started');backdrop.style.backgroundImage='none'}, {once:true});
 bg.addEventListener('timeupdate',clock);
 if(bg.requestVideoFrameCallback){
   const step=()=>{clock();bg.requestVideoFrameCallback(step)};
   bg.requestVideoFrameCallback(step)
 }else{
   let raf;
   function update(){clock();if(!bg.paused)raf=requestAnimationFrame(update)}
   bg.addEventListener('playing',()=>{cancelAnimationFrame(raf);update()})
 }
 addEventListener('resize',focusShot);

 document.addEventListener('visibilitychange',playHero);
 window.addEventListener('pageshow',playHero);
 window.addEventListener('hashchange',playHero);
 document.addEventListener('pointerdown',playHero,{passive:true});
 document.addEventListener('keydown',playHero);
 if('IntersectionObserver' in window){
   const io=new IntersectionObserver(entries=>{if(entries.some(entry=>entry.isIntersecting))playHero()});
   io.observe(hero)
 }
 bg.onerror=()=>{
   if(!hasFallback){attach(true);playHero()}
   else{backdrop.style.backgroundImage='none';bg.hidden=true;$('#still').hidden=false}
 };
 focusShot();
 attach(!bg.canPlayType('video/mp4; codecs="avc1.64001F"') && !!bg.canPlayType('video/webm; codecs="vp9"'));
 playHero()
})();
