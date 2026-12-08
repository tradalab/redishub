export type UpdateStep = "install" | "open_releases"

export function updateStep(install: string | undefined, os: string): UpdateStep {
  if (install === "self" && os !== "darwin") return "install"
  return "open_releases"
}
