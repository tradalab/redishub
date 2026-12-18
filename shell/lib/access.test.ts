import { describe, expect, it } from "vitest"
import {
  canGrantRoles,
  canListSubjects,
  canManageUsers,
  holds,
  mayChangePreset,
  ownedKey,
  principalKey,
  quickConnections,
  roleLabelKey,
  signInPageIsLocal,
  stepUpMinutes,
} from "@/lib/access"

describe("canManageUsers", () => {
  it("is true only when sys:auth:me lists scorix.users.manage", () => {
    expect(canManageUsers({ permissions: ["connection.read", "scorix.users.manage"] })).toBe(true)
    expect(canManageUsers({ permissions: ["connection.read", "scorix.roles.grant", "scorix.tokens.own"] })).toBe(false)
    expect(canManageUsers({})).toBe(false)
    expect(canManageUsers(null)).toBe(false)
  })
})

describe("canGrantRoles", () => {
  it("is true only when sys:auth:me lists scorix.roles.grant", () => {
    expect(canGrantRoles({ permissions: ["scorix.roles.grant"] })).toBe(true)
    expect(canGrantRoles({ permissions: ["scorix.users.manage", "scorix.sessions.revoke"] })).toBe(false)
    expect(canGrantRoles(null)).toBe(false)
  })
})

describe("canListSubjects", () => {
  it("needs both scorix.users.manage and scorix.roles.grant, since it lists users and teams", () => {
    expect(canListSubjects({ permissions: ["scorix.users.manage", "scorix.roles.grant"] })).toBe(true)
    expect(canListSubjects({ permissions: ["scorix.users.manage"] })).toBe(false)
    expect(canListSubjects({ permissions: ["scorix.roles.grant"] })).toBe(false)
  })
})

describe("signInPageIsLocal", () => {
  it("accepts only a path on this site as the page to sign in again", () => {
    expect(signInPageIsLocal("/auth/confirm")).toBe(true)
    expect(signInPageIsLocal("//evil.example/auth")).toBe(false)
    expect(signInPageIsLocal("https://evil.example/auth")).toBe(false)
    expect(signInPageIsLocal("")).toBe(false)
  })
})

describe("stepUpMinutes", () => {
  it("rounds the max age to whole minutes, at least one, and is 0 when there is none", () => {
    expect(stepUpMinutes(900)).toBe(15)
    expect(stepUpMinutes(20)).toBe(1)
    expect(stepUpMinutes(0)).toBe(0)
    expect(stepUpMinutes(undefined)).toBe(0)
    expect(stepUpMinutes(Number.NaN)).toBe(0)
  })
})

describe("holds", () => {
  it("is true only for a permission sys:auth:me lists", () => {
    expect(holds({ permissions: ["connection.admin"] }, "connection.admin")).toBe(true)
    expect(holds({ permissions: ["connection.read"] }, "connection.admin")).toBe(false)
    expect(holds(null, "connection.read")).toBe(false)
  })
})

describe("ownedKey", () => {
  it("namespaces a browser storage key by the signed-in principal and keeps the plain key without one", () => {
    expect(ownedKey("redis-command-history", "user:u1")).toBe("redis-command-history:user:u1")
    expect(ownedKey("redis-command-history", "")).toBe("redis-command-history")
    expect(principalKey({ kind: "user", id: "u1" })).toBe("user:u1")
    expect(principalKey({ kind: "user" })).toBe("")
    expect(principalKey(null)).toBe("")
  })
})

describe("mayChangePreset", () => {
  it("lets anyone change their own preset and only a sharer change a shared one", () => {
    expect(mayChangePreset({ shared: false }, false)).toBe(true)
    expect(mayChangePreset({ shared: true }, false)).toBe(false)
    expect(mayChangePreset({ shared: true }, true)).toBe(true)
  })
})

describe("quickConnections", () => {
  it("lists pins, then the newest opens that are not pinned, and drops connections no longer listed", () => {
    const items = [
      { connection_id: "a", pinned: true, last_opened: 5 },
      { connection_id: "b", pinned: false, last_opened: 9 },
      { connection_id: "c", pinned: false, last_opened: 7 },
      { connection_id: "d", pinned: false, last_opened: 0 },
      { connection_id: "gone", pinned: true, last_opened: 10 },
      { connection_id: "e", pinned: false, last_opened: 1 },
    ]
    expect(quickConnections(items, new Set(["a", "b", "c", "d", "e"]), 2)).toEqual({ pinned: ["a"], recent: ["b", "c"] })
  })
})

describe("roleLabelKey", () => {
  it("names a label for every declared role and none for a role the proto does not declare", () => {
    expect(["read", "write", "owner", "auditor", "operator", "admin"].map(roleLabelKey)).toEqual([
      "role_read",
      "role_write",
      "role_owner",
      "role_auditor",
      "role_operator",
      "role_admin",
    ])
    expect(roleLabelKey("editor")).toBeNull()
  })
})
