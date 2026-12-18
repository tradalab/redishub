"use client"

import { useQuery } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import { RefreshCcwIcon } from "lucide-react"
import { Badge, Button, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@tradalab/lyra/ui"
import { access } from "@/api"
import type { AccessHolder } from "@/types"
import { roleLabelKey } from "@/lib/access"

export const WHO_QUERY_KEY = "access-who"

export function useWhoCanAccess(type: string, id: string) {
  return useQuery({
    queryKey: [WHO_QUERY_KEY, type, id],
    queryFn: () => access.who({ resource_type: type, resource_id: id }),
    enabled: type !== "" && id !== "",
  })
}

function viaText(h: AccessHolder, t: (k: string, o?: Record<string, string>) => string): string {
  switch (h.via) {
    case "resource":
      return t("access_via_resource")
    case "group":
      return t("access_via_group", { name: h.via_name || h.via_id })
    case "every":
      return t("access_via_every")
    default:
      return t("access_via_global")
  }
}

function roleText(role: string, t: (k: string) => string): string {
  const key = roleLabelKey(role)
  return key ? t(key) : role
}

export function WhoCanAccess({ type, id, formatTime }: { type: string; id: string; formatTime: (iso: string) => string }) {
  const { t } = useTranslation()
  const q = useWhoCanAccess(type, id)
  const holders = q.data?.holders ?? []

  return (
    <section className="flex min-w-0 flex-col gap-2">
      <div className="flex items-center justify-between gap-2">
        <h3 className="text-sm font-medium">{t("access_who_can_access")}</h3>
        <Button type="button" size="icon" variant="ghost" aria-label={t("refresh")} onClick={() => void q.refetch()}>
          <RefreshCcwIcon className="size-4" />
        </Button>
      </div>
      <p className="text-xs text-muted-foreground">{t("access_who_can_access_hint")}</p>
      {q.isError ? (
        <p className="text-sm text-destructive">{q.error instanceof Error ? q.error.message : t("access_failed")}</p>
      ) : (
        <div className="max-h-72 overflow-y-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{t("access_who")}</TableHead>
                <TableHead>{t("access_role")}</TableHead>
                <TableHead>{t("access_via")}</TableHead>
                <TableHead>{t("access_expires")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {holders.length === 0 && !q.isLoading ? (
                <TableRow>
                  <TableCell colSpan={4} className="text-muted-foreground">
                    {t("access_empty")}
                  </TableCell>
                </TableRow>
              ) : null}
              {holders.map(h => (
                <TableRow key={`${h.subject_kind}:${h.subject_id}:${h.role}:${h.via}:${h.via_id}`}>
                  <TableCell className="whitespace-normal">
                    <div className="flex flex-wrap items-center gap-1">
                      <span>{h.name || h.subject_id}</span>
                      {h.subject_kind === "team" ? <Badge variant="outline">{t("access_team")}</Badge> : null}
                    </div>
                    {h.members && h.members.length > 0 ? (
                      <div className="text-xs text-muted-foreground">{h.members.map(m => m.name || m.id).join(", ")}</div>
                    ) : null}
                  </TableCell>
                  <TableCell>{roleText(h.role, t)}</TableCell>
                  <TableCell className="whitespace-normal">{viaText(h, t)}</TableCell>
                  <TableCell>{h.expires_at ? formatTime(h.expires_at) : t("access_never")}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
      {q.data?.truncated ? <p className="text-xs text-muted-foreground">{t("access_who_truncated")}</p> : null}
    </section>
  )
}
