"use client"

import { useEffect, useState } from "react"
import { useTheme } from "next-themes"
import { isWebMode, webModeReady } from "@/lib/scorix"
import { principalKey } from "@/lib/access"
import { useScorixMe } from "@/hooks/use-access"
import { useSetting, useSettings } from "@/hooks/api/setting.api"
import { scopeCommandHistory } from "@/stores/command.store"

export function UserScope() {
  const me = useScorixMe()
  const { settings, loading } = useSettings()
  const [, saveTheme] = useSetting("theme", { silent: true })
  const { theme, setTheme } = useTheme()
  const [applied, setApplied] = useState(false)

  useEffect(() => {
    webModeReady().then(
      web => !web && void scopeCommandHistory(""),
      () => undefined
    )
  }, [])

  useEffect(() => {
    const owner = principalKey(me)
    if (owner && isWebMode()) void scopeCommandHistory(owner)
  }, [me])

  useEffect(() => {
    if (loading || applied || !isWebMode()) return
    setApplied(true)
    if (settings.theme && settings.theme !== theme) setTheme(settings.theme)
  }, [loading, applied, settings.theme, theme, setTheme])

  useEffect(() => {
    if (!applied || !theme || theme === settings.theme) return
    void saveTheme(theme)
  }, [applied, theme, settings.theme, saveTheme])

  return null
}
