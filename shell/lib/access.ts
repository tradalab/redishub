import { roles, type ScorixPermission, type SearchPresetItem, type UserConnectionItem } from "@/types"
import { stepUpUrl } from "@/lib/auth-errors"

export const USERS_MANAGE: ScorixPermission = "scorix.users.manage"
export const ROLES_GRANT: ScorixPermission = "scorix.roles.grant"
export const SESSIONS_REVOKE: ScorixPermission = "scorix.sessions.revoke"
export const AUDIT_READ: ScorixPermission = "scorix.audit.read"
export const CONNECTION_ADMIN: ScorixPermission = "connection.admin"
export const CONNECTION_WRITE: ScorixPermission = "connection.write"
export const RESOURCE_CONNECTION = "connection"
export const RESOURCE_GROUP = "connection_group"
export const SHAREABLE_ROLES = ["read", "write"]

export function roleLabelKey(role: string): string | null {
  return (roles as readonly string[]).includes(role) ? `role_${role}` : null
}

export function canManageUsers(me: { permissions?: string[] } | null | undefined): boolean {
  return holds(me, USERS_MANAGE)
}

export function canGrantRoles(me: { permissions?: string[] } | null | undefined): boolean {
  return holds(me, ROLES_GRANT)
}

export function canListSubjects(me: { permissions?: string[] } | null | undefined): boolean {
  return canManageUsers(me) && canGrantRoles(me)
}

export function signInPageIsLocal(login: string): boolean {
  return stepUpUrl(login, "/") !== null
}

export function stepUpMinutes(seconds: number | undefined): number {
  return seconds && Number.isFinite(seconds) && seconds > 0 ? Math.max(1, Math.round(seconds / 60)) : 0
}

export function holds(me: { permissions?: string[] } | null | undefined, permission: ScorixPermission): boolean {
  return me?.permissions?.includes(permission) ?? false
}

export function ownedKey(base: string, owner: string): string {
  return owner ? `${base}:${owner}` : base
}

export function principalKey(me: { kind?: string; id?: string } | null | undefined): string {
  return me?.kind && me.id ? `${me.kind}:${me.id}` : ""
}

export function mayChangePreset(p: Pick<SearchPresetItem, "shared">, mayShare: boolean): boolean {
  return !p.shared || mayShare
}

export interface QuickConnections {
  pinned: string[]
  recent: string[]
}

export function quickConnections(items: readonly UserConnectionItem[], known: ReadonlySet<string>, recentMax = 5): QuickConnections {
  const live = items.filter(i => known.has(i.connection_id))
  const pinned = live.filter(i => i.pinned).map(i => i.connection_id)
  const recent = live
    .filter(i => !i.pinned && i.last_opened > 0)
    .sort((a, b) => b.last_opened - a.last_opened)
    .slice(0, recentMax)
    .map(i => i.connection_id)
  return { pinned, recent }
}
