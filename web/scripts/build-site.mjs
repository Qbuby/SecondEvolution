/*
 * Builds dist/ from the static site in web/site (index.html, styles.css,
 * app.js, img/, fonts/), adds the deployed logo assets and the SEO files.
 *
 * The React app that used to build this folder is kept in src/ and can still
 * be built with `npm run build:react` for rollback.
 */
import { cpSync, mkdirSync, rmSync, writeFileSync, copyFileSync, existsSync } from 'node:fs'
import { resolve, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const dist = resolve(root, 'dist')
const site = resolve(root, 'site')
const SITE = 'https://aipple.ai'

rmSync(dist, { recursive: true, force: true })
mkdirSync(dist, { recursive: true })
cpSync(site, dist, { recursive: true })

// Deployed logo: cropped symbol (text removed) plus its square tab icon.
mkdirSync(resolve(dist, 'img'), { recursive: true })
for (const file of ['se-logo.png', 'se-favicon.png']) {
  const from = resolve(root, 'public/img', file)
  if (!existsSync(from)) throw new Error(`missing ${from}`)
  copyFileSync(from, resolve(dist, 'img', file))
}

writeFileSync(
  resolve(dist, 'robots.txt'),
  `User-agent: *\nAllow: /\n\nSitemap: ${SITE}/sitemap.xml\n`,
)

writeFileSync(
  resolve(dist, 'sitemap.xml'),
  `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n  <url><loc>${SITE}/</loc><changefreq>weekly</changefreq><priority>1.0</priority></url>\n</urlset>\n`,
)

writeFileSync(
  resolve(dist, 'llms.txt'),
  `# SecondEvolution (SE)\n\n> 第二次进化（SecondEvolution）以生命为主体，探索脑机耦合与全身神经系统的协同训练，致力于让人类逐步掌握自身进化的主动权。天丝茧服（Cocoon）为概念产品：以脑为枢纽、连接全身多部位器官神经信号的脑机接口，含 720 枚生命神经感触器、NeuraSilk 神经织层与生命舱。\n\n- [首页](${SITE}/#home): 天丝茧服概览、首屏概念影片、生命舱款式与私人定制意向单\n- [概念影片](${SITE}/video/n11-reel.mp4): 第二次进化概念影片（H.264 MP4；WebM 备用版 ${SITE}/video/n11-reel.webm）\n- [NeuraSilk 神经织层](${SITE}/#neurasilk): 重组蛋白丝与织物电极的材料构想\n- [合作伙伴](${SITE}/#partners): 重组蛋白丝（Spiber、AMSilk）、织物电极（高烯科技、贺利氏）与定制织造（Schoeller Textil、Myant）\n- [机构报道](${SITE}/#press): 合作方相关新闻\n- [研究论文](${SITE}/#research): 织物电极、导电聚合物与重组蛋白丝相关论文\n`,
)

console.log('dist/ built from site/:')
for (const entry of ['index.html', 'styles.css', 'app.js', 'img', 'fonts', 'video', 'robots.txt', 'sitemap.xml', 'llms.txt']) {
  console.log('  ' + entry)
}
