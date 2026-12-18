export type UpdateStep = "install" | "open_releases"

export function updateStep(install: string | undefined, os: string): UpdateStep {
  if (install === "self" && os !== "darwin") return "install"
  return "open_releases"
}

export type UpdatePhase = "offer" | "downloading" | "ready"

export function phaseAfterCheck(current: UpdatePhase, checked: string | undefined, staged: string | undefined): UpdatePhase {
  if (current === "ready" && !!checked && checked === staged) return "ready"
  return "offer"
}

export function rollbackToAnnounce(failed: string | undefined, seen: string | undefined): string | null {
  return failed && failed !== seen ? failed : null
}
