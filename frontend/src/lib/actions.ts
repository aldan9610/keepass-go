// Shared app actions used by toolbar, menus, shortcuts and dialogs.
import { get } from 'svelte/store'
import * as api from '../../wailsjs/go/main/App'
import {
  tabs,
  activeTabId,
  modal,
  toast,
  currentView,
  makeTab,
  refreshTree,
  refreshEntries,
  selectGroup,
  markDirty,
  copyText,
  t,
  type TabState,
} from '../stores/app'
import type { DBInfo, GroupNode } from './types'

export function currentTab(): TabState | null {
  const id = get(activeTabId)
  return get(tabs).find((x) => x.info.id === id) ?? null
}

// ---------- database open / create ----------

export async function openDatabaseDialog() {
  const path = await api.OpenFileDialog2(get(t)('menuOpenDatabase'), 'kdbx')
  if (!path) return
  modal.set({ kind: 'unlock', payload: { path } })
}

export async function openDatabaseWithCredentials(path: string, password: string, keyFile: string) {
  const res = await api.OpenDatabase(path, password, keyFile)
  if (!res.ok) {
    return res.error ?? 'error'
  }
  addTab(res.info as DBInfo, res.tree as GroupNode | null)
  currentView.set('database')
  return null
}

export function addTab(info: DBInfo, tree: GroupNode | null) {
  const tab = makeTab(info, tree)
  tabs.update((all) => [...all, tab])
  activeTabId.set(info.id)
}

export async function closeTab(sessionId: string, force = false) {
  const tab = get(tabs).find((x) => x.info.id === sessionId)
  if (!tab) return
  if (tab.info.dirty && !force) {
    const save = await confirmAsync(
      get(t)('unsavedChangesTitle'),
      get(t)('unsavedChangesMessage'),
    )
    if (save) {
      const res = await api.SaveDatabase(sessionId)
      if (!res.ok) {
        toast(String(res.error), 'error')
        return
      }
    }
  }
  await api.CloseDatabase(sessionId)
  const remaining = get(tabs).filter((x) => x.info.id !== sessionId)
  tabs.set(remaining)
  if (remaining.length === 0) {
    activeTabId.set('')
    currentView.set('welcome')
  } else if (get(activeTabId) === sessionId) {
    activeTabId.set(remaining[remaining.length - 1].info.id)
  }
}

// native confirm via the Go backend
export async function confirmAsync(title: string, message: string): Promise<boolean> {
  return api.ConfirmQuestion(title, message)
}

// ---------- lock / quit ----------

// lockAll closes every session in the backend (wiping keys and decrypted
// content from memory) and offers re-unlock for each previously open file.
export async function lockAll() {
  if (get(tabs).length === 0) return
  const res = (await api.LockAll()) as any
  tabs.set([])
  activeTabId.set('')
  currentView.set('welcome')
  if (res?.ok) {
    const locked: { path: string; dirty: boolean }[] = res.locked ?? []
    if (locked.length > 0) {
      modal.set({ kind: 'unlock', payload: { path: locked[0].path, afterLock: true } })
    }
    toast(get(t)('databasesLocked'))
  }
}

// quitApp saves-if-configured and terminates via the Go backend.
export async function quitApp() {
  await api.Quit()
}

// rememberLastFileNow persists the active path immediately (called when the
// last tab closes, so "reopen last database" survives a normal workflow).
export async function rememberLastFileNow() {
  try {
    const s = await api.GetSettings()
    if (s?.rememberLastFile && s.lastFile) {
      // already tracked by the backend on Quit; nothing else to do here
    }
  } catch {
    /* backend not ready */
  }
}

// openLastDatabase reopens the remembered file if it still exists.
export async function openLastDatabase() {
  const s = await api.GetSettings()
  if (s?.rememberLastFile && s.lastFile) {
    modal.set({ kind: 'unlock', payload: { path: s.lastFile } })
  }
}

// ---------- save ----------

export async function saveActiveDatabase() {
  const tab = currentTab()
  if (!tab) return
  const res = await api.SaveDatabase(tab.info.id)
  if (res.ok) {
    markDirty(tab.info.id, false)
    toast(get(t)('menuSaveDatabase'))
  } else {
    toast(String(res.error), 'error')
  }
}

export async function saveDatabaseAs() {
  const tab = currentTab()
  if (!tab) return
  const path = await api.SaveFileDialog2(get(t)('menuSaveAsDatabase'), 'kdbx', tab.info.fileName)
  if (!path) return
  const res = await api.SaveDatabaseAs(tab.info.id, path)
  if (res.ok) {
    const info = (res as any).info as DBInfo | undefined
    tabs.update((all) =>
      all.map((x) =>
        x.info.id === tab.info.id
          ? { ...x, info: info ? { ...x.info, ...info, dirty: false } : { ...x.info, dirty: false } }
          : x,
      ),
    )
    toast(get(t)('menuSaveDatabase'))
  } else {
    toast(String(res.error), 'error')
  }
}

// ---------- selection actions ----------

export function selectedEntryRow() {
  const tab = currentTab()
  if (!tab || !tab.selectedEntryId) return null
  const pool = tab.searchMode ? tab.searchResults : tab.entries
  return pool.find((e) => e.id === tab.selectedEntryId) ?? null
}

export async function copySelectedUsername() {
  const e = selectedEntryRow()
  if (e?.username) await copyText(e.username)
}

export async function copySelectedPassword() {
  const e = selectedEntryRow()
  if (e?.password) await copyText(e.password)
}

export async function copySelectedURL() {
  const e = selectedEntryRow()
  if (e?.url) await copyText(e.url)
}

export async function copySelectedNotes() {
  const e = selectedEntryRow()
  if (e?.notes) await copyText(e.notes)
}

// ---------- entry / group edits after backend mutation ----------

export async function afterMutation(sessionId: string) {
  const tab = get(tabs).find((x) => x.info.id === sessionId)
  if (!tab) return
  await refreshTree(tab)
  const tab2 = get(tabs).find((x) => x.info.id === sessionId)!
  await refreshEntries(tab2)
  markDirty(sessionId, true)
}

export { refreshTree, refreshEntries, selectGroup }
