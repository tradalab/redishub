import { create } from "zustand"
import { createJSONStorage, persist } from "zustand/middleware"
import { v7 as uuidv7 } from "uuid"
import { ownedKey } from "@/lib/access"

interface CommandHistoryItem {
  id: string
  command: string
  timestamp: number
  connectionId: string
  databaseIdx: number
}

interface CommandStoreState {
  history: CommandHistoryItem[]
  addHistory: (item: Omit<CommandHistoryItem, "id" | "timestamp">) => void
  clearHistory: (connectionId?: string) => void
  getHistoryForConnection: (connectionId: string, databaseIdx?: number) => CommandHistoryItem[]
}

const MAX_HISTORY = 1000

export const COMMAND_HISTORY_KEY = "redis-command-history"

let owner: string | null = null

const ownedStorage = createJSONStorage(() => ({
  getItem: (name: string) => (owner === null ? null : localStorage.getItem(ownedKey(name, owner))),
  setItem: (name: string, value: string) => {
    if (owner !== null) localStorage.setItem(ownedKey(name, owner), value)
  },
  removeItem: (name: string) => {
    if (owner !== null) localStorage.removeItem(ownedKey(name, owner))
  },
}))

export const useCommandStore = create<CommandStoreState>()(
  persist(
    (set, get) => ({
      history: [],
      addHistory: item => {
        set(state => {
          const newItem: CommandHistoryItem = {
            ...item,
            id: uuidv7(),
            timestamp: Date.now(),
          }
          const newHistory = [newItem, ...state.history].slice(0, MAX_HISTORY)
          return { history: newHistory }
        })
      },
      clearHistory: connectionId => {
        set(state => ({
          history: connectionId ? state.history.filter(h => h.connectionId !== connectionId) : [],
        }))
      },
      getHistoryForConnection: (connectionId, databaseIdx) => {
        const { history } = get()
        let filtered = history.filter(h => h.connectionId === connectionId)
        if (databaseIdx !== undefined) {
          filtered = filtered.filter(h => h.databaseIdx === databaseIdx)
        }
        return filtered
      },
    }),
    {
      name: COMMAND_HISTORY_KEY,
      storage: ownedStorage,
      skipHydration: true,
    }
  )
)

export async function scopeCommandHistory(next: string): Promise<void> {
  if (owner === next) return
  owner = null
  useCommandStore.setState({ history: [] })
  owner = next
  await useCommandStore.persist.rehydrate()
}
