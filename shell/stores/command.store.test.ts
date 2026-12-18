import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { COMMAND_HISTORY_KEY, scopeCommandHistory, useCommandStore } from "./command.store"

beforeEach(() => {
  const kept = new Map<string, string>()
  vi.stubGlobal("localStorage", {
    getItem: (k: string) => kept.get(k) ?? null,
    setItem: (k: string, v: string) => void kept.set(k, v),
    removeItem: (k: string) => void kept.delete(k),
  })
})

afterEach(() => vi.unstubAllGlobals())

const commands = () => useCommandStore.getState().history.map(h => h.command)

describe("console history", () => {
  it("is kept per signed-in principal, so the next user on the browser does not see it", async () => {
    await scopeCommandHistory("user:ana")
    useCommandStore.getState().addHistory({ command: "GET a", connectionId: "c1", databaseIdx: 0 })
    expect(localStorage.getItem(`${COMMAND_HISTORY_KEY}:user:ana`)).toContain("GET a")

    await scopeCommandHistory("user:bob")
    expect(commands()).toEqual([])
    useCommandStore.getState().addHistory({ command: "GET b", connectionId: "c1", databaseIdx: 0 })

    await scopeCommandHistory("user:ana")
    expect(commands()).toEqual(["GET a"])
  })

  it("uses the plain key on the desktop, where the one local user owns it", async () => {
    localStorage.setItem(
      COMMAND_HISTORY_KEY,
      JSON.stringify({ state: { history: [{ id: "1", command: "PING", timestamp: 1, connectionId: "c1", databaseIdx: 0 }] }, version: 0 })
    )
    await scopeCommandHistory("")
    expect(commands()).toEqual(["PING"])
  })
})
