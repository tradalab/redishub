"use client"

import { useTranslation } from "react-i18next"
import { CheckIcon } from "lucide-react"
import { Button } from "@tradalab/lyra/ui"

export interface StoredSecret {
  name: string
  label: string
  set?: boolean
}

export function StoredSecrets({ secrets, onChange }: { secrets: StoredSecret[]; onChange: (name: string) => void }) {
  const { t } = useTranslation()
  const stored = secrets.filter(s => s.set)
  if (stored.length === 0) return null

  return (
    <div className="mb-4 space-y-1.5 rounded-md border bg-muted/30 px-3 py-2">
      {stored.map(s => (
        <div key={s.name} className="flex items-center gap-2 text-sm">
          <CheckIcon className="h-3.5 w-3.5 shrink-0 text-emerald-600" />
          <span className="flex-1 truncate">
            {s.label}: <span className="text-muted-foreground">{t("secret_set")}</span>
          </span>
          <Button type="button" size="sm" variant="ghost" className="h-6 px-2 text-xs" onClick={() => onChange(s.name)}>
            {t("secret_change")}
          </Button>
        </div>
      ))}
      <p className="text-[11px] leading-tight text-muted-foreground">{t("secret_stored_help")}</p>
    </div>
  )
}
