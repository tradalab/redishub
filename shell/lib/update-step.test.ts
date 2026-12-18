import { describe, expect, it } from "vitest"
import { phaseAfterCheck, rollbackToAnnounce, updateStep } from "./update-step"

describe("updateStep", () => {
  it("installs in the app on windows and from an AppImage", () => {
    expect(updateStep("self", "windows")).toBe("install")
    expect(updateStep("self", "linux")).toBe("install")
  })

  it("opens the releases page on macOS until the dmg path has run for real", () => {
    expect(updateStep("self", "darwin")).toBe("open_releases")
  })

  it("opens the releases page for a copy that cannot replace itself", () => {
    expect(updateStep("manual", "linux")).toBe("open_releases")
    expect(updateStep(undefined, "windows")).toBe("open_releases")
  })
})

describe("phaseAfterCheck", () => {
  it("keeps the install prompt when the check finds the version already staged", () => {
    expect(phaseAfterCheck("ready", "1.4.0", "1.4.0")).toBe("ready")
  })

  it("offers a newer version than the one staged", () => {
    expect(phaseAfterCheck("ready", "1.5.0", "1.4.0")).toBe("offer")
  })

  it("offers the update when nothing is staged", () => {
    expect(phaseAfterCheck("offer", "1.4.0", undefined)).toBe("offer")
    expect(phaseAfterCheck("ready", undefined, undefined)).toBe("offer")
  })
})

describe("rollbackToAnnounce", () => {
  it("announces a version that was rolled back once, and not again after it was seen", () => {
    expect(rollbackToAnnounce("v2.0.0", undefined)).toBe("v2.0.0")
    expect(rollbackToAnnounce("v2.0.0", "v2.0.0")).toBeNull()
  })

  it("announces a later rollback after an earlier one was seen", () => {
    expect(rollbackToAnnounce("v2.1.0", "v2.0.0")).toBe("v2.1.0")
  })

  it("stays quiet when nothing was rolled back", () => {
    expect(rollbackToAnnounce("", "v2.0.0")).toBeNull()
    expect(rollbackToAnnounce(undefined, undefined)).toBeNull()
  })
})
