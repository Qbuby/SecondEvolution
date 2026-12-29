/**
 * Single source of truth for v6 copy, prices, image assets and canopy data.
 * Asset filenames are the exact, uncompressed WebP files from the source page.
 */

export const ASSETS = {
  small: '/img/v7-small.webp',
  large: '/img/v7-large.webp',
  full: '/img/v7-full.webp',
  skin: '/img/v7-skin.webp',
  macro: '/img/v7-macro.webp',
  line: '/img/v7-line.webp',
  kit: '/img/v7-kit.webp',
  wear: '/img/v7-wear.webp',
  empty: '/img/v7-empty.webp',
  frame: '/img/v7-frame.webp',
  frameWear: '/img/v7-frameWear.webp',
  arc: '/img/v7-arc.webp',
  arcWear: '/img/v7-arcWear.webp',
} as const

export type AssetKey = keyof typeof ASSETS
export type CanopyKey = 'small' | 'large' | 'full'

export const CASES: CanopyKey[] = ['small', 'large', 'full']
export const PRICE = Object.freeze({ system: 5000000, kit: 5999 })

export const APERTURE: Partial<Record<CanopyKey, string>> = {
  small: 'M101 244 C100 171 149 138 205 142 C302 150 392 244 402 320 C413 384 371 424 300 424 C201 421 104 350 101 244 Z',
  large: 'M82 280 C85 151 172 80 295 107 C391 126 468 170 570 225 C664 277 784 357 783 442 C784 532 612 589 445 584 C250 576 78 466 82 280 Z',
}

export function moneySE(value: number, en: boolean): string {
  return (en ? 'CNY ' : '¥') + value.toLocaleString('en-US')
}

export function cash(n: number, en: boolean): string {
  return moneySE(PRICE.system * n, en)
}

export function unit(en: boolean): string {
  return cash(1, en) + tr(' / 套', ' per system', en)
}

export function modelName(en: boolean): string {
  return tr('天丝茧服', 'SE Cocoon', en)
}

export function tr<T>(zh: T, eng: T, en: boolean): T {
  return en ? eng : zh
}

export function names(en: boolean): [string, string, string] {
  return tr(['小舱口', '大舱口', '全舱口'], ['Compact', 'Extended', 'Panoramic'], en)
}

export function editions(en: boolean): [string, string, string] {
  return tr(
    ['舱罩覆盖头颈', '舱罩延伸至腰部', '全景透明舱罩'],
    ['Head and neck', 'Head to waist', 'Full-length canopy'],
    en,
  )
}

export function longEdit(en: boolean): [string, string, string] {
  return tr(
    [
      '透明舱罩覆盖头颈，肩部以下由天丝织层包覆。',
      '曲面舱罩从头顶延伸至腰际。',
      '一体式透明舱罩从头顶延伸至足端，触点沿两侧弧线排布。',
    ],
    [
      'A clear canopy covers the head and neck. The textile wraps the body below the shoulders.',
      'The curved canopy extends from the crown to the waist.',
      'A single clear canopy spans the body, with contacts along each edge.',
    ],
    en,
  )
}

export function alt(k: AssetKey, en: boolean): string {
  if (CASES.includes(k as CanopyKey)) {
    const i = CASES.indexOf(k as CanopyKey)
    return (
      modelName(en) +
      ' · ' +
      names(en)[i] +
      tr('。', '. ', en) +
      editions(en)[i] +
      tr(
        '。体验者戴着全覆面罩，侧卧在银白软垫上。银色纤线从舱底引出。',
        '. A masked figure reclines on a padded silver lining. A silver filament emerges underneath.',
        en,
      )
    )
  }
  const alts: Record<Exclude<AssetKey, CanopyKey>, string> = {
    skin: tr(
      '天丝织层覆盖头面、指尖和双足，体验者自然侧卧。',
      'The fitted sensing textile covers the head, face, hands and feet of a reclining figure.',
      en,
    ),
    macro: tr('烟银镜片、纵向细褶和头部触点特写', 'Smoked visor, micropleats and contacts across the hood', en),
    line: tr('一束银色编织纤线从茧舱底部延伸而出', 'A single braided silver filament emerges beneath the cocoon', en),
    empty: tr('空舱内的银白绗缝软垫从头枕延伸至足端', 'The empty chamber reveals a quilted silver lining from the headrest to the foot of the bed.', en),
    kit: tr(
      'SE BCI-16 的弧形织带，干电极嵌在内侧，外侧为银白织纹与印有 SecondEvolution 的深色铭牌',
      'SE BCI-16 with a pearl textile band, inset electrodes and a dark SecondEvolution nameplate',
      en,
    ),
    frame: tr('SE BCI-16 悬臂款，开放式支架与独立电极', 'SE BCI-16 Frame with an open structure and individual electrodes', en),
    frameWear: tr('悬臂款佩戴示意，支臂从头顶向两侧展开', 'SE BCI-16 Frame worn with the arms following the scalp', en),
    arc: tr('SE BCI-16 耳机款，三弧头梁与银色耳罩', 'SE BCI-16 Over-ear with three bands and silver earcups', en),
    arcWear: tr('耳机款佩戴示意，织物耳垫贴合耳周', 'SE BCI-16 Over-ear worn with woven cushions around the ears', en),
    wear: tr('SE BCI-16 沿前额与耳上贴合头部，露出双耳', 'SE BCI-16 follows the forehead and curves above the ears', en),
  }
  return alts[k as Exclude<AssetKey, CanopyKey>]
}

export function notice(en: boolean): string {
  return tr(
    '设计渲染。面罩通气、供氧及睡眠安全尚未验证，请勿照图封闭口鼻、封舱或供氧。',
    'Design rendering. Mask airflow, oxygen delivery and sleep safety are unverified. Do not obstruct breathing, seal the chamber or supply oxygen based on these images.',
    en,
  )
}

export function limits(en: boolean): string {
  return tr(
    '独立通道数待定，采样率与同步误差待实测。体表信号与特定器官神经活动的对应关系尚未验证。产品不用于诊疗。',
    'Channel count, sampling rate and timing accuracy await verification. The link between surface signals and neural activity in specific organs remains unverified. No diagnostic or therapeutic use.',
    en,
  )
}

export function contents(en: boolean): string {
  return tr(
    '天丝织层（含全覆面罩、分指手套及足套）、茧形氧舱、数据链路与本地训练及存储设备。',
    'Sensing textile with mask, gloves and enclosed feet, cocoon-shaped oxygen chamber, data link and local hardware for training and storage.',
    en,
  )
}

export function specsHome(en: boolean): SpecRow[] {
  return tr(
    [
      ['输入', '头皮脑电 + 多部位体表电信号'],
      ['对齐', '统一时钟 · 采样时间戳'],
      ['部署', '本地存储与个人模型训练'],
    ],
    [
      ['Input', 'Scalp EEG + surface potentials'],
      ['Alignment', 'Shared clock · timestamps'],
      ['On site', 'Storage and model training'],
    ],
    en,
  )
}

export function specsSkin(en: boolean): SpecRow[] {
  return tr(
    [
      ['点位', '按 720 个穴位布设，每处 1 枚'],
      ['覆盖', '头面、躯干、四肢及手足'],
      ['头部', '头皮脑电（EEG）'],
      ['身体', '多部位体表电位'],
    ],
    [
      ['Layout', 'One contact per selected acupoint'],
      ['Coverage', 'Head, face, torso, limbs, hands and feet'],
      ['Head', 'Scalp EEG'],
      ['Body', 'Surface potentials at multiple sites'],
    ],
    en,
  )
}

export function specsCompute(en: boolean): SpecRow[] {
  return tr(
    [
      ['同步方案', '统一时钟 · 采集端标记时间'],
      ['记录字段', '点位编号、时间戳、电位值'],
      ['数据传输', '舱底有线接口 → 本地计算节点'],
      ['本地部署', '原始记录存储 · 个人模型训练'],
    ],
    [
      ['Timing', 'Shared clock · timestamps at acquisition'],
      ['Record', 'Site ID, timestamp, potential'],
      ['Data path', 'Wired base port → local computer'],
      ['On site', 'Raw data storage and model training'],
    ],
    en,
  )
}

export function pair(en: boolean): string {
  return tr(
    '以采样时间为索引，将头皮脑电与身体各处的电信号逐段配对。',
    'Match scalp EEG and body recordings by acquisition time.',
    en,
  )
}

export function status16(en: boolean): string {
  return tr('硬件设计方案 · 实机性能待验证', 'Hardware design · Device performance unverified', en)
}

export type SpecRow = [string, string]

/** SE BCI-16 styles: 0 band, 1 frame, 2 over-ear. */
export const PAIRS16: [AssetKey, AssetKey][] = [
  ['kit', 'wear'],
  ['frame', 'frameWear'],
  ['arc', 'arcWear'],
]
export const FORM_VIEWS: AssetKey[] = PAIRS16.flat()

export function formNames(en: boolean): [string, string, string] {
  return tr(['织带款', '悬臂款', '耳机款'], ['Band', 'Frame', 'Over-ear'], en)
}

export function formCaption(k: AssetKey, en: boolean): string {
  const i = FORM_VIEWS.indexOf(k)
  if (i < 0) return ''
  return formNames(en)[Math.floor(i / 2)] + (i % 2 ? tr(' · 佩戴', ' · Worn', en) : '')
}

export interface Form16 {
  product: AssetKey
  portrait: AssetKey
  short: string
  title: string
  body: string
  contacts: string
  label: string
}

export function form16(i: number, en: boolean): Form16 {
  const copy = tr(
    [
      ['内嵌干电极', '一体式织带', '沿用天丝茧服的银白织纹。干电极嵌入内衬，采集电路藏在两层织物之间。', '织带内侧嵌入式干电极'],
      ['独立悬臂电极', '开放式悬臂', '弧形支架从头顶向四周展开。每枚干电极由独立悬臂承托，采集电路集成在顶部横梁。', '独立悬臂末端的干电极'],
      ['三弧头梁', '三弧头梁', '三道银弧跨过头顶，电极沿弧带内侧排布。织物耳垫贴合耳周，采集电路收进耳罩。', '沿三道弧带内侧分布'],
    ],
    [
      ['Inset dry electrodes', 'A continuous textile band', 'The silver weave echoes SE Cocoon. Dry electrodes sit in the lining, with acquisition circuitry between the textile layers.', 'Dry electrodes inset in the lining'],
      ['Independent dry electrodes', 'An open frame', 'Each arm carries a dry electrode and flexes independently. The acquisition circuit sits in the bridge at the crown.', 'Dry electrodes on individual arms'],
      ['Three sensing bands', 'Three arcs over the crown', 'Electrodes line the inner curves of three silver bands. Woven cushions surround the ears, with acquisition circuitry inside the earcups.', 'Along the inside of the three bands'],
    ],
    en,
  )[i]
  const [product, portrait] = PAIRS16[i]
  const [short, title, body, contacts] = copy
  return {
    product,
    portrait,
    short: short + ' · ' + tr('双 ADS1299 方案', 'Dual ADS1299 design', en),
    title,
    body,
    contacts,
    label: formNames(en)[i],
  }
}

export function spec16(en: boolean, contacts: string): SpecRow[] {
  return tr(
    [
      ['采集架构', '双 ADS1299，各 8 通道'],
      ['时序设计', '共用时钟与启动信号'],
      ['ADC 标称位数', '24 bit'],
      ['电极结构', contacts],
    ],
    [
      ['Acquisition', '2 × ADS1299, 8 channels each'],
      ['Timing', 'Shared clock and start signal'],
      ['Nominal ADC depth', '24 bit'],
      ['Contacts', contacts],
    ],
    en,
  )
}

export function adcNote(en: boolean): string {
  return tr(
    'ADS1299 为拟选前端。24 bit 指芯片标称分辨率，整机有效位数、输入噪声和电极接触阻抗尚无实测数据。',
    'ADS1299 is the proposed front end. 24 bit denotes nominal converter resolution. System effective resolution, input noise and contact impedance remain unmeasured.',
    en,
  )
}

export function faqs(en: boolean): [string, string][] {
  return [
    [tr('定制包含什么？', 'What is included?', en), unit(en) + tr('。任选一款舱罩。', ' with your choice of canopy. ', en) + contents(en)],
    [
      tr('720 枚触点如何计算？', 'How are contacts counted?', en),
      tr('720 枚触点均位于贴身织层，舱罩触点单独计数。', 'Only the body-facing contacts count towards 720. Canopy contacts are separate. ', en) + limits(en),
    ],
    [
      tr('模型在哪里训练？', 'Where does training run?', en),
      tr('训练与存储均部署在你指定的本地设备上。', 'Model training and storage run on your designated local system.', en),
    ],
    [tr('氧舱使用限制', 'Chamber safety', en), notice(en)],
    [
      tr('SE BCI-16 单独定价吗？', 'Is SE BCI-16 sold separately?', en),
      tr('独立定价 ', 'Separately priced at ', en) + moneySE(PRICE.kit, en) + tr('。发售时间待定。', '. Release date to be confirmed.', en),
    ],
  ]
}

export const GALLERY_ORDER: AssetKey[] = [...CASES, 'empty', 'skin', 'macro', 'line']

/** Lightbox caption: SE BCI-16 views use the style name, canopies their own. */
export function galleryCaption(k: AssetKey, en: boolean): string {
  if (FORM_VIEWS.includes(k)) return formCaption(k, en)
  return {
    small: tr('小舱口', 'Compact', en),
    large: tr('大舱口', 'Extended', en),
    full: tr('全舱口', 'Panoramic', en),
    empty: tr('空舱 · 承托面', 'Interior', en),
    skin: tr('天丝织层', 'Sensing textile', en),
    macro: tr('全覆面罩', 'Veil', en),
    line: tr('舱底接口', 'Concealed link', en),
  }[k as CanopyKey | 'empty' | 'skin' | 'macro' | 'line']
}
