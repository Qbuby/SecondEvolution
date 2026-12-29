import { useEffect, useState } from 'react'
import { Route, Routes, useLocation } from 'react-router-dom'
import { useLang } from './lib/i18n'
import { metaFor, TAB_TITLE } from './lib/seo'
import { VariantProvider } from './lib/variant'
import { Model16Provider } from './lib/model16'
import type { AssetKey } from './lib/catalog'
import { Footer, Header, Lightbox } from './components/Shell'
import Home from './pages/Home'
import Buy from './pages/Buy'
import Hardware from './pages/Kit'
import { About, Design, Support } from './pages/Content'

export default function App() {
  const { en } = useLang()
  const { pathname, hash } = useLocation()
  const [openKey, setOpenKey] = useState<AssetKey | null>(null)

  // The tab title is fixed for every route and language; only the
  // description, canonical and OG url follow the route.
  const meta = metaFor(pathname)
  useEffect(() => {
    document.title = TAB_TITLE
    const desc = en ? meta.descEn : meta.descZh
    document.querySelector('meta[name="description"]')?.setAttribute('content', desc)
    document.querySelector('meta[property="og:title"]')?.setAttribute('content', TAB_TITLE)
    document.querySelector('meta[property="og:description"]')?.setAttribute('content', desc)
    document.querySelector('meta[property="og:url"]')?.setAttribute('content', `https://aipple.ai${meta.path === '/' ? '/' : meta.path}`)
    document.querySelector('link[rel="canonical"]')?.setAttribute('href', `https://aipple.ai${meta.path === '/' ? '/' : meta.path}`)
  }, [meta, en])

  useEffect(() => {
    document.body.dataset.page = pathname === '/' ? 'home' : pathname.replace(/^\//, '')
    if (!hash) window.scrollTo(0, 0)
  }, [pathname, hash])

  return (
    <VariantProvider>
      <Model16Provider>
        <Header onOpen={setOpenKey} />
        <main>
          <Routes>
            <Route path="/" element={<Home onOpen={setOpenKey} />} />
            <Route path="/design" element={<Design onOpen={setOpenKey} />} />
            <Route path="/hardware" element={<Hardware onOpen={setOpenKey} />} />
            <Route path="/about" element={<About onOpen={setOpenKey} />} />
            <Route path="/support" element={<Support />} />
            <Route path="/buy" element={<Buy onOpen={setOpenKey} />} />
            <Route path="*" element={<Home onOpen={setOpenKey} />} />
          </Routes>
        </main>
        <Footer />
        <Lightbox openKey={openKey} onClose={() => setOpenKey(null)} />
      </Model16Provider>
    </VariantProvider>
  )
}
