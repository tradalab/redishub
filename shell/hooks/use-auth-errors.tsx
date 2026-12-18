"use client"

import { useCallback } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "@tradalab/lyra/ui"
import { useConfirm } from "@tradalab/lyra/blocks"
import { deniedOf, stepUpOf, stepUpUrl } from "@/lib/auth-errors"

export function useStepUp() {
  const { t } = useTranslation()
  const confirm = useConfirm()

  return useCallback(
    async (e: unknown): Promise<boolean> => {
      const step = stepUpOf(e)
      if (!step) return false
      const url = stepUpUrl(step.login, window.location.pathname + window.location.search + window.location.hash)
      if (!url) {
        toast.add({ title: t("step_up_unavailable"), type: "error" })
        return true
      }
      const ok = await confirm({
        title: t("step_up_title"),
        description: step.maxAgeMinutes ? t("step_up_desc", { minutes: step.maxAgeMinutes }) : t("step_up_desc_now"),
        confirmText: t("step_up_confirm"),
      })
      if (ok) window.location.assign(url)
      return true
    },
    [confirm, t]
  )
}

export function useDeniedText() {
  const { t } = useTranslation()
  return useCallback(
    (e: unknown): string | null => {
      const denied = deniedOf(e)
      if (!denied) return null
      if (!denied.permission) return t("denied_generic")
      return denied.command
        ? t("console_denied", { command: denied.command, permission: denied.permission })
        : t("denied_message", { permission: denied.permission })
    },
    [t]
  )
}
