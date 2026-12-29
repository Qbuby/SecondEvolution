import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'

const STORAGE_KEY = 'se-lang'

interface LangValue {
  en: boolean
  setEn: (v: boolean) => void
  /** Pick by current language: tr('中文', 'English') */
  tr: <T>(zh: T, en: T) => T
}

const LangContext = createContext<LangValue | null>(null)

function initial(): boolean {
  try {
    return localStorage.getItem(STORAGE_KEY) === 'en'
  } catch {
    return false
  }
}

export function LangProvider({ children }: { children: ReactNode }) {
  const [en, setEn] = useState(initial)

  useEffect(() => {
    document.documentElement.lang = en ? 'en' : 'zh-CN'
    try {
      localStorage.setItem(STORAGE_KEY, en ? 'en' : 'zh')
    } catch {
      /* storage unavailable */
    }
  }, [en])

  const value = useMemo<LangValue>(
    () => ({ en, setEn, tr: (zh, eng) => (en ? eng : zh) }),
    [en],
  )
  return <LangContext.Provider value={value}>{children}</LangContext.Provider>
}

export function useLang(): LangValue {
  const ctx = useContext(LangContext)
  if (!ctx) throw new Error('useLang must be used inside <LangProvider>')
  return ctx
}
