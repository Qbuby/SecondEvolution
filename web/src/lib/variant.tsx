import { createContext, useContext, useMemo, useState, type ReactNode } from 'react'

interface VariantValue {
  variant: number
  choose: (i: number) => void
}

const VariantContext = createContext<VariantValue | null>(null)

/** Selected canopy (0 compact, 1 extended, 2 panoramic), shared across routes. */
export function VariantProvider({ children }: { children: ReactNode }) {
  const [variant, setVariant] = useState(2)
  const value = useMemo<VariantValue>(() => ({ variant, choose: setVariant }), [variant])
  return <VariantContext.Provider value={value}>{children}</VariantContext.Provider>
}

export function useVariant(): VariantValue {
  const ctx = useContext(VariantContext)
  if (!ctx) throw new Error('useVariant must be used inside <VariantProvider>')
  return ctx
}
