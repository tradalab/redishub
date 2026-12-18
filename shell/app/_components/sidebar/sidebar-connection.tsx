"use client"

import { useCallback, useMemo, useState, memo } from "react"
import { useTranslation } from "react-i18next"

import { SidebarHeader, SidebarInput, toast } from "@tradalab/lyra/ui"
import { SidebarPanel } from "@tradalab/lyra/shell"
import {
  EditIcon,
  FolderPlusIcon,
  HistoryIcon,
  KeyRoundIcon,
  LockIcon,
  MoreHorizontal,
  PinIcon,
  PinOffIcon,
  PlugIcon,
  PlusIcon,
  RefreshCcwIcon,
  Share2Icon,
  Trash2Icon,
  UnplugIcon,
} from "lucide-react"
import { ConnectionTree, useConfirm, type ConnectionTreeItem, type DropPlan } from "@tradalab/lyra/blocks"
import { useAppContext } from "@/ctx/app.context"
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@tradalab/lyra/ui"
import { useConnection } from "@/app/_components/connection/connection.context"
import { ConnectionReq as ConnectionDO, GroupItem as GroupDO } from "@/types"
import { useDeleteGroup, useGroupList, useReorderGroups } from "@/hooks/api/group.api"
import { useConnectionList, useDeleteConnection, useReorderConnections } from "@/hooks/api/connection.api"
import { useGroup } from "@/app/_components/group/group.context"
import { useTabStore } from "@/stores/tab.store"
import { ConnectionStateDot, GroupStateSummary } from "@/app/_components/connection/connection-state-dot"
import { connectionMatches } from "@/lib/connection-tree"
import { ConnectionModeIcon } from "@/app/_components/connection/connection-icon"
import { CONNECTION_COLORS, isConnectionColor, resolveColor } from "@tradalab/lyra/utils"
import { useCredentialPrompt } from "@/app/_components/credential/credential.provider"
import { ShareDialog, type ShareTarget } from "@/app/_components/access/share-dialog"
import { useHolds, useHoldsOn } from "@/hooks/use-access"
import { usePinList, useSetPinned } from "@/hooks/api/pin.api"
import { CONNECTION_ADMIN, quickConnections, RESOURCE_CONNECTION, RESOURCE_GROUP } from "@/lib/access"
import { isWebMode } from "@/lib/scorix"
import type { ScorixPermission } from "@/types"

type Item = ConnectionTreeItem<GroupDO, ConnectionDO>

const EXPANDED_KEY = "redishub:sidebar:expanded"

const ADMIN_EVERYWHERE: ScorixPermission[] = [CONNECTION_ADMIN]

export function SidebarConnection() {
  const { t } = useTranslation()
  const [keyword, setKeyword] = useState("")
  const { create: connectionCreate } = useConnection()
  const { create: groupCreate } = useGroup()
  const { connect, selectedDb } = useAppContext()

  const { data: groups = [], refetch: groupsRefetch } = useGroupList()
  const { data: databases = [], refetch: databasesRefetch } = useConnectionList()
  const { data: userConnections = [], refetch: pinsRefetch } = usePinList()
  const adminEverywhere = useHolds(ADMIN_EVERYWHERE)?.[0] ?? null
  const [sharing, setSharing] = useState<ShareTarget | null>(null)

  const byId = useMemo(() => new Map(databases.map(c => [c.id, c])), [databases])
  const quick = useMemo(() => quickConnections(userConnections, new Set(byId.keys())), [userConnections, byId])
  const pinned = useMemo(() => new Set(quick.pinned), [quick])

  const refetch = () => {
    groupsRefetch()
    databasesRefetch()
    pinsRefetch()
  }

  const reorderGroups = useReorderGroups()
  const reorderConnections = useReorderConnections()
  const onDrop = useCallback(
    async (plan: DropPlan) => {
      try {
        if (plan.kind === "group") {
          await reorderGroups.mutateAsync(plan.ids)
        } else {
          await reorderConnections.mutateAsync({ groupId: plan.groupId, ids: plan.ids })
        }
      } catch (e: any) {
        const msg = e instanceof Error ? e.message : typeof e === "string" ? e : t("unknown_error")
        toast.add({ title: msg, type: "error" })
      }
    },
    [reorderGroups, reorderConnections, t]
  )

  const matches = useCallback((item: Item, k: string) => connectionMatches(item.connection, item.name, k), [])
  const iconClassName = useCallback(
    (item: Item) => {
      const color = item.isGroup ? (isConnectionColor(item.group?.color) ? item.group?.color : undefined) : resolveColor(item.connection, groups)
      return color && CONNECTION_COLORS[color].tint
    },
    [groups]
  )

  return (
    <>
      <SidebarPanel variant="sidebar" className="flex flex-1 w-[calc(var(--sidebar-width)-var(--sidebar-width-icon)-2px)]!">
        <SidebarHeader className="gap-2 border-b p-2">
          <div className="flex items-center justify-between">
            <div className="text-base font-medium">{t("connections")}</div>
            <div className="flex gap-2">
              <RefreshCcwIcon className="h-4 w-4 cursor-pointer" onClick={refetch} />
              {adminEverywhere && (
                <>
                  <FolderPlusIcon className="h-4 w-4 cursor-pointer" aria-label={t("group_create")} onClick={groupCreate} />
                  <PlusIcon className="h-4 w-4 cursor-pointer" aria-label={t("connection_create")} onClick={connectionCreate} />
                </>
              )}
            </div>
          </div>
          <SidebarInput placeholder={t("filter")} onChange={e => setKeyword(e.target.value)} />
        </SidebarHeader>

        {!keyword.trim() && (
          <>
            <QuickSection
              title={t("sidebar_pinned")}
              icon={PinIcon}
              ids={quick.pinned}
              byId={byId}
              activeId={selectedDb}
              onOpen={c => connect(c, c.last_db || 0)}
            />
            <QuickSection
              title={t("sidebar_recent")}
              icon={HistoryIcon}
              ids={quick.recent}
              byId={byId}
              activeId={selectedDb}
              onOpen={c => connect(c, c.last_db || 0)}
            />
          </>
        )}

        <ConnectionTree
          groups={groups}
          connections={databases}
          keyword={keyword}
          matches={matches}
          storageKey={EXPANDED_KEY}
          activeId={selectedDb}
          onOpen={c => connect(c, c.last_db || 0)}
          onDrop={adminEverywhere ? onDrop : undefined}
          icon={item => <ConnectionModeIcon mode={item.connection?.mode} />}
          iconClassName={iconClassName}
          badges={(item, memberIds) => <Badges item={item} memberIds={memberIds} />}
          actions={item => <ActionButton item={item} reload={refetch} adminEverywhere={adminEverywhere} pinned={pinned.has(item.id)} onShare={setSharing} />}
        />
      </SidebarPanel>
      <ShareDialog target={sharing} onClose={() => setSharing(null)} />
    </>
  )
}

type QuickSectionProps = {
  title: string
  icon: typeof PinIcon
  ids: string[]
  byId: Map<string, ConnectionDO>
  activeId?: string
  onOpen: (c: ConnectionDO) => void
}

function QuickSection({ title, icon: Icon, ids, byId, activeId, onOpen }: QuickSectionProps) {
  if (ids.length === 0) return null
  return (
    <section aria-label={title} className="border-b px-2 py-1.5">
      <div className="flex items-center gap-1.5 px-1 pb-1 text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
        <Icon className="h-3 w-3" />
        {title}
      </div>
      <ul className="flex flex-col">
        {ids.map(id => {
          const c = byId.get(id)
          if (!c) return null
          return (
            <li key={id}>
              <button
                type="button"
                onClick={() => onOpen(c)}
                data-active={c.id === activeId || undefined}
                className="flex w-full items-center gap-1.5 rounded-md px-1.5 py-1 text-left text-sm hover:bg-sidebar-accent data-[active]:bg-sidebar-accent data-[active]:font-medium"
              >
                <ConnectionModeIcon mode={c.mode} />
                <span className="truncate">{c.name || c.id}</span>
                <ConnectionStateDot connectionId={c.id} className="ml-1.5" />
              </button>
            </li>
          )
        })}
      </ul>
    </section>
  )
}

function Badges({ item, memberIds }: { item: Item; memberIds: readonly string[] }) {
  const { t } = useTranslation()
  if (item.isGroup) return <GroupStateSummary connectionIds={[...memberIds]} className="ml-1.5" />
  return (
    <>
      <ConnectionStateDot connectionId={item.id} className="ml-1.5" />
      {item.connection?.read_only && (
        <span title={t("read_only")} className="ml-auto mr-0.5 inline-flex shrink-0">
          <LockIcon className="h-3 w-3 text-amber-600 dark:text-amber-400" />
        </span>
      )}
    </>
  )
}

type ActionButtonProps = {
  item: Item
  reload: () => void
  adminEverywhere: boolean | null
  pinned: boolean
  onShare: (target: ShareTarget) => void
}

const ActionButton = memo(function ActionButton(props: ActionButtonProps) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <div className="cursor-pointer" aria-label={props.item.name}>
          <MoreHorizontal className="h-4 w-4" />
        </div>
      </DropdownMenuTrigger>
      <DropdownMenuContent side="right" align="start">
        <ActionItems {...props} />
      </DropdownMenuContent>
    </DropdownMenu>
  )
})

function ActionItems({ item, reload, adminEverywhere, pinned, onShare }: ActionButtonProps) {
  const { t } = useTranslation()
  const web = isWebMode()
  const resource = useMemo(() => [{ type: item.isGroup ? RESOURCE_GROUP : RESOURCE_CONNECTION, id: item.id }], [item.isGroup, item.id])
  const adminHere = useHoldsOn(CONNECTION_ADMIN, resource, adminEverywhere)?.[0] ?? false
  const setPinned = useSetPinned()
  const { connect, disconnect } = useAppContext()
  const confirm = useConfirm()
  const { edit: connectionEdit } = useConnection()
  const { edit: groupEdit } = useGroup()
  const { manage: manageCredential } = useCredentialPrompt()
  const deleteConnection = useDeleteConnection()
  const deleteGroup = useDeleteGroup()

  const deleteItem = async () => {
    try {
      const ok = await confirm({
        title: t("confirm_delete"),
        description: t("confirm_delete_desc", { obj_name: item.isGroup ? "group" : "connection", obj_key: item.name }),
        confirmText: t("delete"),
        danger: true,
      })
      if (!ok) {
        return
      }
      if (item.isGroup) {
        await deleteGroup.mutateAsync(item.id)
      } else {
        await deleteConnection.mutateAsync(item.id)
        useTabStore.getState().removeConnectionTabs(item.id)
      }
      toast.add({ title: "Deleted!", type: "success" })
      reload()
    } catch (e: any) {
      const msg = e instanceof Error ? e.message : typeof e === "string" ? e : t("unknown_error")
      toast.add({ title: msg, type: "error" })
    }
  }

  const togglePin = () =>
    setPinned.mutate(
      { connectionId: item.id, pinned: !pinned },
      {
        onError: e => toast.add({ title: e instanceof Error ? e.message : t("unknown_error"), type: "error" }),
      }
    )

  return (
    <>
      {!item.isGroup && item.connection && (
        <>
          <DropdownMenuItem
            onClick={e => {
              e.stopPropagation()
              connect(item.connection, item.connection?.last_db || 0)
            }}
          >
            <PlugIcon className="h-4 w-4" />
            {t("connect")}
          </DropdownMenuItem>
          <DropdownMenuItem
            onClick={e => {
              e.stopPropagation()
              disconnect(item.connection)
            }}
          >
            <UnplugIcon className="h-4 w-4" />
            {t("disconnect")}
          </DropdownMenuItem>
          <DropdownMenuItem
            onClick={e => {
              e.stopPropagation()
              togglePin()
            }}
          >
            {pinned ? <PinOffIcon className="h-4 w-4" /> : <PinIcon className="h-4 w-4" />}
            {pinned ? t("unpin") : t("pin")}
          </DropdownMenuItem>
          {adminHere && (
            <DropdownMenuItem
              onClick={e => {
                e.stopPropagation()
                connectionEdit(item.connection as ConnectionDO)
              }}
            >
              <EditIcon className="h-4 w-4" />
              {t("update")}
            </DropdownMenuItem>
          )}
          {item.connection.credential_mode === "per_user" && (
            <DropdownMenuItem
              onClick={e => {
                e.stopPropagation()
                manageCredential({ id: item.id, name: item.name })
              }}
            >
              <KeyRoundIcon className="h-4 w-4" />
              {t("credential_title")}
            </DropdownMenuItem>
          )}
        </>
      )}
      {item.isGroup && item.group && adminEverywhere && (
        <DropdownMenuItem
          onClick={e => {
            e.stopPropagation()
            groupEdit(item.group as GroupDO)
          }}
        >
          <EditIcon className="h-4 w-4" />
          {t("update")}
        </DropdownMenuItem>
      )}
      {web && adminHere && (
        <DropdownMenuItem
          onClick={e => {
            e.stopPropagation()
            onShare({ type: resource[0].type, id: item.id, name: item.name })
          }}
        >
          <Share2Icon className="h-4 w-4" />
          {t("share")}
        </DropdownMenuItem>
      )}
      {(item.isGroup ? adminEverywhere : adminHere) && (
        <DropdownMenuItem
          className="text-red-600"
          onClick={e => {
            e.stopPropagation()
            deleteItem()
          }}
        >
          <Trash2Icon className="h-4 w-4" />
          {t("delete")}
        </DropdownMenuItem>
      )}
    </>
  )
}
