import { useLang } from '../lib/i18n'
import { modelName, specsHome, tr, type AssetKey } from '../lib/catalog'
import { useVariant } from '../lib/variant'
import {
  Act, Buy, Deck, Eyebrow, KitIntro, Podium, Price, Photo, Specs,
} from '../components/Shell'

export default function Home({ onOpen }: { onOpen: (k: AssetKey) => void }) {
  const { en } = useLang()
  const { variant, choose } = useVariant()

  return (
    <>
      <section className="dark hero">
        <div className="wrap mainfold">
          <div className="headline">
            <Eyebrow>SE　 /　 COCOON</Eyebrow>
            <h1>{modelName(en)}</h1>
            <h2>{tr(
              '以脑为枢纽、连接全身多部位器官神经信号的脑机接口',
              'A brain–computer interface linking neural signals from organs throughout the body, with the brain at its centre',
              en,
            )}</h2>
            <p>{tr(
              '720 枚织物触点 · 脑电与体表信号同步采集',
              '720 textile contacts · Synchronized scalp EEG and body potentials.',
              en,
            )}</p>
          </div>
          <Podium variant={variant} onOpen={onOpen} cls="primary" />
          <div className="offer">
            <Price />
            <div className="actionsSE">
              <Buy />
              <Act to="/design">{tr('技术架构', 'Architecture', en)}</Act>
            </div>
          </div>
        </div>
        <div className="wrap"><Deck variant={variant} choose={choose} /></div>
      </section>

      <section className="dark closeup focusMacro">
        <Photo k="macro" onOpen={onOpen} />
        <div>
          <Eyebrow>COCOON　 /　 EEG + BODY</Eyebrow>
          <h2>{tr('同步采集架构', 'Synchronous capture', en)}</h2>
          <Specs rows={specsHome(en)} />
          <Act to="/design#section-skin">{tr('查看设计参数', 'Design parameters', en)}</Act>
        </div>
      </section>

      <KitIntro full={false} onOpen={onOpen} />
    </>
  )
}
