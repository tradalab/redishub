"use client"

import { useMemo } from "react"
import { useQuery } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import type { ScorixGrantResourceType, ScorixGrantSubjectChoice, ScorixTeamPage, ScorixUserPage } from "@tradalab/lyra/blocks"
import scorix from "@/lib/scorix"
import { RESOURCE_CONNECTION, RESOURCE_GROUP } from "@/lib/access"
import { useConnectionList } from "@/hooks/api/connection.api"
import { useGroupList } from "@/hooks/api/group.api"

const DIRECTORY_PAGE = 500

export const SUBJECTS_QUERY_KEY = ["grant-subjects"] as const

export function useGrantSubjects(enabled: boolean): ScorixGrantSubjectChoice[] | undefined {
  const q = useQuery({
    queryKey: SUBJECTS_QUERY_KEY,
    enabled,
    queryFn: async () => {
      const [users, teams] = await Promise.all([
        scorix.invoke<ScorixUserPage>("sys:auth:users:list", { prefix: "", cursor: "", limit: DIRECTORY_PAGE }),
        scorix.invoke<ScorixTeamPage>("sys:auth:teams:list", { cursor: "", limit: DIRECTORY_PAGE }),
      ])
      return [
        ...(users.users ?? []).map(u => ({ kind: "user" as const, id: u.id, label: u.name ? `${u.login} (${u.name})` : u.login })),
        ...(teams.teams ?? []).map(t => ({ kind: "team" as const, id: t.id, label: t.name })),
      ]
    },
  })
  return enabled ? q.data : undefined
}

export function useGrantResourceTypes(): ScorixGrantResourceType[] {
  const { t } = useTranslation()
  const { data: connections = [] } = useConnectionList()
  const { data: groups = [] } = useGroupList()
  return useMemo(
    () => [
      { type: RESOURCE_CONNECTION, label: t("access_resource_connection"), choices: connections.map(c => ({ id: c.id, label: c.name || c.id })) },
      { type: RESOURCE_GROUP, label: t("access_resource_group"), choices: groups.map(g => ({ id: g.id, label: g.name || g.id })) },
    ],
    [connections, groups, t]
  )
}
