import { describe, expect, it } from "vitest"
import { updateStep } from "./update-step"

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
