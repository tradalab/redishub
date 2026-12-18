"use client"

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { pin } from "@/api"
import type { UserConnectionItem } from "@/types"

export const PIN_QUERY_KEY = ["user-connections"]

export function usePinList() {
  return useQuery<UserConnectionItem[]>({
    queryKey: PIN_QUERY_KEY,
    queryFn: async () => {
      const res = await pin.list({})
      return res.items || []
    },
  })
}

export function useSetPinned() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (vars: { connectionId: string; pinned: boolean }) => pin.set({ connection_id: vars.connectionId, pinned: vars.pinned }),
    onSuccess: () => qc.invalidateQueries({ queryKey: PIN_QUERY_KEY }),
  })
}
