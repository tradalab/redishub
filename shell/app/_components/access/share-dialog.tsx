"use client"

import { useCallback, useMemo } from "react"
import { useTranslation } from "react-i18next"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@tradalab/lyra/ui"
import { ScorixGrantsEditor, type ScorixGrantSubjectChoice } from "@tradalab/lyra/blocks"
import { access } from "@/api"
import scorix from "@/lib/scorix"
import { canListSubjects, SHAREABLE_ROLES } from "@/lib/access"
import { useAccessLabels } from "@/hooks/use-access-labels"
import { useScorixStepUp } from "@/hooks/use-scorix-step-up"
import { useScorixMe } from "@/hooks/use-access"
import { useGrantSubjects } from "@/hooks/use-grant-choices"
import { useWhoCanAccess, WhoCanAccess } from "@/app/_components/access/who-can-access"

export interface ShareTarget {
  type: string
  id: string
  name: string
}

const PEOPLE_LIMIT = 20

export function ShareDialog({ target, onClose }: { target: ShareTarget | null; onClose: () => void }) {
  const { t } = useTranslation()
  const labels = useAccessLabels()
  const stepUp = useScorixStepUp()
  const me = useScorixMe()
  const subjects = useGrantSubjects(target !== null && canListSubjects(me))
  const type = target?.type ?? ""
  const id = target?.id ?? ""
  const who = useWhoCanAccess(type, id)
  const subjectLabels = useMemo(
    () => Object.fromEntries((who.data?.holders ?? []).filter(h => h.name).map(h => [`${h.subject_kind}:${h.subject_id}`, h.name])),
    [who.data]
  )
  const searchPeople = useCallback(
    async (query: string): Promise<ScorixGrantSubjectChoice[]> => {
      const r = await access.people({ resource_type: type, resource_id: id, query, limit: PEOPLE_LIMIT })
      return (r.people ?? []).map(p => ({ kind: p.kind === "team" ? "team" : "user", id: p.id, label: p.name }))
    },
    [type, id]
  )

  return (
    <Dialog open={target !== null} onOpenChange={open => !open && onClose()}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-3xl">
        {target ? (
          <>
            <DialogHeader>
              <DialogTitle>{t("share_title", { name: target.name })}</DialogTitle>
              <DialogDescription>{t("share_desc")}</DialogDescription>
            </DialogHeader>
            <ScorixGrantsEditor
              bridge={scorix}
              stepUp={stepUp}
              formatTime={labels.formatTime}
              roleLabel={labels.roleLabel}
              labels={labels.grants}
              resource={{ type: target.type, id: target.id }}
              roles={SHAREABLE_ROLES}
              subjects={subjects}
              searchSubjects={canListSubjects(me) ? undefined : searchPeople}
              subjectLabels={subjectLabels}
            />
            <WhoCanAccess type={target.type} id={target.id} formatTime={labels.formatTime} />
          </>
        ) : null}
      </DialogContent>
    </Dialog>
  )
}
