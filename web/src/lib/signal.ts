/**
 * Synthetic signal models used by the Signal Studio demos.
 *
 * Nothing here is measured: amplitudes are relative and delays are preset.
 * This mirrors the original page's `signal`/`csv` (breathing) and `SE16Sim`
 * (16-channel EEG) generators exactly, so exported CSVs match the source page.
 */

export const RATES = [0.22, 0.13, 0.27]
export const PHASES = [0, 0.36, 0.8]
export const SCENES = ['rest', 'slow', 'quick'] as const
export const DURATION = 30

/** Breathing trace: [chest, abdomen, silk] relative amplitudes. */
export function signal(mode: number, t: number): [number, number, number] {
  const f = RATES[mode]
  const wave = (freq: number, delay = 0) => Math.sin(2 * Math.PI * freq * (t - delay))
  return [
    0.75 * wave(f),
    0.58 * wave(f, 0.36) + 0.065 * wave(2 * f),
    0.42 * wave(f, 0.8) + 0.04 * wave(3 * f),
  ]
}

/** Full breathing sample CSV: 3 scenes x 1500 rows (20 ms step). */
export function csv(): string {
  const rows = ['scene,time_s,chest,abdomen,fabric']
  SCENES.forEach((name, m) => {
    for (let i = 0; i < 1500; i++) {
      rows.push([name, (i / 50).toFixed(2), ...signal(m, i / 50).map(n => n.toFixed(5))].join(','))
    }
  })
  return rows.join('\n')
}

/** One breathing scene only, with the header. */
export function sceneCsv(mode: number): string {
  const lines = csv().split('\n')
  const start = 1 + mode * 1500
  return [lines[0], ...lines.slice(start, start + 1500)].join('\n')
}

/* ------------------------------------------------------------------ */
/* SE BCI-16: 16-channel synthetic EEG generator                        */
/* ------------------------------------------------------------------ */

export const SE16 = (() => {
  const labels = ['Fp1', 'Fp2', 'F7', 'F3', 'F4', 'F8', 'T7', 'C3', 'C4', 'T8', 'P7', 'P3', 'P4', 'P8', 'O1', 'O2']
  const rate = 250

  function sample(i: number, t: number, hz = 10): number {
    const wave = (f: number, p: number) => Math.sin(2 * Math.PI * f * t + p)
    const p = (i % 2 ? 0.85 : 0) + i * 0.46
    return (
      (0.38 + 0.12 * wave(0.35 + i * 0.04, p) + 0.01 * i) * wave(hz, p) +
      0.14 * wave(3.7 + i * 0.18, p * 2) +
      0.09 * wave(18.6 + i * 0.25, p * 0.65) +
      0.05 * wave(35.6 - i * 0.31, p)
    )
  }

  /** Ten seconds at 250 Hz across all sixteen channels. */
  function csv(hz = 10): string {
    const rows = [['time_s', 'synthetic_hz', ...labels].join(',')]
    for (let j = 0; j < rate * 10; j++) {
      const t = j / rate
      rows.push([t.toFixed(3), hz, ...labels.map((_, i) => sample(i, t, hz).toFixed(5))].join(','))
    }
    return rows.join('\n')
  }

  return { labels, rate, sample, csv }
})()

/** SVG path data for one SE BCI-16 channel over a `length`-second window. */
export function wave16(i: number, start: number, hz: number, length = 2): string {
  let d = ''
  for (let n = 0; n <= length * 250; n++) {
    d += (n ? 'L' : 'M') + n + ' ' + (50 - 51 * SE16.sample(i, (start + n / 250) % 10, hz)).toFixed(1)
  }
  return d
}

/* ------------------------------------------------------------------ */
/* Three-channel EEG demo (forehead / crown / temple)                   */
/* ------------------------------------------------------------------ */

export const BRAIN_HZ = [6, 10, 18]

export function simulatedEEG(p: number, t: number): [number, number, number] {
  const wave = (f: number, d: number) => Math.sin(t * Math.PI * 2 * f + d)
  const k = BRAIN_HZ[p]
  return [0, 1, 2].map(i => {
    const d = i * 0.67
    return (
      (0.45 + 0.12 * wave(0.73 + 0.21 * i, d)) * wave(k, d) +
      0.13 * wave(k * 0.51 + 0.47 * i, 1.2 + d) +
      0.08 * wave(22 + i * 0.25, 0.85 * d) +
      0.055 * wave(34 - i * 1.87, d)
    )
  }) as [number, number, number]
}

/** 30 seconds of the three-channel EEG demo at 250 Hz, for one preset index. */
export function brainCsv(preset: number): string {
  const rows = ['simulation,time_s,frontal_relative,crown_relative,temporal_relative']
  for (let n = 0; n < 7500; n++) {
    rows.push(['synthetic_' + BRAIN_HZ[preset] + 'Hz', (n / 250).toFixed(3), ...simulatedEEG(preset, n / 250).map(x => x.toFixed(5))].join(','))
  }
  return rows.join('\n')
}
