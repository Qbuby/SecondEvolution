import { createElement } from 'react'
import { renderToString } from 'react-dom/server'
import { StaticRouter } from 'react-router'
import { LangProvider } from './src/lib/i18n'
import App from './src/App'
import { ROUTES, metaFor, schemaFor, SITE, OG_IMAGE, TAB_TITLE } from './src/lib/seo'
import { readFileSync, writeFileSync, mkdirSync, existsSync } from 'node:fs'
import { resolve } from 'node:path'

const root = process.cwd()
const dist = resolve(root, 'dist')

// Assets referenced by the built index.html (hashed filenames).
const indexHtml = readFileSync(resolve(dist, 'index.html'), 'utf8')
const scriptTags = indexHtml.match(/<script[^>]*><\/script>/g) ?? []
const cssTags = indexHtml.match(/<link[^>]*rel="stylesheet"[^>]*>/g) ?? []
const iconTags = indexHtml.match(/<link rel="icon"[^>]*>/g) ?? []

function escapeHtml(s: string): string {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')
}

function buildHtml(path: string): string {
  const meta = metaFor(path)
  const schema = schemaFor(meta)
  const canonical = `${SITE}${path === '/' ? '/' : path}`

  // Render the React tree on the server with the route fixed, in Chinese.
  let body = ''
  try {
    body = renderToString(
      createElement(
        StaticRouter,
        { location: path },
        createElement(LangProvider, null, createElement(App)),
      ),
    )
  } catch (e) {
    console.error(`  render failed for ${path}:`, e)
    body = ''
  }

  const jsonLd = schema
    ? `<script type="application/ld+json">${JSON.stringify(schema).replace(/</g, '\\u003c')}</script>`
    : ''

  const hreflang = `<link rel="alternate" hreflang="zh-CN" href="${canonical}">\n<link rel="alternate" hreflang="en" href="${canonical}">\n<link rel="alternate" hreflang="x-default" href="${canonical}">`

  return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="theme-color" content="#060709">
<title>${escapeHtml(TAB_TITLE)}</title>
<meta name="description" content="${escapeHtml(meta.descZh)}">
<link rel="canonical" href="${canonical}">
${hreflang}
<meta property="og:type" content="website">
<meta property="og:site_name" content="${escapeHtml(TAB_TITLE)}">
<meta property="og:title" content="${escapeHtml(TAB_TITLE)}">
<meta property="og:description" content="${escapeHtml(meta.descZh)}">
<meta property="og:url" content="${canonical}">
<meta property="og:image" content="${OG_IMAGE}">
<meta property="og:locale" content="zh_CN">
<meta property="og:locale:alternate" content="en_US">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="${escapeHtml(TAB_TITLE)}">
<meta name="twitter:description" content="${escapeHtml(meta.descZh)}">
<meta name="twitter:image" content="${OG_IMAGE}">
${iconTags.join('\n')}
${cssTags.join('\n')}
${jsonLd}
${scriptTags.join('\n')}
</head>
<body>
<div id="root">${body}</div>
</body>
</html>
`
}

console.log('Prerendering routes...')
mkdirSync(dist, { recursive: true })
for (const route of ROUTES) {
  const html = buildHtml(route.path)
  const dir = resolve(dist, '.' + (route.path === '/' ? '' : route.path))
  mkdirSync(dir, { recursive: true })
  writeFileSync(resolve(dir, 'index.html'), html)
  console.log(`  ${route.path.padEnd(12)} ${html.length} bytes`)
}

// robots.txt — allow search crawlers, point to sitemap.
writeFileSync(
  resolve(dist, 'robots.txt'),
  `User-agent: *\nAllow: /\n\nSitemap: ${SITE}/sitemap.xml\n`,
)
console.log('  robots.txt')

// sitemap.xml — one URL per route.
const urls = ROUTES.map(r => `  <url><loc>${SITE}${r.path === '/' ? '/' : r.path}</loc><changefreq>weekly</changefreq><priority>${r.path === '/' ? '1.0' : '0.8'}</priority></url>`).join('\n')
writeFileSync(
  resolve(dist, 'sitemap.xml'),
  `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`,
)
console.log('  sitemap.xml')

// llms.txt — a curated map for AI crawlers (optional, low weight).
const llms = `# SecondEvolution (SE)\n\n> 天丝茧服 COCOON 与 SE BCI-16：非侵入式脑机接口与全身电生理信号同步采集设计。\n\n- [首页](${SITE}/): 天丝茧服与三款曲面玻璃舱罩概览\n- [技术架构](${SITE}/design): 720 枚织物触点、玻璃氧舱与本地信号处理\n- [SE BCI-16](${SITE}/hardware): 16 通道脑电阵列与技术规格\n- [私人定制](${SITE}/buy): 天丝茧服定制单\n- [支持](${SITE}/support): 常见问题\n- [关于我们](${SITE}/about): 第二次进化\n`
writeFileSync(resolve(dist, 'llms.txt'), llms)
console.log('  llms.txt')

console.log('Done.')
