import { useEffect, useRef, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { useLang } from '../lib/i18n'
import { useModel16 } from '../lib/model16'
import {
  APERTURE, ASSETS, CASES, FORM_VIEWS, GALLERY_ORDER, PAIRS16, PRICE, alt, editions,
  form16, formNames, galleryCaption, longEdit, modelName, names, tr,
  type AssetKey, type CanopyKey,
} from '../lib/catalog'

export const ICON = {
  arrow: 'M3 12h17m-7-7 7 7-7 7',
  diag: 'M5 19 19 5M6 5h13v13',
  plus: 'M4 12h16M12 4v16',
  cross: 'M5 5l14 14M5 19 19 5',
  down: 'm6 9 6 6 6-6',
  layers: 'M2 8l10-5 10 5-10 5zM2 12l10 5 10-5M2 16l10 5 10-5',
  download: 'M12 3v13m-5-5 5 5 5-5M4 16v5h16v-5',
  menu: 'M2 8H22M2 16H22',
}

export function Icon({ d, className = '' }: { d: string; className?: string }) {
  return (
    <svg className={`ico ${className}`} viewBox="0 0 24 24" aria-hidden="true">
      <path d={d} />
    </svg>
  )
}

/** Official symbol cropped from the supplied logo artwork (text removed). */
export function Logo({ footer = false }: { footer?: boolean }) {
  const { en } = useLang()
  return (
    <Link className="logo" to="/" aria-label="第二次进化 SecondEvolution (SE)">
      <img src="/img/se-logo.png" alt="" aria-hidden="true" />
      <span className="seword">
        <b>第二次进化</b>
        <span>SecondEvolution</span>
      </span>
    </Link>
  )
}

export function Eyebrow({ children }: { children: string }) {
  return <div className="eyebrow">{children}</div>
}

export function Act({ to, children, kind = 'quiet' }: { to: string; children: string; kind?: 'quiet' | 'cta' }) {
  const { en } = useLang()
  return (
    <Link className={kind} to={to}>
      {children}
      <Icon d={kind === 'cta' ? ICON.diag : ICON.arrow} />
    </Link>
  )
}

export function Buy({ text }: { text?: string }) {
  const { en } = useLang()
  return <Act to="/buy" kind="cta">{text ?? tr('私人定制', 'Commission', en)}</Act>
}

export function Specs({ rows }: { rows: [string, string][] }) {
  return (
    <dl className="specs">
      {rows.map(([key, value]) => (
        <div key={key}><dt>{key}</dt><dd>{value}</dd></div>
      ))}
    </dl>
  )
}

export function Details({ heading, body }: { heading: string; body: string }) {
  return (
    <details>
      <summary>{heading}<Icon d={ICON.plus} /></summary>
      <p>{body}</p>
    </details>
  )
}

export function Price({ kit = false }: { kit?: boolean }) {
  const { en } = useLang()
  return (
    <div className="value">
      {kit ? `¥${PRICE.kit.toLocaleString('en-US')}` : `¥${PRICE.system.toLocaleString('en-US')}`}
      <small>{kit ? tr(' / 套', ' per set', en) : tr(' / 全套', ' complete', en)}</small>
    </div>
  )
}

export function CanopySymbol({ i }: { i: number }) {
  const d = [
    'M5 14C6 6 13 5 17 6Q24 8 19 14Q13 18 5 14Z',
    'M5 14C6 6 13 5 17 6Q40 9 32 15Q14 18 5 14Z',
    'M5 14C6 6 13 5 17 6Q45 9 52 17Q12 19 5 14Z',
  ][i]
  return (
    <svg aria-hidden="true" viewBox="0 0 58 26">
      <path d="M2 15C2 7 9 3 17 3c13 0 33 6 38 12 3 5-2 7-11 7H15C8 22 2 20 2 15Z" />
      <path d={d} fill="currentColor" fillOpacity=".54" stroke="none" />
    </svg>
  )
}

export function Picker({ variant, choose }: { variant: number; choose: (i: number) => void }) {
  const { en } = useLang()
  return (
    <div className="choose" role="group" aria-label={tr('选择透明舱罩', 'Choose a canopy', en)}>
      {names(en).map((n, i) => (
        <button key={n} type="button" onClick={() => choose(i)} aria-pressed={i === variant}>
          <CanopySymbol i={i} />
          {n}
        </button>
      ))}
    </div>
  )
}

export function Deck({ variant, choose, num = true }: { variant: number; choose: (i: number) => void; num?: boolean }) {
  const { en } = useLang()
  return (
    <div className="deck">
      <div className="eyebrow">CANOPY　 /　 <span>{'0' + (variant + 1)}</span></div>
      <Picker variant={variant} choose={choose} />
      <p aria-live="polite">{editions(en)[variant]}</p>
    </div>
  )
}

/** Full-size WebP interior with an SVG clipPath aperture for the two shorter canopies. */
export function Assembly({ k, scope, en }: { k: CanopyKey; scope: string; en: boolean }) {
  const ref = `aperture-${scope}-${k}`
  const image = (key: AssetKey, attrib = '') => (
    <image
      x="0" y="0" width="1536" height="1024" preserveAspectRatio="none"
      {...(attrib ? { 'data-interior': 'fixed' } : {})}
      href={ASSETS[key]}
    />
  )
  const fade = (
    <>
      <linearGradient id={`fade-${ref}`} gradientUnits="userSpaceOnUse" x1="0" x2="0" y1="870" y2="894">
        <stop offset="0" stopColor="white" />
        <stop offset="1" stopColor="white" stopOpacity="0" />
      </linearGradient>
      <mask id={`shade-${ref}`} maskUnits="userSpaceOnUse" x="0" y="0" width="1536" height="894">
        <rect width="1536" height="894" fill={`url(#fade-${ref})`} />
      </mask>
    </>
  )
  const p = APERTURE[k]
  const cover = p ? (
    <>
      <defs>
        {fade}
        <clipPath id={ref} clipPathUnits="userSpaceOnUse">
          <path clipRule="evenodd" fill="white" d={`M0 0H1536V894H0Z ${p}`} />
        </clipPath>
      </defs>
      <g mask={`url(#shade-${ref})`}>
        <image x="0" y="0" width="1536" height="1024" preserveAspectRatio="none" href={ASSETS[k]} clipPath={`url(#${ref})`} />
      </g>
    </>
  ) : null
  return (
    <svg
      className="canopy" xmlns="http://www.w3.org/2000/svg" role="img"
      aria-label={alt(k, en)} viewBox="0 0 1536 1024" preserveAspectRatio="xMidYMid meet"
    >
      {image('full', 'fixed')}
      {cover}
    </svg>
  )
}

export function Photo({ k, className = '', eager = false, onOpen }: {
  k: AssetKey; className?: string; eager?: boolean; onOpen: (k: AssetKey) => void
}) {
  const { en } = useLang()
  return (
    <button
      type="button" data-look={k} className={`photo ${className}`}
      aria-label={tr('放大查看', 'View image', en) + ' · ' + alt(k, en)}
      onClick={() => onOpen(k)}
    >
      <img src={ASSETS[k]} alt={alt(k, en)} loading={eager ? 'eager' : 'lazy'} draggable={false} />
      <span className="plus"><Icon d={ICON.plus} /></span>
    </button>
  )
}

export function Podium({ variant, choose, onOpen, cls = '' }: {
  variant: number; choose?: (i: number) => void; onOpen: (k: AssetKey) => void; cls?: string
}) {
  const { en } = useLang()
  return (
    <div className={`podium ${cls}`}>
      {CASES.map((k, i) => (
        <button
          key={k} type="button" data-look={k}
          tabIndex={i === variant ? 0 : -1}
          aria-hidden={variant !== i}
          className="scene" data-scene={i}
          aria-label={tr('放大查看 · ', 'Enlarge · ', en) + names(en)[i]}
          onClick={() => onOpen(k)}
        >
          <Assembly k={k} scope="case" en={en} />
          <span className="plus"><Icon d={ICON.plus} /></span>
        </button>
      ))}
      <button className="seeBase" type="button" data-look="empty" aria-haspopup="dialog" onClick={() => onOpen('empty')}>
        <Icon d={ICON.layers} />
        {tr('查看舱底', 'View interior', en)}
      </button>
    </div>
  )
}

/** Fullscreen lightbox with keyboard, swipe and zoom support. */
export function Lightbox({ openKey, onClose }: { openKey: AssetKey | null; onClose: () => void }) {
  const { en } = useLang()
  const ref = useRef<HTMLDialogElement>(null)
  const [gallery, setGallery] = useState<AssetKey[]>(GALLERY_ORDER)
  const [slide, setSlide] = useState(0)
  const [zoomed, setZoomed] = useState(false)
  const [returnCanopy, setReturnCanopy] = useState(2)
  const viewerRef = useRef<HTMLDivElement>(null)
  const largeRef = useRef<HTMLSpanElement>(null)
  const touchX = useRef(0)

  useEffect(() => {
    const el = ref.current
    if (!el) return
    if (openKey) {
      const g = FORM_VIEWS.includes(openKey) ? FORM_VIEWS : GALLERY_ORDER
      setGallery(g)
      setSlide(Math.max(0, g.indexOf(openKey)))
      setZoomed(false)
      if (CASES.includes(openKey as CanopyKey)) setReturnCanopy(CASES.indexOf(openKey as CanopyKey))
      else if (openKey !== 'empty') setReturnCanopy(2)
      if (!el.open) el.showModal()
      document.body.classList.add('frozen')
    } else if (el.open) {
      el.close()
    }
  }, [openKey])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (openKey && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) {
        setSlide(s => (s + (e.key === 'ArrowRight' ? 1 : -1) + gallery.length) % gallery.length)
        setZoomed(false)
        viewerRef.current?.scrollTo(0, 0)
      }
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [openKey, gallery.length])

  const k = gallery[slide] ?? 'full'
  const isCase = CASES.includes(k as CanopyKey)
  const showBase = isCase || k === 'empty'

  const toggleZoom = (e: React.MouseEvent) => {
    const v = viewerRef.current
    const r = largeRef.current?.getBoundingClientRect()
    if (!v || !r) return
    const x = e.detail ? (e.clientX - r.left) / r.width : 0.5
    const y = e.detail ? (e.clientY - r.top) / r.height : 0.5
    if (!zoomed) {
      setZoomed(true)
      requestAnimationFrame(() => v.scrollTo(x * v.scrollWidth - v.clientWidth * 0.5, y * v.scrollHeight - v.clientHeight * 0.5))
    } else {
      setZoomed(false)
      v.scrollTo(0, 0)
    }
  }

  return (
    <dialog ref={ref} onClose={() => { document.body.classList.remove('frozen'); onClose() }}>
      <button id="exit" aria-label={tr('关闭', 'Close', en)} onClick={() => ref.current?.close()}>
        <Icon d={ICON.cross} />
      </button>
      <button
        type="button" className="seeBase" id="viewbase" hidden={!showBase}
        onClick={() => setSlide(s => {
          const cur = gallery[s]
          const target = cur === 'empty' ? returnCanopy : gallery.indexOf('empty')
          return target < 0 ? s : target
        })}
      >
        <Icon d={ICON.layers} />
        {k === 'empty' ? tr('返回', 'Back to ', en) + names(en)[returnCanopy] : tr('查看舱底', 'View interior', en)}
      </button>
      <div id="viewer" className={zoomed ? 'zoomed' : ''} ref={viewerRef}>
        <button
          type="button" aria-label={tr('切换缩放', 'Toggle zoom', en)}
          onClick={toggleZoom}
          onTouchStart={e => { touchX.current = e.touches[0].clientX }}
          onTouchEnd={e => {
            const dx = e.changedTouches[0].clientX - touchX.current
            if (!zoomed && Math.abs(dx) > 58) {
              e.preventDefault()
              setSlide(s => (s + (dx < 0 ? 1 : -1) + gallery.length) % gallery.length)
            }
          }}
        >
          <span id="largeimage" ref={largeRef}>
            {isCase ? <Assembly k={k as CanopyKey} scope="zoom" en={en} /> : (
              <img src={ASSETS[k]} alt={alt(k, en)} draggable={false} />
            )}
          </span>
        </button>
      </div>
      <div className="galleryBar">
        <button className="prev" aria-label={tr('上一张', 'Previous', en)} onClick={() => {
          setSlide(s => (s - 1 + gallery.length) % gallery.length)
          setZoomed(false); viewerRef.current?.scrollTo(0, 0)
        }}><Icon d={ICON.arrow} /></button>
        <span aria-live="polite">
          {'0' + (slide + 1)}   /   {'0' + gallery.length}　　{galleryCaption(k, en)}
        </span>
        <button className="next" aria-label={tr('下一张', 'Next', en)} onClick={() => {
          setSlide(s => (s + 1) % gallery.length)
          setZoomed(false); viewerRef.current?.scrollTo(0, 0)
        }}><Icon d={ICON.arrow} /></button>
      </div>
    </dialog>
  )
}

export function Header({ onOpen }: { onOpen: (k: AssetKey) => void }) {
  const { en, setEn } = useLang()
  const { pathname } = useLocation()
  const [menu, setMenu] = useState(false)
  const [drop, setDrop] = useState(false)

  const go = pathname === '/hardware'
    ? <Act to="/hardware#section-specs" kind="cta">{tr('技术规格', 'Tech specs', en)}</Act>
    : pathname === '/buy'
      ? <Act to="/support" kind="cta">{tr('定制支持', 'Client care', en)}</Act>
      : <Buy />

  return (
    <header>
      <div className="bar">
        <Logo />
        <nav id="nav" className={menu ? 'open' : ''}>
          <div className="drop">
            <button
              type="button" aria-expanded={drop}
              className={['/', '/design', '/buy'].includes(pathname) ? 'current' : ''}
              onClick={() => setDrop(v => !v)}
            >
              {modelName(en)}
              <Icon d={ICON.down} />
            </button>
            <div hidden={!drop}>
              <Link to="/">{tr('天丝茧服概览', 'Overview', en)}</Link>
              <Link to="/design">{tr('技术架构', 'Architecture', en)}</Link>
              <Link to="/design#section-shell">{tr('舱罩系列', 'Canopies', en)}</Link>
              <Link to="/buy">{tr('私人定制', 'Commission', en)}</Link>
            </div>
          </div>
          <Link to="/hardware" className={pathname === '/hardware' ? 'current' : ''}>SE BCI-16</Link>
          <Link to="/support" className={pathname === '/support' ? 'current' : ''}>{tr('支持', 'Support', en)}</Link>
          <Link to="/about" className={pathname === '/about' ? 'current' : ''}>{tr('关于我们', 'About', en)}</Link>
        </nav>
        <div className="lang">
          <button type="button" aria-pressed={!en} lang="zh-CN" onClick={() => setEn(false)}>中文</button>
          <i />
          <button type="button" aria-pressed={en} lang="en" onClick={() => setEn(true)}>EN</button>
        </div>
        {go}
        <button
          id="menu" type="button"
          aria-label={tr('菜单', 'Menu', en)}
          aria-expanded={menu}
          onClick={() => setMenu(v => !v)}
        >
          <Icon d={ICON.menu} />
        </button>
      </div>
    </header>
  )
}

export function Footer() {
  const { en } = useLang()
  return (
    <footer>
      <div className="wrap foot">
        <Logo footer />
        <span>© 2026 SecondEvolution</span>
        <div>
          <Link to="/">{modelName(en)}</Link>
          <Link to="/hardware">SE BCI-16</Link>
          <Link to="/support">{tr('支持', 'Support', en)}</Link>
          <Link to="/about">{tr('关于我们', 'About', en)}</Link>
        </div>
        <button
          type="button" aria-label={tr('回到顶部', 'Back to top', en)}
          onClick={() => window.scrollTo({ top: 0, behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' })}
        >
          <Icon d={ICON.arrow} />
        </button>
      </div>
    </footer>
  )
}

export function KitIntro({ full, onOpen }: { full: boolean; onOpen: (k: AssetKey) => void }) {
  const { en } = useLang()
  const { chosen16, setChosen16 } = useModel16()
  const H = full ? 'h1' : 'h2'
  const m = form16(chosen16, en)
  const buttons = useRef<(HTMLButtonElement | null)[]>([])
  return (
    <section className={`dark kit ${full ? 'standalone' : ''}`}>
      <div className="wrap kitFold">
        <div className="headline">
          <Eyebrow>SE　 /　 EEG</Eyebrow>
          <H>SE BCI-16</H>
          <h3>{tr('16 通道脑电阵列', '16-channel EEG array', en)}</h3>
          <p data-model-short aria-live="polite">{m.short}</p>
        </div>
        <Photo k={m.product} className="kitObject" eager={full} onOpen={onOpen} />
        <div className="offer">
          <div className="models" role="group" aria-label={tr('选择 SE BCI-16 款式', 'Choose an SE BCI-16 style', en)}>
            {formNames(en).map((name, i) => (
              <button
                key={name} type="button" className="model" data-model={i}
                ref={el => { buttons.current[i] = el }}
                aria-pressed={i === chosen16}
                onClick={() => setChosen16(i)}
                onKeyDown={e => {
                  const next = { ArrowLeft: (i + 2) % 3, ArrowRight: (i + 1) % 3, Home: 0, End: 2 }[e.key]
                  if (Number.isInteger(next)) {
                    e.preventDefault()
                    setChosen16(next as number)
                    buttons.current[next as number]?.focus()
                  }
                }}
              >
                <img src={ASSETS[PAIRS16[i][0]]} alt="" draggable={false} />
                <span>{name}</span>
              </button>
            ))}
          </div>
          <Price kit />
          <div className="actionsSE">
            <Act to={full ? '/hardware#section-band' : '/hardware'} kind="cta">
              {full ? tr('探索设计', 'Explore design', en) : tr('探索 SE BCI-16', 'Explore SE BCI-16', en)}
            </Act>
          </div>
          <small>{tr('硬件设计方案 · 实机性能待验证', 'Hardware design · Device performance unverified', en)}</small>
        </div>
      </div>
    </section>
  )
}
