// Two explicit Vite modes. A missing backend must never result in a preview identity.
export const previewAuth=false
const previews=new Map()
export const hasPreview=()=>previews.size>0
export function authMessage(reason,t){
 const messages={
  empty:['尚未找到该登录方式的会员身份，请先注册。','No membership for this sign-in method yet. Please register.'],
  exists:['该登录方式已注册，请切换至登录。','This sign-in method is already registered. Please sign in.'],
  unsupported:['此浏览器无法使用通行密钥。请更换浏览器或使用 Google。','Passkeys are unavailable here. Try another browser or use Google.'],
  canceled:['验证未完成，您可以重试。','Sign-in was not completed. Please try again.'],
  unavailable:['暂时无法连接会员服务，请稍后重试。','Membership services are unavailable. Please try again later.'],
  failed:['身份验证未通过，请重试或选择其他方式。','We could not verify your identity. Retry or use another method.'],
  logout:['未能退出，请重试。','Sign-out failed. Please retry.'],
 }
 return t(...(messages[reason]||messages.failed))
}
const stop=reason=>{throw new Error(reason)}
function previewMember(method,join){
 const existing=previews.get(method)
 if(existing&&join)stop('exists')
 if(!existing&&!join)stop('empty')
 if(existing)return existing
 const id=Array.from(crypto.getRandomValues(new Uint8Array(16)),i=>i.toString(16).padStart(2,'0')).join('').toUpperCase()
 const user={id,tier:'registered',displayName:method==='google'?'Alex Chen':'Camille Laurent',profile:null,canopy:0}
 previews.set(method,user)
 return user
}
async function api(path,signal,body){
 const r=await fetch('/api/v1/'+(path==='me'?'me':path),{method:body?'POST':'GET',credentials:'same-origin',mode:'same-origin',redirect:'error',cache:'no-store',signal,
  headers:body?{'Content-Type':'application/json','X-SE-Request':'web'}:{},body:body?JSON.stringify(body):undefined})
 if(path==='me'&&r.status===401)return null
 if(!r.ok){stop(r.status>=500?'unavailable':'failed')}
 if(r.status===204)return null
 if(!r.headers.get('content-type')?.includes('application/json')){stop('unavailable')}
 return r.json()
}
export async function currentMember(signal){
 const m=await api('me',signal)
 if(m===null)return null
 const me=m.me||m
 const id=typeof me.id==='string'?me.id.toUpperCase():''
 if(!/^[A-F0-9]{32}$/.test(id)||!['registered','bespoke'].includes(me.tier))stop('failed')
 const owner=me.tier==='bespoke'
 if(owner&&![0,1,2].includes(me.canopy))stop('failed')
 return {id,tier:me.tier,displayName:typeof me.displayName==='string'&&me.displayName.trim()?me.displayName.trim().slice(0,56):'SE · '+id.slice(0,8),
   profile:null,canopy:owner?me.canopy:0,calibration:owner?(me.calibration||{status:'awaitingContact',preferences:null}):null}
}
async function google(intent,route,locale,signal){
 // Only navigate to Google's canonical authorization endpoint. The Go server retains state and PKCE.
 const {authorizationUrl}=await api('auth/google/start',signal,{intent,route,locale})
 const dest=new URL(authorizationUrl)
 if(dest.origin!=='https://accounts.google.com'||dest.pathname!=='/o/oauth2/v2/auth'||dest.username||dest.password||dest.searchParams.get('response_type')!=='code'||!dest.searchParams.get('state'))stop('failed')
 signal.throwIfAborted()
 window.location.assign(dest.href)
 return null
}

function from64(value){
 const bin=atob(value.replace(/-/g,'+').replace(/_/g,'/'))
 return Uint8Array.from(bin,c=>c.charCodeAt(0))
}
function to64(value){
 return btoa(Array.from(new Uint8Array(value),b=>String.fromCharCode(b)).join('')).replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,'')
}
function passkeyOptions(json,register){
 const parser=register?PublicKeyCredential.parseCreationOptionsFromJSON:PublicKeyCredential.parseRequestOptionsFromJSON
 if(parser)return parser.call(PublicKeyCredential,json)
 const publicKey={...json,challenge:from64(json.challenge)}
 if(register)publicKey.user={...json.user,id:from64(json.user.id)}
 for(const key of ['allowCredentials','excludeCredentials']){
  if(json[key])publicKey[key]=json[key].map(c=>({...c,id:from64(c.id)}))
 }
 return publicKey
}
function serialize(key){
 if(key.toJSON)return key.toJSON()
 const r=key.response,response={clientDataJSON:to64(r.clientDataJSON)}
 if(r.attestationObject){
   response.attestationObject=to64(r.attestationObject)
   if(r.getTransports)response.transports=r.getTransports()
 }else{
   response.authenticatorData=to64(r.authenticatorData)
   response.signature=to64(r.signature)
   response.userHandle=r.userHandle?to64(r.userHandle):null
 }
 return {type:key.type,id:key.id,rawId:to64(key.rawId),authenticatorAttachment:key.authenticatorAttachment,clientExtensionResults:key.getClientExtensionResults(),response}
}
async function passkey(intent,signal){
 if(!window.isSecureContext||!window.PublicKeyCredential||!navigator.credentials)stop('unsupported')
 const path='auth/passkey/'+intent
 const {publicKey:json,flowId}=await api(path+'/begin',signal,{})
 if(!json||!flowId)stop('failed')
 const register=intent==='register', publicKey=passkeyOptions(json,register)
 if(register)publicKey.authenticatorSelection={...publicKey.authenticatorSelection,residentKey:'required',requireResidentKey:true,userVerification:'required'}
 else publicKey.userVerification='required'
 const key=register?await navigator.credentials.create({publicKey,signal}):await navigator.credentials.get({publicKey,signal})
 if(!key)stop('canceled')
 await api(path+'/finish',signal,{flowId,credential:serialize(key)})
 const account=await currentMember(signal)
 return account||stop('failed')
}
export async function signInWith(method,join,route,locale,signal){
 if(previewAuth)return previewMember(method,join)
 const intent=join?'register':'login'
 if(method==='google')return google(intent,route,locale,signal)
 if(method==='passkey')return passkey(intent,signal)
 stop('failed')
}
export async function endSession(signal){
 if(!previewAuth)await api('auth/logout',signal,{})
}
export function failure(e){
 if(['NotAllowedError','AbortError'].includes(e?.name))return 'canceled'
 if(e?.name==='InvalidStateError')return 'failed'
 if(e?.name==='NotSupportedError')return 'unsupported'
 if(['empty','exists','unsupported','canceled','unavailable','failed'].includes(e?.message))return e.message
 return 'unavailable'
}

