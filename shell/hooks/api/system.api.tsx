"use client"

import { useQuery } from "@tanstack/react-query"
import { system } from "@/api"
import { env } from "@/api/modules"
import type { SystemInfoRes } from "@/types"

export function useSystemInfo() {
  return useQuery<SystemInfoRes>({
    queryKey: ["system-info"],
    queryFn: () => system.info({}),
    staleTime: Infinity,
  })
}

export function useAppVersion() {
  const q = useQuery({
    queryKey: ["env-info"],
    queryFn: () => env.info(),
    staleTime: Infinity,
  })
  return q.data?.appVersion ?? ""
}
