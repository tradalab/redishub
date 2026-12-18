import { describe, expect, it } from "vitest"
import { consoleDbAfter, consolePrompt } from "./console-db"
import type { CommandResponse } from "./types"

const ok = (stdout = "OK"): CommandResponse => ({ id: "1", status: "success", stdout, executionTimeMs: 1 })
const failed = (stderr: string): CommandResponse => ({ id: "1", status: "error", stderr, executionTimeMs: 1 })

describe("consoleDbAfter", () => {
  it("follows a SELECT the session ran", () => {
    expect(consoleDbAfter(0, 0, "SELECT", ["3"], ok())).toBe(3)
    expect(consolePrompt(consoleDbAfter(3, 0, "SELECT", ["0"], ok()))).toBe("db0> ")
  })

  it("keeps the database when SELECT failed or named no index", () => {
    expect(consoleDbAfter(2, 0, "SELECT", ["99"], failed("ERR DB index is out of range"))).toBe(2)
    expect(consoleDbAfter(2, 0, "SELECT", ["x"], ok())).toBe(2)
    expect(consoleDbAfter(2, 0, "SELECT", [], ok())).toBe(2)
    expect(consoleDbAfter(2, 0, "GET", ["k"], ok("v"))).toBe(2)
  })

  it("goes back to the database the server reports when the session ended, unless a SELECT moved it on", () => {
    const ended = (res: CommandResponse): CommandResponse => ({ ...res, sessionEndedOnDb: 1 })
    expect(consolePrompt(consoleDbAfter(5, 1, "GET", ["k"], ended(ok("v"))))).toBe("db1> ")
    expect(consoleDbAfter(5, 1, "GET", ["k"], ended(failed("ERR wrong type")))).toBe(1)
    expect(consoleDbAfter(5, 1, "SELECT", ["4"], ended(ok()))).toBe(4)
    expect(consoleDbAfter(5, 1, "SELECT", ["99"], ended(failed("ERR DB index is out of range")))).toBe(1)
  })

  it("goes back to the tab's database when the console session ended", () => {
    expect(
      consoleDbAfter(5, 1, "GET", ["k"], failed("the console session ended (idle, disconnected or changed); run the command again to start a new one"))
    ).toBe(1)
  })
})
