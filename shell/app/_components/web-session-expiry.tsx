"use client"

import { useEffect } from "react"
import scorix from "@/lib/scorix"

export function WebSessionExpiry() {
  useEffect(() => scorix.on("sys:auth:expired", () => window.location.reload()), [])
  return null
}
