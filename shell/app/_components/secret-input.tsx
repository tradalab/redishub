"use client"

import { useState } from "react"
import { useTranslation } from "react-i18next"
import { CheckIcon } from "lucide-react"
import { Button, Input } from "@tradalab/lyra/ui"
import { cn } from "@/lib/utils"

interface Props {
  value: string | null | undefined
  onChange: (value: string) => void
  isSet?: boolean
  className?: string
  placeholder?: string
}

export function SecretInput({ value, onChange, isSet, className, placeholder }: Props) {
  const { t } = useTranslation()
  const [changing, setChanging] = useState(false)

  if (isSet && !changing) {
    return (
      <div className={cn("flex h-8 items-center gap-2 rounded-md border bg-muted/40 px-3 text-sm", className)}>
        <CheckIcon className="h-3.5 w-3.5 shrink-0 text-emerald-600" />
        <span className="flex-1 truncate text-muted-foreground">{t("secret_set")}</span>
        <Button type="button" size="sm" variant="ghost" className="h-6 px-2 text-xs" onClick={() => setChanging(true)}>
          {t("secret_change")}
        </Button>
      </div>
    )
  }

  return (
    <div className="flex items-center gap-2">
      <Input
        type="password"
        autoComplete="new-password"
        value={value ?? ""}
        onChange={e => onChange(e.target.value)}
        placeholder={isSet ? t("secret_keep_hint") : placeholder}
        autoFocus={changing}
        className={className}
      />
      {isSet && (
        <Button
          type="button"
          size="sm"
          variant="ghost"
          className="h-7 shrink-0 px-2 text-xs"
          onClick={() => {
            onChange("")
            setChanging(false)
          }}
        >
          {t("secret_keep")}
        </Button>
      )}
    </div>
  )
}
