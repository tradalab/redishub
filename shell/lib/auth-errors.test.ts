import { describe, expect, it } from "vitest"
import { credentialsRequiredFor, deniedOf, errorCode, stepUpOf, stepUpUrl } from "./auth-errors"

function scorixError(code: string, details?: unknown) {
  return Object.assign(new Error(code), { name: "ScorixError", code, details })
}

describe("errorCode", () => {
  it("reads the code of a bridge error and ignores anything else", () => {
    expect(errorCode(scorixError("denied"))).toBe("denied")
    expect(errorCode(new Error("plain"))).toBeUndefined()
    expect(errorCode("denied")).toBeUndefined()
    expect(errorCode(null)).toBeUndefined()
  })
})

describe("stepUpOf", () => {
  it("turns max_age seconds into whole minutes and keeps the login path", () => {
    expect(stepUpOf(scorixError("step_up_required", { max_age: 300, login: "/auth/confirm" }))).toEqual({
      login: "/auth/confirm",
      maxAgeMinutes: 5,
      protected: false,
    })
  })

  it("says the step-up is for a protected connection only when the server says so", () => {
    expect(stepUpOf(scorixError("step_up_required", { max_age: 300, protected: true }))?.protected).toBe(true)
    expect(stepUpOf(scorixError("step_up_required", { max_age: 300, protected: "yes" }))?.protected).toBe(false)
  })

  it("answers null for every other code", () => {
    expect(stepUpOf(scorixError("denied", { max_age: 300 }))).toBeNull()
  })

  it("survives a step-up error without details", () => {
    expect(stepUpOf(scorixError("step_up_required"))).toEqual({ login: "", maxAgeMinutes: 0, protected: false })
  })
})

describe("stepUpUrl", () => {
  it("adds next with ? when the login path has no query", () => {
    expect(stepUpUrl("/auth/confirm", "/?tab=1")).toBe("/auth/confirm?next=%2F%3Ftab%3D1")
  })

  it("adds next with & when the login path already has a query", () => {
    expect(stepUpUrl("/auth/login?max_age=0", "/")).toBe("/auth/login?max_age=0&next=%2F")
  })

  it("refuses a login that leaves the site", () => {
    expect(stepUpUrl("https://evil.example/auth", "/")).toBeNull()
    expect(stepUpUrl("//evil.example/auth", "/")).toBeNull()
    expect(stepUpUrl("", "/")).toBeNull()
  })

  it("sends a return address off the site back to the root", () => {
    expect(stepUpUrl("/auth/confirm", "//evil.example")).toBe("/auth/confirm?next=%2F")
  })
})

describe("deniedOf", () => {
  it("names the missing permission and the command", () => {
    expect(deniedOf(scorixError("denied", { permission: "connection.admin", command: "FLUSHALL" }))).toEqual({
      permission: "connection.admin",
      command: "FLUSHALL",
    })
  })

  it("answers null for a step-up error", () => {
    expect(deniedOf(scorixError("step_up_required"))).toBeNull()
  })
})

describe("credentialsRequiredFor", () => {
  it("returns the connection that needs the caller's own login", () => {
    expect(credentialsRequiredFor(scorixError("credentials_required", { connection_id: "c1" }))).toBe("c1")
  })

  it("answers null when the connection id is missing", () => {
    expect(credentialsRequiredFor(scorixError("credentials_required"))).toBeNull()
  })
})
