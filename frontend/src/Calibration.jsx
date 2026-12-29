import React, {useEffect, useRef, useState} from 'react'
import land from './earth.json'
import './calibration.css'
import {Contact, maskedContact} from './Contact.jsx'

// Neural Map Calibration, deposit and visit preferences. Copy, prices,
// hospitals and illustrations come from the signed-in API; this file carries
// no protected product copy, price literal or hospital list of its own.
const world = {id: 'world', lon: 53, lat: 27}
const tr = (o, en) => (o && (o[en ? 'en' : 'zh'] || o.zh || '')) || ''
const formatAmount = (n, en) => (en ? 'CNY ' : '¥') + Number(n || 0).toLocaleString('en-US')
const feesList = (content, en) => {
  const pick = o => (o && (o[en ? 'en' : 'zh'] || o.zh || '')) || ''
  return (content?.product?.fees || []).map(f => [pick(f.title), pick(f.text)])
}
const monthName = (key, en) => key === 'any' ? (en ? 'Flexible dates' : '时间灵活') : new Date(key + '-01T12:00:00').toLocaleDateString(en ? 'en-GB' : 'zh-CN', {year: 'numeric', month: 'short'})
function months() {
  const now = new Date()
  return ['any', ...Array.from({length: 6}, (_, i) => {
    const d = new Date(now.getFullYear(), now.getMonth() + 1 + i, 1)
    return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0')
  })]
}
const locate = (list, id) => (list || []).find(x => x.id === id)

function Globe({focus, places}) {
  const canvas = useRef(null), position = useRef([focus.lon, focus.lat])
  useEffect(() => {
    const el = canvas.current
    if (!el) return
    const ctx = el.getContext('2d')
    const [a, b] = position.current, dx = (focus.lon - a + 540) % 360 - 180, dy = focus.lat - b
    const rad = Math.PI / 180, reduced = matchMedia('(prefers-reduced-motion:reduce)').matches
    let frame
    function paint(lon, lat) {
      const w = el.width, R = w * .414
      ctx.setTransform(1, 0, 0, 1, w / 2, w / 2); ctx.clearRect(-w / 2, -w / 2, w, w)
      const sin = Math.sin(lat * rad), cos = Math.cos(lat * rad)
      function point(x, y) {
        const u = (x - lon) * rad, v = y * rad, p = Math.cos(v) * Math.cos(u), q = Math.sin(v)
        return [R * Math.cos(v) * Math.sin(u), R * (sin * p - cos * q), cos * p + sin * q]
      }
      function circle(x, y, r, ink, width) {
        ctx.beginPath(); ctx.arc(x, y, r, 0, 2 * Math.PI)
        if (width) { ctx.strokeStyle = ink; ctx.lineWidth = width; ctx.stroke() } else { ctx.fillStyle = ink; ctx.fill() }
      }
      const g = ctx.createRadialGradient(-R * .32, -R * .47, .04 * R, 0, 0, R)
      g.addColorStop(0, '#38424a'); g.addColorStop(.69, '#182029'); g.addColorStop(.98, '#091015'); g.addColorStop(1, '#52616b')
      circle(0, 0, R, g); circle(0, 0, R * 1.07, '#e3caa14a', 1); circle(0, 0, R * 1.16, '#e3caa12b', 1)
      ctx.fillStyle = '#d7c9b1aa'
      for (let i = 0; i < 360; i += 2) { ctx.save(); ctx.rotate(i * rad); ctx.fillRect(0, R * 1.093, 1.1, R * (i % 10 ? .012 : .035)); ctx.restore() }
      ctx.beginPath()
      for (let j = -180; j < 180; j += 15) for (const horizontal of [true, false]) {
        if (horizontal && Math.abs(j) > 90) continue
        let pen = false
        for (let k = -180; k <= 180; k += 3) {
          if (!horizontal && Math.abs(k) > 90) continue
          const [x, y, z] = horizontal ? point(k, j) : point(j, k)
          if (z > 0) { if (pen) ctx.lineTo(x, y); else ctx.moveTo(x, y) }
          pen = z > 0
        }
      }
      ctx.lineWidth = 1; ctx.strokeStyle = '#b0c6dc2a'; ctx.stroke()
      ctx.fillStyle = '#dfdacccc'; ctx.beginPath()
      for (let k = 0; k < land.length; k += 2) {
        const [x, y, z] = point(land[k], land[k + 1])
        if (z > 0) { const r = R * .007 * (.45 + .55 * z); ctx.moveTo(x + r, y); ctx.arc(x, y, r, 0, 2 * Math.PI) }
      }
      ctx.fill()
      for (const place of places) {
        let [x, y, z] = point(place.lon, place.lat)
        if (z <= 0) continue
        if (place.id === focus.id) {
          ctx.shadowColor = '#e4aa57'; ctx.shadowBlur = 24
          circle(x, y, .019 * R, '#fff1c8'); circle(x, y, .044 * R, '#f1d698', 2.1); ctx.shadowBlur = 0
        } else circle(x, y, .01 * R, '#e1c08d')
      }
    }
    const start = performance.now()
    function step(now) {
      const k = reduced || (!dx && !dy) ? 1 : Math.max(0, Math.min(1, (now - start) / 760)), q = k * k * (3 - 2 * k)
      position.current = [a + dx * q, b + dy * q]
      paint(...position.current)
      if (k < 1) frame = requestAnimationFrame(step)
      else position.current = [focus.lon, focus.lat]
    }
    step(start)
    return () => cancelAnimationFrame(frame)
  }, [focus.lon, focus.lat, focus.id, places])
  return <canvas width="970" height="970" ref={canvas} className="ncGlobe" aria-hidden="true"/>
}

export function Fees({t, content, en}) {
  const tr = o => (o && (o[en ? 'en' : 'zh'] || o.zh || '')) || ''
  const rows = (content?.product?.fees || [])
  return <details className="fees14"><summary>{t('交付与费用明细', 'Delivery and fees')}</summary>
    {rows.map((f, i) => <p key={i}><b>{tr(f.title)}</b>{tr(f.text)}</p>)}
  </details>
}
const Arrow = ({back}) => <svg aria-hidden="true" style={{transform: back ? 'rotate(180deg)' : undefined}} width="23" height="20" viewBox="0 0 24 20"><path d="M1 10H22M15 3L22 10L15 17" fill="none" stroke="currentColor" strokeWidth="1.1"/></svg>
const btn = (id, title, action, style = 'link', disabled = false) => <button type="button" data-nc={id} className={'ncButton ' + style} onClick={action} disabled={disabled}>{title}{style === 'primary' && <Arrow/>}</button>
function Pair({label, children}) { return <div className="ncPair"><dt>{label}</dt><dd>{children}</dd></div> }

export function Calibration({t, en, brand, session, owner, go, page, canopy, content, calibration, hospitals, order, deposit, bank, busy, actionError, dismissActionError, onCreateOrder, onTransfer, onSavePreferences, onClearPreferences, onRefresh}) {
  const p = content?.product || {}
  const cal = p.calibration || {}
  const images = p.images || {}
  const places = hospitals || []
  const price = p.priceCNY || 0
  const pct = p.depositPercent || 10
  const depositAmount = deposit?.depositCNY ?? order?.depositCNY ?? Math.round(price * pct / 100)
  const balance = deposit?.balanceCNY ?? order?.balanceCNY ?? (price - depositAmount)
  const saved = calibration?.preferences
  const pref = saved?.place || (saved?.month && saved.month !== 'any') ? saved : null
  const paid = Boolean(owner || deposit?.status === 'paid' || order?.status === 'confirmed')
  const scope = cal.scope || []
  const canopies = cal.canopies || []
  const productName = p.neurasilk?.name || ''
  const capsuleName = tr(p.capsule?.title, en)
  const equipmentName = tr(cal.package, en)
  const pick = x => x ? tr(x, en) : ''
  const amount = x => formatAmount(x, en)
  const stage = page === 'visit' ? 2 : page === 'deposit' ? 1 : 0
  const startStep = page === 'visit' ? (pref && (pref.place || (pref.month && pref.month !== 'any')) ? 'saved' : 'choose') : page === 'contact' ? 'contact' : page === 'deposit' ? (session.contact ? 'bill' : 'contact') : 'scope'
  const [step, setStep] = useState(startStep)
  const isContact = page === 'contact'
  const index = isContact ? 1 : stage === 0 ? 0 : stage + 1
  const [chosen, choose] = useState(pref?.place || '')
  const [time, setTime] = useState(pref?.month || 'any')
  const [active, expand] = useState(0)
  const h = useRef(null)

  // New server state (version) refreshes the local selection and summary.
  useEffect(() => {
    const pr = calibration?.preferences || null
    choose(pr?.place || '')
    setTime(pr?.month || 'any')
    setStep(page === 'visit' ? (pr && (pr.place || (pr.month && pr.month !== 'any')) ? 'saved' : 'choose') : page === 'contact' ? 'contact' : page === 'deposit' ? (session.contact ? 'bill' : 'contact') : 'scope')
  }, [page, calibration?.version])
  useEffect(() => { window.scrollTo({top: 0, behavior: 'instant'}); h.current?.focus({preventScroll: true}) }, [step])
  useEffect(() => { setStep(startStep) }, [page])

  const current = locate(places, chosen)
  const hasPreference = Boolean(current) || time !== 'any'
  const cut = tr(canopies[owner ? (session?.canopy ?? canopy) : canopy], en) || tr(canopies[canopy], en)
  const title = {
    scope: pick(cal.title), bill: paid ? t('定金明细', 'Deposit summary') : t('核对定金', 'Review your deposit'),
    pay: t('银行转账', 'Bank transfer'), choose: pref ? t('调整到访偏好', 'Edit visit preferences') : t('到访安排', 'Your visit'),
    saved: t('到访安排', 'Your visit'), cancel: t('清除到访偏好？', 'Clear visit preferences?')
  }[step] || ''
  const tabs = [t('标定项目', 'Calibration'), t('个人资料', 'Details'), t('设备定金', 'Deposit'), t('到访安排', 'Visit')]

  function showBilling() { if(session)session.scopeSeen=true;go('contact') }
  function back() {
    dismissActionError?.()
    if (step === 'pay') return setStep('bill')
    if (step === 'cancel') return setStep('saved')
    if (step === 'choose' && pref) { choose(pref.place || ''); setTime(pref.month || 'any'); return setStep('saved') }
    if (stage === 1 && !owner) return go('baseline')
    go(stage === 0 ? 'commission' : 'commission')
  }
  const backLabel = step === 'pay' || step === 'cancel' || step === 'choose' && pref
    ? t('返回上一步', 'Back')
    : stage === 1 && !owner ? t('返回神经图谱标定', 'Back to calibration') : t('返回产品', 'Back')

  async function startTransfer() {
    if (busy) return
    if (!await onCreateOrder?.()) return
    setStep('pay')
  }
  async function savePreferences() {
    if (busy || !owner || !calibration?.id || !hasPreference || !months().includes(time)) return
    const ok = await onSavePreferences?.(chosen, time)
    if (ok) setStep('saved')
  }
  async function clearPreferences() {
    if (busy || !owner || !calibration?.id) return
    const ok = await onClearPreferences?.()
    if (ok) { choose(''); setTime('any'); setStep('choose') }
  }

  const contactLine = <div className="ctLine">
    <span>{t('个人资料', 'Personal details')}{session.contact ? '　' + maskedContact(session.contact) : ''}</span>
    <button type="button" data-nc="contact-edit" onClick={() => go('contact')}>{session.contact ? t('修改', 'Edit') : t('查看与修改', 'View and edit')}</button>
  </div>
  const cost = <dl className="ncSummary">
    {paid && deposit?.invoice && <Pair label={t('汇款附言', 'Transfer reference')}>{deposit.invoice}</Pair>}
    <Pair label={t('设备', 'Equipment')}>{equipmentName}</Pair>
    <Pair label={t('舱口配置', 'Canopy')}>{cut}</Pair>
    <Pair label={t('整套价格', 'Total')}>{amount(price)}</Pair>
    <Pair label={t('抵扣定金后余款', 'Balance after deposit')}>{amount(balance)}</Pair>
  </dl>
  const hospital = current && <div className="ncHospital" aria-live="polite">
    <a href={current.url} target="_blank" rel="noopener noreferrer" title={t('查看医院官网', 'Visit hospital website')}>{pick(current.name)} <span>↗</span></a>
    <p>{t('院方公开项目', 'Published services')}　{pick(current.services)}</p>
  </div>

  return <div className={'ncRoot ' + (isContact ? 'ncContact' : 'ncStage' + stage)}>
    <aside className="ncVisual">
      {isContact ? <div aria-hidden="true" className="ncSeal" dangerouslySetInnerHTML={{__html: ''}}/> : stage === 0 ? <img className="ncPortrait" src={images.commission || ''} alt={equipmentName} draggable="false"/> :
        stage === 1 ? <div className="ncProduct"><div className="frame" data-picture={[2, 1, 0][owner ? (session?.canopy ?? 0) : canopy]}><img alt={capsuleName} draggable="false" src={images.canopies || ''}/></div><span className="signature" dangerouslySetInnerHTML={{__html: brand}}/></div> :
          <Globe focus={current || world} places={places}/>}
      <div className="ncLegend">
        <div className="overline">SecondEvolution{stage === 2 ? '　/　Global' : stage === 1 ? '　/　' + productName : ''}</div>
        <h1>{isContact ? pick(cal.title) : stage === 0 ? productName : stage === 2 && current ? pick(current.city) : pick(cal.title)}</h1>
        {stage === 2 && <small>{t('到访意向 · 医院与日期尚未确认', 'Preferences · Hospital and dates unconfirmed')}</small>}
      </div>
    </aside>
    <section className="ncContent">
      <div className="ncHead"><button type="button" className="ncBack" onClick={back} data-nc="back"><Arrow back/>{backLabel}</button><span>0{index + 1}　/　04</span></div>
      <ol className="ncSteps">{tabs.map((x, i) => <li key={i} aria-current={i === index ? 'step' : undefined} className={i <= index ? 'done' : ''}>{x}</li>)}</ol>
      {actionError && <div className="ncServiceAlert" role="alert">
        <span>{actionError}</span>
        <button type="button" aria-label={t('关闭提示','Dismiss')} onClick={dismissActionError}>×</button>
      </div>}
      <div className="ncPage" key={step}>
        <h2 ref={h} tabIndex={-1}>{step === 'contact' ? t('个人资料', 'Personal details') : title}</h2>
        {(isContact || step === 'contact') && <Contact {...{ en, t, session, owner, go }} />}
        {step === 'scope' && <>
          <p className="ncIntro">{t('我们先与您讨论训练目标，再与院方确认检查安排。预约时无需提供病历或检查报告。', 'We discuss your training goals before coordinating examinations with the hospital. You do not need to provide medical records or test results.')}</p>
          <p className="ncNote">{t('可能涉及的检查由接诊团队根据需要确定。以下仅供了解，无需填写。', 'The treating team determines which examinations, if any, apply. Nothing to fill in here.')}</p>
          <div className="ncList">{scope.map((row, i) =>
            <div className="ncRow" key={i}>
              <button type="button" data-range={i} aria-expanded={active === i} aria-controls={'examples' + i} onClick={() => expand(i === active ? -1 : i)}>
                <span>0{i + 1}</span><strong>{pick(row.group)}</strong><span aria-hidden="true">{active === i ? '−' : '+'}</span>
              </button>
              <div hidden={active !== i} id={'examples' + i}><p>{pick(row.systems)}</p><p>{t('院方检查示例', 'Examples')}　{pick(row.example)}</p>
                <p>{pick(row.note)}</p>
                <p>{t('具体项目由院方与您确认。', 'You and the hospital agree on the specific examinations.')}</p></div>
            </div>)}</div>
          <details className="ncTerms"><summary>{t('标定前后', 'Before and after calibration')}</summary><p>{t('会谈前，您可以回看自己的训练目标。到访后，院方负责解释检查结果。您可在会员档案中查阅团队安排的后续事项。', 'You can revisit your goals before the conversation. The hospital explains examination results. Your membership shows follow-up arrangements.')}</p></details>
          <Fees t={t} content={content} en={en}/>
          <div className="ncActions">{owner ? btn('visit', t('查看到访安排', 'View visit details'), () => go('visit'), 'primary')
            : btn('contact', session.contact ? t('核对个人资料', 'Review personal details') : t('填写个人资料', 'Add personal details'), showBilling, 'primary')}
            {owner ? btn('bill', t('定金明细', 'Deposit summary'), () => go('deposit'))
              : <span>{t('定金 '+pct+'%', pct+'% deposit')}　{amount(depositAmount)}</span>}</div>
        </>}
        {['bill', 'pay'].includes(step) && <>
          <div className="ncPrice">{amount(depositAmount)}<small>{t('定金 '+pct+'%', pct+'% deposit')}</small></div>
          {step === 'bill' ? <>
            {cost}
            {contactLine}
            <p className="ncIntro">{owner ? t('您可在会员档案中查看神经图谱标定的到访安排。', 'View your Neural Map Calibration visit in your membership.') : pick(cal.copy?.billIntro) || t('定金计入设备总价。到账后，团队将主动联系您，按您的日程为您预约医院，确认检查项目、费用和到访时间。', 'Your deposit counts towards the equipment price. Once it clears, our team will contact you, arrange your hospital appointments and confirm the examinations, fees and dates with you.')}</p>
            <details className="ncTerms"><summary>{t('预约与隐私说明', 'Appointments and privacy')}</summary><p>{t('您可提前告知我们偏好的医院和月份，也可在团队联系您时再商定。确定接诊机构和数据用途后，我们会另行征求您对医学资料采集与使用的授权。', 'You can share your preferred hospital and month now or discuss them when we call. We will seek separate authorisation to collect and use medical information once the provider and purpose are clear.')}</p><p>{t('可选城市', 'Cities')}　{places.map(x => pick(x.city)).join(en ? ' · ' : '、')}</p></details>
            <div className="ncActions">
              {owner ? btn('visit', t('查看到访安排', 'View visit details'), () => go('visit'), 'primary')
                : btn('wire', t('银行转账', 'Bank transfer'), startTransfer, 'primary', busy)}
              {!owner && btn('canopy', t('更改舱口', 'Change canopy'), () => go('capsule'))}
            </div>
            <p className="ncNote">{!owner ? t('到账核验由财务完成，会员编号保持不变。', 'Our finance team verifies the transfer; your member ID stays the same.') : ''}</p>
          </> : <>
            <dl className="ncSummary">
              <Pair label={t('收款户名', 'Beneficiary')}>{bank?.beneficiary || t('请联系标定顾问获取', 'Provided by your adviser')}</Pair>
              {bank?.bankName && <Pair label={t('开户银行', 'Bank')}>{bank.bankName}</Pair>}
              {bank?.account && <Pair label={t('收款账号', 'Account')}>{bank.account}</Pair>}
              {bank?.swift && <Pair label="SWIFT">{bank.swift}</Pair>}
              <Pair label={t('汇款附言', 'Transfer reference')}>{deposit?.invoice || '—'}</Pair>
              <Pair label={t('应付定金', 'Deposit due')}>{amount(depositAmount)}</Pair>
              <Pair label={t('会员编号', 'Member ID')}>SE · {String(session?.memberNo || '').replace(/ · /g, '').slice(0, 8)} ··· {String(session?.memberNo || '').replace(/ · /g, '').slice(-4)}</Pair>
              <Pair label={t('结算币种', 'Currency')}>{t('人民币', 'CNY')}</Pair>
            </dl>
            {bank?.note && <p className="ncNote">{bank.note}</p>}
            {!bank && <p className="ncNote">{t('请联系标定顾问获取收款账户，并按上方所示填写汇款附言。', 'Ask your calibration adviser for the receiving account and quote your order reference in the transfer note.')}</p>}
            <p className="ncIntro">{paid ? t('定金已到账，您的账户已升级为定制会员。团队将主动联系您安排标定。', 'Your deposit has cleared and your membership is now Bespoke. Our team will contact you to arrange your calibration.') : t('完成银行转账后点击“我已转账”。财务核验到账后，您的账户将升级为定制会员，团队会主动联系您安排神经图谱标定。', 'After sending the transfer, choose “I have transferred”. Once finance verifies receipt, your membership becomes Bespoke and our team will contact you to arrange your calibration.')}</p>
            {paid ? <div className="ncActions">{btn('visit', t('查看到访安排', 'View visit details'), () => go('visit'), 'primary')}</div>
              : order?.transferNoticed || order?.status === 'confirmed'
                ? <><div className="ncStatus" role="status">{t('已收到转账通知，等待财务核验', 'Transfer notified — awaiting verification')}</div>
                  <div className="ncActions">{btn('refresh', t('刷新核验状态', 'Refresh status'), onRefresh, 'primary', busy)}{btn('backBill', t('返回核对', 'Review details'), () => setStep('bill'))}</div>
                  <p className="ncNote">{t('核验到账后刷新即可看到最新状态，会员编号保持不变。', 'Refresh once the transfer has been verified. Your member ID stays the same.')}</p></>
                : <div className="ncActions">{btn('confirm', t('我已转账', 'I have transferred'), async () => { if (!busy) await onTransfer?.() }, 'primary', busy || !order)}{btn('backBill', t('返回核对', 'Review details'), () => setStep('bill'))}</div>}
          </>}
        </>}

        {stage === 2 && <>
          <div className="ncStatus" role="status">{t('待团队联系', 'Our team will contact you')}<span>{t('定金已到账', 'Deposit received')}</span></div>
          {step === 'choose' && <>
            <p className="ncIntro">{pick(cal.copy?.visitIntro) || t('我们会主动联系您，为您预约神经图谱标定。医院和日期可在通话时商定，也可提前告诉我们您的偏好。', 'Our team will contact you to arrange your Neural Map Calibration. You can discuss the hospital and dates then or share your preferences now.')}</p>
            <div className="ncCities" role="group" aria-label={t('到访城市，可不选', 'Preferred city, optional')}>{places.map(x =>
              <button type="button" key={x.id} data-city={x.id} aria-pressed={x.id === chosen} onClick={() => choose(chosen === x.id ? '' : x.id)}><i/>{pick(x.city)}</button>)}</div>
            {hospital}
            <div className="ncDate"><span>{t('到访月份', 'Preferred month')}</span><select aria-label={t('到访月份', 'Preferred month')} value={time} onChange={e => setTime(e.target.value)}>{months().map(k => <option value={k} key={k}>{monthName(k, en)}</option>)}</select></div>
            <p className="ncNote">{pick(cal.copy?.visitNote) || t('医院名单仅供参考。我们会先向院方核实接诊条件、检查项目和可约日期，再与您确认行程。', 'Hospitals are shown for reference. We will check eligibility, examinations and dates with the hospital before confirming your itinerary with you.')}</p>
            <div className="ncActions">
              {hasPreference ? btn('save', t('保存到访偏好', 'Save preferences'), savePreferences, 'primary', busy)
                : btn('account', t('会员档案', 'My membership'), () => go('private'), 'primary')}
              {pref ? btn('clear', t('清除偏好', 'Clear preferences'), () => setStep('cancel')) : btn('summary', t('定金明细', 'Deposit summary'), () => go('deposit'))}
            </div>
          </>}
          {['saved', 'cancel'].includes(step) && <>
            <p className="ncIntro">{step === 'cancel' ? t('清除后，我们仍会联系您，共同商定到访医院与日期。定金及会员身份不受影响。', 'Our team will still contact you to discuss a hospital and dates. Your deposit and membership will remain unchanged.') : t('您的到访偏好已保存。团队将与院方协调各项检查，再与您确认到访时间。', 'Your preferences are saved. Our team will coordinate the examinations with the hospital and confirm the date with you.')}</p>
            <dl className="ncSummary">
              <Pair label={t('服务项目', 'Service')}>{pick(cal.title)}</Pair>
              <Pair label={t('到访医院', 'Hospital')}>{current ? pick(current.name) : t('与团队商定', 'To be discussed')}</Pair>
              <Pair label={t('到访月份', 'Month')}>{monthName(time, en)}</Pair>
              <Pair label={t('设备定金', 'Deposit')}>{amount(depositAmount)} · {t('已到账', 'Received')}</Pair>
            </dl>
            <div className="ncActions">
              {step === 'saved' && <>{btn('account', t('会员档案', 'My membership'), () => go('private'), 'primary')}{btn('edit', t('调整偏好', 'Edit preferences'), () => setStep('choose'))}{btn('clear', t('清除偏好', 'Clear preferences'), () => setStep('cancel'))}</>}
              {step === 'cancel' && <>{btn('remove', t('确认清除', 'Clear preferences'), clearPreferences, 'primary', busy)}{btn('keep', t('保留偏好', 'Keep preferences'), () => setStep('saved'))}</>}
            </div>
          </>}
          <p className="ncNote">{t('到访偏好仅用于团队与您协调行程，不构成医院预约；调整或清除偏好不影响定金与会员身份。', 'Visit preferences only help our team coordinate your itinerary; they do not book a hospital appointment and never affect your deposit or membership.')}</p>
        </>}
      </div>
    </section>
  </div>
}
