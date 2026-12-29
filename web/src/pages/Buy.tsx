import { useState, type FormEvent } from 'react'
import { useLang } from '../lib/i18n'
import {
  cash, contents, longEdit, modelName, names, notice, tr, unit, type AssetKey,
} from '../lib/catalog'
import { useVariant } from '../lib/variant'
import { Details, Eyebrow, Icon, ICON, Picker, Podium } from '../components/Shell'

interface Bespoke {
  qty: string
  client: string
  city: string
  contact: string
  notes: string
}

export default function Buy({ onOpen }: { onOpen: (k: AssetKey) => void }) {
  const { en } = useLang()
  const { variant, choose } = useVariant()
  const [form, setForm] = useState<Bespoke>({ qty: '1', client: '', city: '', contact: '', notes: '' })
  const [review, setReview] = useState(false)
  const [brief, setBrief] = useState('')
  const [status, setStatus] = useState('')

  const qty = Number(form.qty)
  const ok = Number.isSafeInteger(qty * 5000000) && Number.isInteger(qty) && qty > 0
  const set = (key: keyof Bespoke, value: string) => setForm(f => ({ ...f, [key]: value }))

  const download = () => {
    const a = document.createElement('a')
    a.download = 'SE-Cocoon-request.txt'
    a.href = URL.createObjectURL(new Blob(['\uFEFF', brief], { type: 'text/plain;charset=utf-8' }))
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 8000)
  }

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(brief)
      setStatus(tr('已复制定制单', 'Request copied', en))
    } catch {
      const range = document.createRange()
      range.selectNodeContents(document.getElementById('briefPre')!)
      const sel = window.getSelection()
      sel?.removeAllRanges()
      if (sel) sel.addRange(range)
      setStatus(tr('已选中，请手动复制', 'Text selected. Please copy it manually.', en))
    }
  }

  const share = async () => {
    try {
      await navigator.share({ title: tr('第二次进化 · 天丝茧服定制单', 'SecondEvolution · Cocoon Request', en), text: brief })
    } catch (err) {
      if ((err as Error).name !== 'AbortError') setStatus(tr('请复制或下载定制单', 'Please copy or download the request.', en))
    }
  }

  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!ok) return
    const lines = tr(
      ['天丝茧服 · 私人定制单', '整套单价', '数量（套）', '定制总额', '姓名或机构', '交付城市', '联系方式', '定制意向', '配置与交期以双方确认为准。'],
      ['Custom request', 'System price', 'Quantity', 'Estimated total', 'Client', 'Delivery city', 'Contact', 'Preferences', 'For discussion only. Specifications and timing to be confirmed.'],
      en,
    )
    const values = [unit(en), form.qty, cash(qty, en), form.client, form.city, form.contact, form.notes]
    const text = [
      tr('第二次进化 SecondEvolution (SE)', 'SecondEvolution (SE)', en) + '   ' + lines[0],
      modelName(en) + '   ' + names(en)[variant],
      longEdit(en)[variant],
      contents(en),
      '',
      ...values.map((v, i) => v.trim() ? lines[i + 1] + '   ' + v.trim() : '').filter(Boolean),
      '',
      lines[8],
    ].join('\n')
    setBrief(text)
    setReview(true)
    setStatus('')
  }

  return (
    <section className="wrap tailor">
      <div className="tailimage">
        <div className="dark"><Podium variant={variant} onOpen={onOpen} /></div>
        <div className="tailCaption">
          {modelName(en)}　/　<span data-title>{names(en)[variant]}</span> <span>{unit(en)}</span>
        </div>
        <p data-long>{longEdit(en)[variant]}</p>
        <small>{notice(en)}</small>
      </div>

      <div className="tailBox">
        <Eyebrow>SE COCOON　 /　 BESPOKE</Eyebrow>
        <h1>{tr('私人定制', 'Your commission', en)}</h1>
        {!review ? (
          <form id="tailForm" onSubmit={submit}>
            <Picker variant={variant} choose={choose} />
            <Details heading={tr('随附设备与服务', 'What is included', en)} body={contents(en)} />
            <div className="qtyline">
              <label htmlFor="qty9">{tr('套数', 'Quantity', en)}</label>
              <div>
                <button type="button" disabled={qty <= 1} aria-label={tr('减少', 'Decrease', en)} onClick={() => set('qty', String(Math.max(1, qty - 1)))}>−</button>
                <input
                  name="qty" type="number" id="qty9" min={1} step={1} required inputMode="numeric"
                  value={form.qty}
                  onChange={e => set('qty', e.target.value)}
                />
                <button type="button" aria-label={tr('增加', 'Increase', en)} onClick={() => set('qty', String((Number.isInteger(qty) ? qty : 0) + 1))}>+</button>
              </div>
            </div>
            <div className="tailFields">
              <label>{tr('姓名或机构', 'Name or organisation', en)}
                <input name="client" autoComplete="name" maxLength={90} placeholder={tr('选填', 'Optional', en)} value={form.client} onChange={e => set('client', e.target.value)} />
              </label>
              <label>{tr('交付城市', 'Delivery city', en)}
                <input name="city" maxLength={70} autoComplete="address-level2" placeholder={tr('选填', 'Optional', en)} value={form.city} onChange={e => set('city', e.target.value)} />
              </label>
            </div>
            <label>{tr('联系方式', 'Contact details', en)}
              <input name="contact" maxLength={100} placeholder={tr('邮箱或电话，选填', 'Email or phone, optional', en)} value={form.contact} onChange={e => set('contact', e.target.value)} />
            </label>
            <label>{tr('定制意向', 'Personal preferences', en)}
              <textarea
                rows={3} name="notes" maxLength={800} value={form.notes} onChange={e => set('notes', e.target.value)}
                placeholder={tr('织物偏好、部署地点或期望交期。请勿填写健康信息。', 'Textile, installation site or preferred delivery date. Please omit health information.', en)}
              />
            </label>
            <div className="qtyline">
              <span>{tr('定制总额', 'Estimated total', en)}</span>
              <strong id="subtotal" aria-live="polite">{ok ? cash(qty, en) : '—'}</strong>
            </div>
            <button className="cta" type="submit" disabled={!ok}>
              {tr('预览定制单', 'Preview brief', en)} <Icon d={ICON.arrow} />
            </button>
            <small>{tr('仅生成本地定制单，不提交订单或扣款。', 'This brief stays on your device until you share it. No order or payment is submitted.', en)}</small>
          </form>
        ) : (
          <div id="tailReview">
            <pre id="briefPre" tabIndex={0}>{brief}</pre>
            <p>{tr('量体、部署及交期另行确认。', 'Share this brief with the team to confirm fitting, installation and delivery.', en)}</p>
            <div className="tailActions">
              <button className="cta" onClick={download}>{tr('下载定制单', 'Download', en)}</button>
              <button onClick={copy}>{tr('复制', 'Copy', en)}</button>
              {typeof navigator !== 'undefined' && 'share' in navigator && (
                <button onClick={share}>{tr('分享', 'Share', en)}</button>
              )}
              <button onClick={() => setReview(false)}>{tr('修改', 'Edit', en)}</button>
            </div>
            <small role="status">{status}</small>
          </div>
        )}
      </div>
    </section>
  )
}
