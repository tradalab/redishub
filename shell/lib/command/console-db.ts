import type { CommandResponse } from "./types"

export const CONSOLE_SESSION_ENDED = "the console session ended"

export function consoleDbAfter(current: number, base: number, name: string, args: readonly string[], res: CommandResponse): number {
  if (res.status === "error" && (res.stderr ?? "").includes(CONSOLE_SESSION_ENDED)) return base
  if (res.sessionEndedOnDb !== undefined && (name !== "SELECT" || res.status !== "success")) return res.sessionEndedOnDb
  if (name !== "SELECT" || res.status !== "success" || args.length !== 1) return current
  const n = Number(args[0])
  return Number.isInteger(n) && n >= 0 ? n : current
}

export function consolePrompt(db: number): string {
  return `db${db}> `
}
