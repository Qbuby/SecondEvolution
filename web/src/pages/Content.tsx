import { useLang } from '../lib/i18n'
import {
  contents, faqs, limits, longEdit, modelName, names, notice, pair,
  specsCompute, specsSkin, tr, type AssetKey,
} from '../lib/catalog'
import { useVariant } from '../lib/variant'
import {
  Act, Buy, Deck, Details, Eyebrow, Photo, Podium, Price, Specs,
} from '../components/Shell'

export function Design({ onOpen }: { onOpen: (k: AssetKey) => void }) {
  const { en } = useLang()
  const { variant, choose } = useVariant()

  return (
    <>
      <section className="wrap pagehead compact">
        <Eyebrow>SE COCOON　 /　 ARCHITECTURE</Eyebrow>
        <h1>{tr('技术架构', 'Architecture', en)}</h1>
        <div className="actionsSE">
          <Act to="/design#section-skin">{tr('电极布局', 'Contacts', en)}</Act>
          <Act to="/design#section-shell">{tr('茧形氧舱', 'Canopy', en)}</Act>
          <Act to="/design#section-compute">{tr('本地计算', 'Computing', en)}</Act>
        </div>
      </section>

      <section id="section-skin" className="wrap editorial noTop">
        <Photo k="skin" eager onOpen={onOpen} />
        <div>
          <Eyebrow>01　 /　 SENSOR ARRAY</Eyebrow>
          <h2>{tr('720 枚织物触点', '720 textile contacts', en)}</h2>
          <Specs rows={specsSkin(en)} />
          <Details
            heading={tr('触点与通道', 'Contacts and channels', en)}
            body={tr(
              '720 指皮肤接触点的数量。独立通道数取决于电极配对、参考电极和采集电路。',
              '720 counts points of skin contact. Channel count depends on electrode pairing, reference and acquisition circuitry.',
              en,
            )}
          />
          <small>{limits(en)}</small>
        </div>
      </section>

      <section className="dark shellSpec" id="section-shell">
        <div className="wrap">
          <div className="introline">
            <div>
              <Eyebrow>02　 /　 CHAMBER</Eyebrow>
              <h2>{tr('茧形氧舱', 'Cocoon chamber', en)}</h2>
            </div>
            <p>{tr(
              '三款舱罩共用同一舱底。银白软垫从头枕延伸至足端。',
              'All three canopies share the same base, lined in quilted silver from head to toe.',
              en,
            )}</p>
          </div>
          <Deck variant={variant} choose={choose} />
          <div className="editorial">
            <Podium variant={variant} onOpen={onOpen} />
            <div>
              <h3 data-title>{names(en)[variant]}</h3>
              <p data-long>{longEdit(en)[variant]}</p>
              <small>{tr('舱罩上的触点不计入贴身织层的 720 枚触点。', 'Contacts on the canopy are separate from the 720 textile contacts.', en)}</small>
              <Buy text={tr('定制此款', 'Select canopy', en)} />
            </div>
          </div>
          <small>{notice(en)}</small>
        </div>
      </section>

      <section className="wrap editorial reverse" id="section-compute">
        <Photo k="line" onOpen={onOpen} />
        <div>
          <Eyebrow>03　 /　 LOCAL COMPUTING</Eyebrow>
          <h2>{tr('本地信号处理', 'On-site processing', en)}</h2>
          <p>{pair(en)}</p>
          <Specs rows={specsCompute(en)} />
        </div>
      </section>

      <section className="paper">
        <div className="wrap finish">
          <Price />
          <p>{tr('含定制织层、氧舱与本地算力部署', 'Textile, oxygen chamber and on-site computing included', en)}</p>
          <Buy />
        </div>
      </section>
    </>
  )
}

export function Support() {
  const { en } = useLang()
  return (
    <section className="wrap simple">
      <div>
        <Eyebrow>SUPPORT</Eyebrow>
        <h1>{tr('支持', 'Support', en)}</h1>
        <div className="actionsSE">
          <Buy />
          <Act to="/hardware#section-specs">{tr('SE BCI-16 技术规格', 'SE BCI-16 specs', en)}</Act>
        </div>
      </div>
      <div>
        {faqs(en).map(([heading, body]) => <Details key={heading} heading={heading} body={body} />)}
      </div>
    </section>
  )
}

export function About({ onOpen }: { onOpen: (k: AssetKey) => void }) {
  const { en } = useLang()
  return (
    <section className="dark closeup bio">
      <Photo k="macro" eager onOpen={onOpen} />
      <div>
        <Eyebrow>SE　 /　 SECOND EVOLUTION</Eyebrow>
        <h1>{tr('第二次进化', 'SecondEvolution', en)}</h1>
        <p>{tr(
          '我们开发非侵入式脑机接口，研究如何同步记录脑电与全身电生理信号。',
          'We build non-invasive brain–computer interfaces to study the relationship between scalp EEG and electrical activity across the body.',
          en,
        )}</p>
        <div className="actionsSE">
          <Act to="/design">{modelName(en)}</Act>
          <Act to="/hardware">SE BCI-16</Act>
        </div>
      </div>
    </section>
  )
}
