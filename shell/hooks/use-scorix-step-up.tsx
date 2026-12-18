"use client"

import { useMemo } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "@tradalab/lyra/ui"
import { useConfirm, type ScorixStepUp, type ScorixStepUpOptions } from "@tradalab/lyra/blocks"
import { signInPageIsLocal, stepUpMinutes } from "@/lib/access"

export function useScorixStepUp(): ScorixStepUpOptions {
  const { t } = useTranslation()
  const confirm = useConfirm()

  return useMemo(
    () => ({
      confirm: async (ask: ScorixStepUp) => {
        if (!ask.login) return true
        if (!signInPageIsLocal(ask.login)) {
          toast.add({ title: t("step_up_unavailable"), type: "error" })
          return false
        }
        const minutes = stepUpMinutes(ask.maxAge)
        return confirm({
          title: t("step_up_title"),
          description: minutes ? t("step_up_desc", { minutes }) : ask.acr ? t("step_up_desc_acr") : t("step_up_desc_now"),
          confirmText: t("step_up_confirm"),
          cancelText: t("cancel"),
        })
      },
      here: () => window.location.pathname + window.location.search + window.location.hash,
    }),
    [confirm, t]
  )
}
