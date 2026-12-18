"use client"

import { ReactNode, useEffect, useRef, useState, useCallback } from "react"
import { isWebMode } from "@/lib/scorix"
import { useTranslation } from "react-i18next"
import { openExternal, updater, type UpdaterProgress, type UpdaterResult } from "@/api/modules"
import { system } from "@/api"
import { useSetting, useSettings } from "@/hooks/api/setting.api"
import { phaseAfterCheck, rollbackToAnnounce, updateStep, type UpdatePhase } from "@/lib/update-step"
import { LoadProgress, ReleaseNotes } from "@tradalab/lyra/blocks"
import { Spinner, toast } from "@tradalab/lyra/ui"
import { UpdaterContext } from "./updater.context"

const RELEASES_URL = "https://github.com/tradalab/redishub/releases"
const TOAST_ID = "updater"

function errorMessage(e: unknown): string {
  return e instanceof Error ? e.message : typeof e === "string" ? e : "unknown_error"
}

export const UpdaterProvider = ({ children }: { children: ReactNode }) => {
  const { t } = useTranslation()
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<UpdaterResult | null>(null)
  const [phase, setPhase] = useState<UpdatePhase>("offer")
  const [progress, setProgress] = useState<UpdaterProgress | null>(null)
  const [toastOpen, setToastOpen] = useState(false)
  const toastOpenRef = useRef(false)
  const downloading = useRef(false)
  const cancelled = useRef(false)
  const staged = useRef<string | undefined>(undefined)
  const { loading: settingsLoading } = useSettings()
  const [autoupdate] = useSetting("autoupdate")
  const [lastCheck, setLastCheck] = useSetting("last_update_check", { silent: true })
  const [rollbackSeen, setRollbackSeen] = useSetting("update_rollback_seen", { silent: true })

  useEffect(() => {
    if (isWebMode()) return
    const offProgress = updater.onProgress(setProgress)
    const offDownloaded = updater.onDownloaded(e => {
      staged.current = e?.new_version || staged.current
      setPhase("ready")
    })
    return () => {
      offProgress()
      offDownloaded()
    }
  }, [])

  const checkUpdate = useCallback(
    async (options?: { silent?: boolean }) => {
      setLoading(true)
      try {
        const res = options?.silent ? await updater.checkForUpdate() : await updater.checkNow()
        setResult(res)
        if (!downloading.current) setPhase(p => phaseAfterCheck(p, res?.new_version, staged.current))
        await setLastCheck(Date.now().toString())
        return res
      } catch (e) {
        const msg = errorMessage(e)
        const isNoUpdate = msg === "no update available"

        if (!options?.silent && !isNoUpdate && !msg.includes("No connection could be made because the target machine actively refused it")) {
          toast.add({ title: t(msg as any, { defaultValue: msg }), type: "error" })
        }

        if (isNoUpdate) {
          setResult(null)
          await setLastCheck(Date.now().toString())
        }
        return null
      } finally {
        setLoading(false)
      }
    },
    [setLastCheck, t]
  )

  const showToast = useCallback(
    (version: string | undefined) => {
      if (!version || toastOpenRef.current) return
      toastOpenRef.current = true
      setToastOpen(true)
      toast.add({
        id: TOAST_ID,
        title: t("update_available", { v: version }),
        timeout: 0,
        onClose: () => {
          toastOpenRef.current = false
          setToastOpen(false)
        },
      })
    },
    [t]
  )

  const fullUpdate = useCallback(async () => {
    if (downloading.current) {
      showToast(result?.new_version)
      return
    }
    setLoading(true)
    try {
      const info = await system.info({})
      if (updateStep(result?.install, info.os) === "open_releases") {
        openExternal(RELEASES_URL)
        return
      }
      cancelled.current = false
      downloading.current = true
      setProgress(null)
      setPhase("downloading")
      showToast(result?.new_version)
      await updater.downloadUpdate()
      staged.current = result?.new_version
      setPhase("ready")
      showToast(result?.new_version)
    } catch (e) {
      setPhase("offer")
      if (cancelled.current) return
      const msg = errorMessage(e)
      toast.add({ title: t(msg as any, { defaultValue: msg }), type: "error" })
    } finally {
      downloading.current = false
      setLoading(false)
    }
  }, [result, showToast, t])

  const cancelDownload = useCallback(() => {
    cancelled.current = true
    updater.cancel()
  }, [])

  const installNow = useCallback(async () => {
    setLoading(true)
    try {
      await updater.installUpdate()
    } catch (e) {
      const msg = errorMessage(e)
      toast.add({ title: t(msg as any, { defaultValue: msg }), type: "error" })
    } finally {
      setLoading(false)
    }
  }, [t])

  const installOnQuit = useCallback(async () => {
    try {
      await updater.installOnQuit()
      toast.close(TOAST_ID)
      toast.add({ title: t("update_on_quit_set"), type: "success" })
    } catch (e) {
      const msg = errorMessage(e)
      toast.add({ title: t(msg as any, { defaultValue: msg }), type: "error" })
    }
  }, [t])

  const skipVersion = useCallback(async () => {
    if (!result?.new_version) return
    try {
      await updater.skipVersion({ version: result.new_version })
      toast.close(TOAST_ID)
    } catch (e) {
      const msg = errorMessage(e)
      toast.add({ title: t(msg as any, { defaultValue: msg }), type: "error" })
    }
  }, [result, t])

  const newVersion = result?.new_version || undefined
  const notes = result?.notes || undefined
  const critical = !!result?.critical

  useEffect(() => {
    if (!toastOpen || !newVersion) return
    const body =
      phase === "downloading" ? (
        <div className="grid w-full gap-2">
          {progress && progress.total > 0 ? (
            <LoadProgress progress={{ loaded: progress.done, total: progress.total, done: 0, items: 1 }} label={t("downloading_update")} />
          ) : (
            <p className="flex items-center gap-2 text-xs text-muted-foreground">
              <Spinner /> {t("downloading_update")}
            </p>
          )}
          <div className="flex gap-2">
            <button data-button="true" data-cancel="true" onClick={cancelDownload}>
              {t("cancel")}
            </button>
          </div>
        </div>
      ) : phase === "ready" ? (
        <div className="grid w-full gap-2">
          <p>{t("update_ready", { v: newVersion })}</p>
          <div className="flex gap-2">
            <button data-button="true" data-cancel="true" disabled={loading} onClick={installOnQuit}>
              {t("install_on_quit")}
            </button>
            <button data-button="true" data-action="true" disabled={loading} onClick={installNow}>
              {loading && <Spinner />} {t("install_now")}
            </button>
          </div>
        </div>
      ) : (
        <div className="w-full">
          {notes && <ReleaseNotes notes={notes} onOpenLink={openExternal} className="max-h-60 overflow-y-auto" />}
          <div className="flex gap-2 mt-2">
            {!critical && (
              <>
                <button data-button="true" data-cancel="true" disabled={loading} onClick={skipVersion}>
                  {t("skip_version")}
                </button>
                <button data-button="true" data-cancel="true" disabled={loading} onClick={() => toast.close(TOAST_ID)}>
                  {t("later")}
                </button>
              </>
            )}
            <button data-button="true" data-action="true" disabled={loading} onClick={() => fullUpdate()}>
              {loading && <Spinner />} {t("update")}
            </button>
          </div>
        </div>
      )
    toast.update(TOAST_ID, { title: t("update_available", { v: newVersion }), description: body })
  }, [toastOpen, phase, progress, newVersion, notes, critical, loading, t, cancelDownload, installNow, installOnQuit, skipVersion, fullUpdate])

  const popup = useCallback(
    (version?: string) => {
      if (!downloading.current) setPhase(p => phaseAfterCheck(p, version ?? newVersion, staged.current))
      showToast(version ?? newVersion)
    },
    [newVersion, showToast]
  )

  useEffect(() => {
    if (settingsLoading || isWebMode()) return
    updater
      .failedVersion()
      .then(r => {
        const v = rollbackToAnnounce(r?.version, rollbackSeen)
        if (!v) return
        toast.add({ title: t("update_rolled_back", { v }), description: t("update_rolled_back_hint"), type: "warning", timeout: 0 })
        return setRollbackSeen(v)
      })
      .catch(() => {})
  }, [settingsLoading, rollbackSeen, setRollbackSeen, t])

  const checkUpdateRef = useRef(checkUpdate)
  const popupRef = useRef(popup)
  checkUpdateRef.current = checkUpdate
  popupRef.current = popup

  useEffect(() => {
    if (settingsLoading) return
    if (isWebMode()) return
    if (autoupdate === "false") return

    const last = parseInt(lastCheck || "0")
    if (Date.now() - last < 24 * 60 * 60 * 1000) return

    checkUpdateRef.current({ silent: true }).then(res => {
      if (res) popupRef.current(res.new_version)
    })
  }, [settingsLoading, autoupdate, lastCheck])

  return <UpdaterContext.Provider value={{ loading, newVersion, notes, checkUpdate, fullUpdate, popup }}>{children}</UpdaterContext.Provider>
}
