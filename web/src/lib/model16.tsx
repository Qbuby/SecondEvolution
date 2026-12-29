import { createContext, useContext, useMemo, useState, type ReactNode } from 'react'

interface Model16Value {
  chosen16: number
  setChosen16: (i: number) => void
}

const Model16Context = createContext<Model16Value | null>(null)

/** Selected SE BCI-16 style (0 band, 1 frame, 2 over-ear), shared across routes. */
export function Model16Provider({ children }: { children: ReactNode }) {
  const [chosen16, setChosen16] = useState(0)
  const value = useMemo<Model16Value>(() => ({ chosen16, setChosen16 }), [chosen16])
  return <Model16Context.Provider value={value}>{children}</Model16Context.Provider>
}

export function useModel16(): Model16Value {
  const ctx = useContext(Model16Context)
  if (!ctx) throw new Error('useModel16 must be used inside <Model16Provider>')
  return ctx
}
