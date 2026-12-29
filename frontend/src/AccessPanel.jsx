import React from 'react'

function GoogleIcon(){
 return <svg viewBox="0 0 48 48" aria-hidden="true">
  <path fill="#EA4335" d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.85-6.85C35.9 2.38 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.22l7.98 6.19C12.43 13.72 17.74 9.5 24 9.5Z"/>
  <path fill="#4285F4" d="M46.98 24.55c0-1.57-.15-3.09-.38-4.55H24v9.02h12.94c-.58 2.96-2.26 5.48-4.78 7.18l7.73 6C44.4 38.02 46.98 31.84 46.98 24.55Z"/>
  <path fill="#FBBC05" d="M10.53 28.59a14.6 14.6 0 0 1 0-9.18l-7.98-6.19a24 24 0 0 0 0 21.56l7.98-6.19Z"/>
  <path fill="#34A853" d="M24 48c6.48 0 11.93-2.13 15.89-5.81l-7.73-6c-2.15 1.46-4.92 2.31-8.16 2.31-6.26 0-11.57-4.22-13.47-10.01l-7.98 6.19C6.51 42.62 14.62 48 24 48Z"/>
 </svg>
}
function PasskeyIcon(){
 return <svg viewBox="0 0 26 26" fill="none" stroke="currentColor" strokeWidth="1.65" strokeLinejoin="round" strokeLinecap="round" aria-hidden="true">
  <circle cx="9.5" cy="7.3" r="4.4"/>
  <path d="M13.2 15.7a11.4 11.4 0 0 0-3.7-.62C6 15.08 1.6 16.85 1.6 20V22h11.6"/>
  <path d="M22.1 15.6a4.3 4.3 0 1 0-4.36 0V22l2.18 2.1 2.45-2.42-1.55-1.73 1.55-1.7-1.4-1.58Z"/>
  <circle cx="19.95" cy="11.55" r="1.1" fill="currentColor" stroke="none"/>
 </svg>
}
export function AccessPanel({join,subject,lang,changeLanguage,closeAccess,useMode,art,t,authenticate,preview,working,error,retry}){
 React.useLayoutEffect(()=>{
  const panel=document.getElementById('access')
  if(!window.ResizeObserver)return
  const observer=new ResizeObserver(()=>{
   if(panel.open)document.body.style.setProperty('--access-height',panel.offsetHeight+'px')
  })
  observer.observe(panel)
  return ()=>{observer.disconnect();document.body.style.removeProperty('--access-height')}
 },[])
 return <div className="accessInner">
  <div className="accessBar">
   <button className="sw" onClick={changeLanguage} disabled={!!working} aria-label={t('Switch to English','切换至中文')}>{lang}</button>
   <button className="cross" aria-label={t('关闭','Close')} onClick={closeAccess}>×</button>
  </div>
  <h2 id="accessTitle" className="signature" tabIndex="-1"><span className="accessMark" dangerouslySetInnerHTML={{__html:art}}/><span className="accessID">ID</span></h2>
  {retry?<div className="accessOptions">
   <p className="requestReason" role="alert">{t('会员资料暂时无法载入，请重试。','Membership details could not be loaded. Please try again.')}</p>
   <button className="authChoice passkey" data-retry-membership="" onClick={retry}>{t('重新载入','Reload')}</button>
  </div>:<>
  <p className="requestReason">{subject||(join?t('注册后可查看 NeuraSilk、研究论文与标定安排。','Register to explore NeuraSilk, research and calibration.'):t('请使用注册时的方式登录。','Use the same method you used to register.'))}</p>
  <div className="accessModes" role="group" aria-label={t('会员身份','Membership')}>
   <button className="mode" aria-pressed={join} disabled={!!working} onClick={()=>useMode('join')}>{t('注册','Register')}</button>
   <button className="mode" aria-pressed={!join} disabled={!!working} onClick={()=>useMode('login')}>{t('登录','Sign in')}</button>
  </div>
  <div className="accessOptions" aria-busy={!!working} aria-describedby="authNote">
   <button className="authChoice google" data-provider="google" onClick={()=>authenticate('google')} disabled={!!working}>
    <GoogleIcon/><span>{working==='google'?t('正在连接 Google…','Connecting to Google…'):join?t('使用 Google 注册','Sign up with Google'):t('使用 Google 登录','Sign in with Google')}</span>
   </button>
   <button className="authChoice passkey" data-provider="passkey" onClick={()=>authenticate('passkey')} disabled={!!working}>
    <PasskeyIcon/><span>{working==='passkey'?t('请在设备上确认','Confirm on your device'):join?t('使用通行密钥注册','Sign up with a passkey'):t('使用通行密钥登录','Sign in with a passkey')}</span>
   </button>
  </div>
  <p id="authNote" role="status" className={error?'authError':''}>{error||(working==='passkey'?t('请在设备上确认。取消后可以重试。','Confirm on your device. You may cancel and retry.'):t('使用通行密钥时，请在您的设备上确认。','For passkeys, confirm on your device.'))}</p>
  </>}
  <button className="skipLogin" onClick={closeAccess}>{t('先读品牌理念','Read our philosophy first')}</button>
 </div>
}
