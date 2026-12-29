import { useLang } from '../lib/i18n'
import { useModel16 } from '../lib/model16'
import { adcNote, form16, spec16, tr, type AssetKey } from '../lib/catalog'
import { Details, Eyebrow, KitIntro, Photo, Specs } from '../components/Shell'

export default function Hardware({ onOpen }: { onOpen: (k: AssetKey) => void }) {
  const { en } = useLang()
  const { chosen16 } = useModel16()
  const m = form16(chosen16, en)

  return (
    <>
      <KitIntro full onOpen={onOpen} />
      <section id="section-band" className="wrap engineering">
        <Photo k={m.portrait} className="portrait" onOpen={onOpen} />
        <div>
          <Eyebrow>01　 /　 ELECTRODES</Eyebrow>
          <h2 data-model-title>{m.title}</h2>
          <p data-model-copy>{m.body}</p>
        </div>
      </section>

      <section className="paper" id="section-specs">
        <div className="wrap engineering core16">
          <div>
            <Eyebrow>02　 /　 SPECIFICATIONS</Eyebrow>
            <h2>{tr('技术规格', 'Technical specifications', en)}</h2>
            <p className="specForm">SE BCI-16　/　<span data-model-label>{m.label}</span></p>
          </div>
          <div>
            <Specs rows={spec16(en, m.contacts)} />
            <Details heading={tr('参数说明', 'Specification notes', en)} body={adcNote(en)} />
          </div>
        </div>
      </section>
    </>
  )
}
