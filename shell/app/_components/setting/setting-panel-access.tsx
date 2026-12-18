"use client"

import * as React from "react"
import { UsersRound } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Dialog, DialogContent, DialogHeader, DialogTitle, Tabs, TabsContent, TabsList, TabsTrigger } from "@tradalab/lyra/ui"
import {
  ScorixAuditTable,
  ScorixBlockedSignIns,
  ScorixExplain,
  ScorixGrantsEditor,
  ScorixInvitesList,
  ScorixMfaEnroll,
  ScorixMySignIns,
  ScorixPasskeys,
  ScorixProfile,
  ScorixSessionsList,
  ScorixTeamsEditor,
  ScorixTokensList,
  ScorixUsersTable,
  type ScorixStepUpOptions,
  type ScorixUser,
} from "@tradalab/lyra/blocks"
import { useQueryClient } from "@tanstack/react-query"
import scorix, { webModeReady } from "@/lib/scorix"
import { writeClipboard } from "@/api/modules"
import { permissions, roles } from "@/types"
import { AUDIT_READ, canGrantRoles, canListSubjects, canManageUsers, holds, SESSIONS_REVOKE } from "@/lib/access"
import { useAccessLabels } from "@/hooks/use-access-labels"
import { useScorixStepUp } from "@/hooks/use-scorix-step-up"
import { useScorixMe } from "@/hooks/use-access"
import { SUBJECTS_QUERY_KEY, useGrantResourceTypes, useGrantSubjects } from "@/hooks/use-grant-choices"

const ROLES = [...roles]
const PERMISSIONS = [...permissions]

export function useAccessPanel() {
  const { t } = useTranslation()
  const [web, setWeb] = React.useState(false)

  React.useEffect(() => {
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
  return { key: "access", label: t("access_title"), icon: UsersRound, content: <SettingPanelAccess /> }
}

function usePasskeysOn(): boolean {
  const [on, setOn] = React.useState(false)
  React.useEffect(() => {
    let live = true
    scorix.invoke("sys:auth:me:passkeys:list").then(
      () => live && setOn(true),
      () => undefined
    )
    return () => {
      live = false
    }
  }, [])
  return on
}

function SettingPanelAccess() {
  const { t } = useTranslation()
  const me = useScorixMe()
  const labels = useAccessLabels()
  const stepUp = useScorixStepUp()
  const [viewing, setViewing] = React.useState<ScorixUser | null>(null)
  const passkeys = usePasskeysOn()
  const manager = canManageUsers(me)
  const granter = canGrantRoles(me)
  const auditor = holds(me, AUDIT_READ)
  const subjects = useGrantSubjects(canListSubjects(me))
  const [invited, setInvited] = React.useState(0)
  const resourceTypes = useGrantResourceTypes()
  const qc = useQueryClient()
  if (!me) return null
  const shared = { bridge: scorix, stepUp, formatTime: labels.formatTime, copy: writeClipboard, roleLabel: labels.roleLabel }
  const subjectsChanged = () => void qc.invalidateQueries({ queryKey: SUBJECTS_QUERY_KEY })

  return (
    <Tabs
      defaultValue={manager ? "users" : granter ? "grants" : "sessions"}
      className="min-w-0"
      onValueChange={v => (v === "grants" || v === "explain") && subjectsChanged()}
    >
      <TabsList>
        {manager ? <TabsTrigger value="users">{t("access_tab_users")}</TabsTrigger> : null}
        {granter ? <TabsTrigger value="teams">{t("access_tab_teams")}</TabsTrigger> : null}
        {granter ? <TabsTrigger value="grants">{t("access_tab_access")}</TabsTrigger> : null}
        {granter ? <TabsTrigger value="explain">{t("access_tab_explain")}</TabsTrigger> : null}
        {auditor ? <TabsTrigger value="audit">{t("access_tab_audit")}</TabsTrigger> : null}
        <TabsTrigger value="sessions">{t("access_tab_sessions")}</TabsTrigger>
        <TabsTrigger value="account">{t("access_tab_account")}</TabsTrigger>
      </TabsList>
      {manager ? (
        <TabsContent value="users" className="flex flex-col gap-6 pt-2">
          <ScorixUsersTable
            {...shared}
            labels={labels.users}
            tokenLabels={labels.tokens}
            roles={ROLES}
            selfId={me.kind === "user" ? me.id : undefined}
            rowActions={user => [{ label: t("access_user_access"), onSelect: () => setViewing(user) }]}
            onInvited={() => setInvited(n => n + 1)}
          />
          <UserAccessDialog user={viewing} stepUp={stepUp} sessions={holds(me, SESSIONS_REVOKE)} onClose={() => setViewing(null)} />
          <section className="flex flex-col gap-3">
            <h3 className="text-sm font-medium">{t("access_invites")}</h3>
            <p className="text-sm text-muted-foreground">{t("access_invites_hint")}</p>
            <ScorixInvitesList {...shared} labels={labels.invites} refresh={invited} />
          </section>
          <section className="flex flex-col gap-3">
            <h3 className="text-sm font-medium">{t("access_blocked")}</h3>
            <p className="text-sm text-muted-foreground">{t("access_blocked_hint")}</p>
            <ScorixBlockedSignIns {...shared} labels={labels.blocked} />
          </section>
        </TabsContent>
      ) : null}
      {granter ? (
        <TabsContent value="teams" className="pt-2">
          <ScorixTeamsEditor {...shared} labels={labels.teams} />
        </TabsContent>
      ) : null}
      {granter ? (
        <TabsContent value="grants" className="flex flex-col gap-3 pt-2">
          <p className="text-sm text-muted-foreground">{t("access_grants_tab_hint")}</p>
          <ScorixGrantsEditor {...shared} labels={labels.grants} roles={ROLES} subjects={subjects} resourceTypes={resourceTypes} />
        </TabsContent>
      ) : null}
      {granter ? (
        <TabsContent value="explain" className="flex flex-col gap-3 pt-2">
          <p className="text-sm text-muted-foreground">{t("access_explain_hint")}</p>
          <ScorixExplain {...shared} labels={labels.explain} subjects={subjects} permissions={PERMISSIONS} resourceTypes={resourceTypes} />
        </TabsContent>
      ) : null}
      {auditor ? (
        <TabsContent value="audit" className="pt-2">
          <ScorixAuditTable {...shared} labels={labels.audit} />
        </TabsContent>
      ) : null}
      <TabsContent value="sessions" className="flex flex-col gap-3 pt-2">
        <p className="text-sm text-muted-foreground">{t("access_sessions_hint")}</p>
        <ScorixSessionsList {...shared} labels={labels.sessions} onSignedOut={() => window.location.reload()} />
      </TabsContent>
      <TabsContent value="account" className="flex flex-col gap-6 pt-2">
        <ScorixProfile {...shared} labels={labels.profile} />
        <ScorixMfaEnroll {...shared} labels={labels.mfa} />
        <section className="flex flex-col gap-3">
          <h3 className="text-sm font-medium">{t("access_tokens")}</h3>
          <p className="text-sm text-muted-foreground">{t("access_tokens_hint")}</p>
          <ScorixTokensList {...shared} labels={labels.tokens} />
        </section>
        {passkeys ? (
          <section className="flex flex-col gap-3">
            <h3 className="text-sm font-medium">{t("access_passkeys")}</h3>
            <ScorixPasskeys {...shared} labels={labels.passkeys} />
          </section>
        ) : null}
        <section className="flex flex-col gap-3">
          <h3 className="text-sm font-medium">{t("access_my_sign_ins")}</h3>
          <ScorixMySignIns {...shared} labels={labels.signIns} />
        </section>
      </TabsContent>
    </Tabs>
  )
}

function UserAccessDialog({
  user,
  stepUp,
  sessions,
  onClose,
}: {
  user: ScorixUser | null
  stepUp: ScorixStepUpOptions
  sessions: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const labels = useAccessLabels()
  const shared = { bridge: scorix, stepUp, formatTime: labels.formatTime, copy: writeClipboard, roleLabel: labels.roleLabel }

  return (
    <Dialog open={user !== null} onOpenChange={open => !open && onClose()}>
      <DialogContent className="sm:max-w-3xl">
        {user ? (
          <>
            <DialogHeader>
              <DialogTitle>{t("access_user_access_title", { login: user.login })}</DialogTitle>
            </DialogHeader>
            <Tabs defaultValue={sessions ? "sessions" : "tokens"} className="min-w-0">
              <TabsList>
                {sessions ? <TabsTrigger value="sessions">{t("access_tab_sessions")}</TabsTrigger> : null}
                <TabsTrigger value="tokens">{t("access_tokens")}</TabsTrigger>
              </TabsList>
              {sessions ? (
                <TabsContent value="sessions" className="pt-2">
                  <ScorixSessionsList key={user.id} {...shared} userId={user.id} labels={labels.sessions} />
                </TabsContent>
              ) : null}
              <TabsContent value="tokens" className="pt-2">
                <ScorixTokensList key={user.id} {...shared} userId={user.id} service={user.kind === "service"} labels={labels.tokens} />
              </TabsContent>
            </Tabs>
          </>
        ) : null}
      </DialogContent>
    </Dialog>
  )
}
