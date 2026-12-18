"use client"

import { createContext, ReactNode, useCallback, useContext, useMemo, useRef, useState } from "react"
import { CredentialDialog, type CredentialTarget } from "./credential.dialog"

interface Connection {
  id: string
  name: string
}

interface CredentialContextType {
  ask: (connection: Connection) => Promise<boolean>
  manage: (connection: Connection) => void
}

const CredentialContext = createContext<CredentialContextType | null>(null)

export function CredentialProvider({ children }: { children: ReactNode }) {
  const [target, setTarget] = useState<CredentialTarget | null>(null)
  const pending = useRef<((saved: boolean) => void) | null>(null)

  const settle = useCallback((saved: boolean) => {
    pending.current?.(saved)
    pending.current = null
  }, [])

  const ask = useCallback(
    (connection: Connection) =>
      new Promise<boolean>(resolve => {
        settle(false)
        pending.current = resolve
        setTarget({ ...connection, required: true })
      }),
    [settle]
  )

  const manage = useCallback(
    (connection: Connection) => {
      settle(false)
      setTarget({ ...connection, required: false })
    },
    [settle]
  )

  const onClose = useCallback(
    (saved: boolean) => {
      setTarget(null)
      settle(saved)
    },
    [settle]
  )

  const value = useMemo(() => ({ ask, manage }), [ask, manage])

  return (
    <CredentialContext.Provider value={value}>
      {children}
      <CredentialDialog target={target} onClose={onClose} />
    </CredentialContext.Provider>
  )
}

export function useCredentialPrompt() {
  const ctx = useContext(CredentialContext)
  if (!ctx) throw new Error("useCredentialPrompt must be used inside <CredentialProvider>")
  return ctx
}
