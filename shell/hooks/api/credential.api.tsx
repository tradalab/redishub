"use client"

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { credential } from "@/api"
import type { CredentialReq } from "@/types"

const BASE = "credential"

export function useCredential(connectionId: string | undefined) {
  return useQuery({
    queryKey: [BASE, connectionId],
    queryFn: () => credential.get({ connection_id: connectionId! }),
    enabled: !!connectionId,
    staleTime: 0,
  })
}

export function useSaveCredential() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (req: CredentialReq) => credential.save(req),
    onSuccess: (_, req) => qc.invalidateQueries({ queryKey: [BASE, req.connection_id] }),
  })
}

export function useDeleteCredential() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (connectionId: string) => credential.delete({ connection_id: connectionId }),
    onSuccess: (_, connectionId) => qc.invalidateQueries({ queryKey: [BASE, connectionId] }),
  })
}
