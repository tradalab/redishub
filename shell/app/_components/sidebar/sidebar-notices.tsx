"use client"

import { useEffect, useState } from "react"
import { BellIcon } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Dialog, DialogContent, DialogHeader, DialogTitle, SidebarMenuButton, SidebarMenuItem } from "@tradalab/lyra/ui"
import { ScorixMfaEnroll, ScorixNoticesBell } from "@tradalab/lyra/blocks"
import scorix, { webModeReady } from "@/lib/scorix"
import { writeClipboard } from "@/api/modules"
import { useAccessLabels } from "@/hooks/use-access-labels"
import { useScorixStepUp } from "@/hooks/use-scorix-step-up"

export function SidebarNotices() {
  const { t } = useTranslation()
  const labels = useAccessLabels()
  const stepUp = useScorixStepUp()
  const [web, setWeb] = useState(false)
  const [enrolling, setEnrolling] = useState(false)

  useEffect(() => {
    let live = true
    webModeReady().then(
      w => live && setWeb(w),
      () => undefined
    )
    return () => {
      live = false
    }
  }, [])

  if (!web) return null
  return (
    <SidebarMenuItem>
      <ScorixNoticesBell
        bridge={scorix}
        stepUp={stepUp}
        labels={labels.notices}
        formatTime={labels.formatTime}
        roleLabel={labels.roleLabel}
        side="right"
        onEnrolMfa={() => setEnrolling(true)}
        trigger={(unread, label) => (
          <SidebarMenuButton tooltip={{ children: label, hidden: false }} aria-label={label} className="relative px-2.5 md:px-2">
            <BellIcon />
            {unread > 0 ? <span aria-hidden className="absolute top-1 left-5 size-2 rounded-full bg-destructive" /> : null}
            <span>{t("notices_title")}</span>
          </SidebarMenuButton>
        )}
      />
      <Dialog open={enrolling} onOpenChange={setEnrolling}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>{t("access_mfa_title")}</DialogTitle>
          </DialogHeader>
          <ScorixMfaEnroll bridge={scorix} stepUp={stepUp} labels={labels.mfa} formatTime={labels.formatTime} copy={writeClipboard} />
        </DialogContent>
      </Dialog>
    </SidebarMenuItem>
  )
}
