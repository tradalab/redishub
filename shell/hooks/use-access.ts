"use client"

import { useMemo } from "react"
import { useQuery } from "@tanstack/react-query"
import { useScorixCan, type ScorixCanCheck, type ScorixMe } from "@tradalab/lyra/blocks"
import scorix, { isWebMode } from "@/lib/scorix"
import type { ScorixPermission } from "@/types"

export const ME_QUERY_KEY = ["scorix-me"] as const

const NOTHING: ScorixCanCheck[] = []

export function useScorixMe(): ScorixMe | null {
  const q = useQuery({
    queryKey: ME_QUERY_KEY,
    queryFn: () => scorix.invoke<ScorixMe>("sys:auth:me"),
    staleTime: Infinity,
    retry: false,
  })
  return q.data ?? null
}

export function useHolds(permissions: readonly ScorixPermission[]): boolean[] | null {
  const web = isWebMode()
  const me = useScorixMe()
  const ask = web && me !== null && !me.permissionsKnown
  const checks = useMemo(() => (ask ? permissions.map(permission => ({ permission })) : NOTHING), [ask, permissions])
  const asked = useScorixCan(scorix, checks)
  if (!web) return permissions.map(() => true)
  if (!me) return null
  if (me.permissionsKnown) return permissions.map(p => me.permissions?.includes(p) ?? false)
  return asked
}

export function useHoldsOn(permission: ScorixPermission, resources: readonly { type: string; id: string }[], everywhere: boolean | null): boolean[] | null {
  const web = isWebMode()
  const ask = web && everywhere === false
  const checks = useMemo(() => (ask ? resources.map(r => ({ permission, resourceType: r.type, resourceId: r.id })) : NOTHING), [ask, permission, resources])
  const asked = useScorixCan(scorix, checks)
  if (!web || everywhere) return resources.map(() => true)
  if (everywhere === null) return null
  return asked
}
