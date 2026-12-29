/**
 * Per-route SEO metadata. Used both by the prerender script (server-side,
 * baked into static HTML) and by the client for title updates.
 */

export const SITE = 'https://aipple.ai'
export const BRAND_ZH = '第二次进化 SecondEvolution (SE)'
export const BRAND_EN = 'SecondEvolution (SE)'
/** Browser tab title — the same on every route, in both languages. */
export const TAB_TITLE = 'SecondEvolution · 第二次进化'
export const OG_IMAGE = `${SITE}/img/v7-full.webp`
export const LOGO_IMAGE = `${SITE}/img/se-logo.png`

export interface SeoMeta {
  path: string
  titleZh: string
  titleEn: string
  descZh: string
  descEn: string
  schema?: 'product' | 'faq' | 'organization'
}

export const ROUTES: SeoMeta[] = [
  {
    path: '/',
    titleZh: '天丝茧服 · 第二次进化 SecondEvolution (SE)',
    titleEn: 'SE Cocoon · SecondEvolution (SE)',
    descZh: '天丝茧服 COCOON：以脑为枢纽、连接全身多部位器官神经信号的脑机接口。720 枚织物触点，三款透明舱罩可选。整套 ¥5,000,000，开放私人定制。',
    descEn: 'SE Cocoon: a brain–computer interface linking neural signals across the body, with 720 textile contacts and a choice of three glass canopies. CNY 5,000,000. Now available to commission.',
    schema: 'organization',
  },
  {
    path: '/design',
    titleZh: '技术架构 · 天丝茧服 · 第二次进化',
    titleEn: 'Architecture · SE Cocoon · SecondEvolution',
    descZh: '天丝茧服技术架构：720 枚织物触点、茧形氧舱与本地信号处理。三款舱罩共用同一舱底，电极布局与同步采集说明。',
    descEn: 'Inside SE Cocoon: 720 textile contacts, a curved glass oxygen chamber and on-site processing. Three canopies on one shared base, with contact layout and synchronization details.',
    schema: 'product',
  },
  {
    path: '/hardware',
    titleZh: 'SE BCI-16 16 通道脑电阵列 · 第二次进化',
    titleEn: 'SE BCI-16 16-Channel EEG Array · SecondEvolution',
    descZh: 'SE BCI-16：16 通道脑电阵列，提供织带款、悬臂款与耳机款三种结构，双 ADS1299 方案。独立定价 ¥5,999。',
    descEn: 'SE BCI-16: a 16-channel EEG array in three styles — band, frame and over-ear — with a dual ADS1299 design. Separately priced at CNY 5,999.',
    schema: 'product',
  },
  {
    path: '/support',
    titleZh: '支持 · 第二次进化',
    titleEn: 'Support · SecondEvolution',
    descZh: '关于天丝茧服私人定制、720 枚触点、本地训练与 SE BCI-16 的常见问题及安全提示。',
    descEn: 'Frequently asked questions about commissioning SE Cocoon, the 720 contacts, local training and SE BCI-16.',
    schema: 'faq',
  },
  {
    path: '/about',
    titleZh: '关于我们 · 第二次进化 SecondEvolution',
    titleEn: 'About Us · SecondEvolution',
    descZh: '第二次进化 SecondEvolution（SE）开发非侵入式脑机接口，研究同步记录脑电与全身电生理信号。',
    descEn: 'SecondEvolution (SE) builds non-invasive brain–computer interfaces to study the relationship between scalp EEG and electrical activity across the body.',
    schema: 'organization',
  },
  {
    path: '/buy',
    titleZh: '私人定制 · 天丝茧服 · 第二次进化',
    titleEn: 'Your Commission · SE Cocoon · SecondEvolution',
    descZh: '选择舱罩并填写需求，在本地预览并生成天丝茧服私人定制单。整套 ¥5,000,000，量体、部署及交期另行确认。',
    descEn: 'Choose a canopy and prepare a local commission brief for SE Cocoon. CNY 5,000,000 per complete system. Fitting, installation and delivery confirmed separately.',
  },
]

export function metaFor(path: string): SeoMeta {
  return ROUTES.find(r => r.path === path) ?? ROUTES[0]
}

/** Build JSON-LD structured data for a route. */
export function schemaFor(meta: SeoMeta): Record<string, unknown> | null {
  const org = {
    '@type': 'Organization',
    name: BRAND_ZH,
    alternateName: BRAND_EN,
    url: SITE,
    logo: LOGO_IMAGE,
  }
  switch (meta.schema) {
    case 'organization':
      return { '@context': 'https://schema.org', ...org, description: meta.descZh }
    case 'product':
      return {
        '@context': 'https://schema.org',
        '@type': 'Product',
        name: meta.titleZh.replace(/ · .*/, ''),
        brand: org,
        description: meta.descZh,
        url: `${SITE}${meta.path}`,
        offers: {
          '@type': 'Offer',
          priceCurrency: 'CNY',
          price: meta.path === '/hardware' ? '5999' : '5000000',
          availability: 'https://schema.org/PreOrder',
          url: `${SITE}${meta.path}`,
        },
      }
    case 'faq':
      return {
        '@context': 'https://schema.org',
        '@type': 'FAQPage',
        mainEntity: [
          {
            '@type': 'Question',
            name: '定制包含什么？',
            acceptedAnswer: { '@type': 'Answer', text: '整套 ¥5,000,000，任选一款舱罩。包含天丝织层（含全覆面罩、分指手套及足套）、茧形氧舱、数据链路与本地训练及存储设备。' },
          },
          {
            '@type': 'Question',
            name: '720 枚触点如何计算？',
            acceptedAnswer: { '@type': 'Answer', text: '720 枚触点均位于贴身织层，舱罩触点单独计数。独立通道数、采样率与同步误差待实测；体表信号与特定器官神经活动的对应关系尚未验证。产品不用于诊疗。' },
          },
          {
            '@type': 'Question',
            name: '模型在哪里训练？',
            acceptedAnswer: { '@type': 'Answer', text: '训练与存储均部署在你指定的本地设备上。' },
          },
          {
            '@type': 'Question',
            name: '氧舱使用限制',
            acceptedAnswer: { '@type': 'Answer', text: '设计渲染。面罩通气、供氧及睡眠安全尚未验证，请勿照图封闭口鼻、封舱或供氧。' },
          },
          {
            '@type': 'Question',
            name: 'SE BCI-16 单独定价吗？',
            acceptedAnswer: { '@type': 'Answer', text: '独立定价 ¥5,999。发售时间待定。' },
          },
        ],
      }
    default:
      return null
  }
}
