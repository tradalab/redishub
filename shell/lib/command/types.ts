export interface CommandContext {
  id: string
  raw: string
  parsed: {
    name: string
    args: string[]
  }
  connectionId: string
  databaseIdx: number
  session?: string
  signal?: AbortSignal
  readOnly?: boolean
}

export interface CommandResponse {
  id: string
  status: "success" | "error" | "cancelled"
  stdout?: string
  stderr?: string
  error?: unknown
  executionTimeMs: number
  sessionEndedOnDb?: number
}

export type MiddlewareNext = () => Promise<CommandResponse>
export type Middleware = (ctx: CommandContext, next: MiddlewareNext) => Promise<CommandResponse>

export type CommandCategory = "String" | "Hash" | "List" | "Set" | "SortedSet" | "Connection" | "Server" | "Generic" | "Client"

export interface CommandMetadata {
  name: string
  syntax: string
  summary: string
  isDangerous: boolean
  isWrite?: boolean
  category: CommandCategory
  docLink?: string
}
