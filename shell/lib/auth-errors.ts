export const CODE_DENIED = "denied"
export const CODE_STEP_UP = "step_up_required"
export const CODE_CREDENTIALS_REQUIRED = "credentials_required"

type Details = Record<string, unknown>

export function errorCode(e: unknown): string | undefined {
  if (!e || typeof e !== "object" || !("code" in e)) return undefined
  const code = (e as { code?: unknown }).code
  return typeof code === "string" ? code : undefined
}

function details(e: unknown): Details {
  if (!e || typeof e !== "object" || !("details" in e)) return {}
  const d = (e as { details?: unknown }).details
  return d && typeof d === "object" ? (d as Details) : {}
}

function text(v: unknown): string {
  return typeof v === "string" ? v : ""
}

export interface StepUp {
  login: string
  maxAgeMinutes: number
  protected: boolean
}

export function stepUpOf(e: unknown): StepUp | null {
  if (errorCode(e) !== CODE_STEP_UP) return null
  const d = details(e)
  const seconds = Number(d.max_age)
  return {
    login: text(d.login),
    maxAgeMinutes: Number.isFinite(seconds) && seconds > 0 ? Math.max(1, Math.round(seconds / 60)) : 0,
    protected: d.protected === true,
  }
}

export function stepUpUrl(login: string, back: string): string | null {
  if (!login.startsWith("/") || login.startsWith("//")) return null
  const next = back.startsWith("/") && !back.startsWith("//") ? back : "/"
  return `${login}${login.includes("?") ? "&" : "?"}next=${encodeURIComponent(next)}`
}

export interface Denied {
  permission: string
  command: string
}

export function deniedOf(e: unknown): Denied | null {
  if (errorCode(e) !== CODE_DENIED) return null
  const d = details(e)
  return { permission: text(d.permission), command: text(d.command) }
}

export function credentialsRequiredFor(e: unknown): string | null {
  if (errorCode(e) !== CODE_CREDENTIALS_REQUIRED) return null
  return text(details(e).connection_id) || null
}

export function errorText(e: unknown, fallback: string): string {
  if (e instanceof Error && e.message) return e.message
  if (typeof e === "string" && e) return e
  return fallback
}
