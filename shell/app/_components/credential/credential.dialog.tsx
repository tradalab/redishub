"use client"

import { FormEvent, useEffect, useState } from "react"
import { useTranslation } from "react-i18next"
import { KeyRoundIcon, Loader2Icon, Trash2Icon } from "lucide-react"
import { Button, Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, Input, Label, toast } from "@tradalab/lyra/ui"
import { useConfirm } from "@tradalab/lyra/blocks"
import { SecretInput } from "@/app/_components/secret-input"
import { useCredential, useDeleteCredential, useSaveCredential } from "@/hooks/api/credential.api"
import { errorText } from "@/lib/auth-errors"

export interface CredentialTarget {
  id: string
  name: string
  required: boolean
}

export function CredentialDialog({ target, onClose }: { target: CredentialTarget | null; onClose: (saved: boolean) => void }) {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const { data, isLoading } = useCredential(target?.id)
  const save = useSaveCredential()
  const remove = useDeleteCredential()
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")

  useEffect(() => {
    setUsername(data?.username ?? "")
    setPassword("")
  }, [data, target])

  const stored = !!data?.username || !!data?.passwordSet
  const busy = save.isPending || remove.isPending
  const canSave = !!target && !isLoading && !busy && (!!username || !!password || stored)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (!target || !canSave) return
    try {
      await save.mutateAsync({ connection_id: target.id, username, password })
      toast.add({ title: t("credential_saved"), type: "success" })
      onClose(true)
    } catch (err) {
      toast.add({ title: errorText(err, t("unknown_error")), type: "error" })
    }
  }

  const forget = async () => {
    if (!target) return
    const ok = await confirm({
      title: t("credential_delete_title"),
      description: t("credential_delete_desc", { name: target.name }),
      confirmText: t("credential_delete"),
      danger: true,
    })
    if (!ok) return
    try {
      await remove.mutateAsync(target.id)
      toast.add({ title: t("credential_deleted"), type: "success" })
      onClose(false)
    } catch (err) {
      toast.add({ title: errorText(err, t("unknown_error")), type: "error" })
    }
  }

  return (
    <Dialog open={!!target} onOpenChange={open => !open && onClose(false)}>
      <DialogContent className="sm:max-w-[440px]">
        <form onSubmit={submit} className="space-y-4">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <KeyRoundIcon className="h-4 w-4" />
              {target?.required ? t("credential_required_title") : t("credential_title")}
            </DialogTitle>
            <DialogDescription>
              {target?.required ? t("credential_required_desc", { name: target?.name }) : t("credential_desc", { name: target?.name })}
            </DialogDescription>
          </DialogHeader>

          {isLoading ? (
            <div className="flex justify-center py-6">
              <Loader2Icon className="h-5 w-5 animate-spin text-muted-foreground" />
            </div>
          ) : (
            <div className="space-y-3">
              {!target?.required && !stored && <p className="text-xs text-muted-foreground">{t("credential_none")}</p>}
              <div className="space-y-1.5">
                <Label htmlFor="credential-username">{t("username")}</Label>
                <Input
                  id="credential-username"
                  autoComplete="off"
                  value={username}
                  onChange={e => setUsername(e.target.value)}
                  placeholder="default"
                  autoFocus
                />
              </div>
              <div className="space-y-1.5">
                <Label>{t("password")}</Label>
                <SecretInput value={password} onChange={setPassword} isSet={data?.passwordSet} />
              </div>
              <p className="text-[11px] leading-tight text-muted-foreground">{t("credential_private_help")}</p>
            </div>
          )}

          <DialogFooter className="gap-2">
            {stored && !target?.required && (
              <Button type="button" variant="ghost" className="text-red-600 sm:mr-auto" onClick={forget} disabled={busy}>
                <Trash2Icon className="h-4 w-4" />
                {t("credential_delete")}
              </Button>
            )}
            <Button type="button" variant="outline" onClick={() => onClose(false)} disabled={busy}>
              {t("cancel")}
            </Button>
            <Button type="submit" disabled={!canSave}>
              {save.isPending && <Loader2Icon className="h-4 w-4 animate-spin" />}
              {target?.required ? t("credential_save_connect") : t("save")}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
