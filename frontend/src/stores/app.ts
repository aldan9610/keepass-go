import { writable, derived, get } from 'svelte/store'
import type { DBInfo, EntryRow, GroupNode, Settings } from './types'
import * as api from '../../wailsjs/go/main/App'

// ---------- UI language (frontend mirror of the Go i18n) ----------
import { en } from '../i18n/en'
import { es } from '../i18n/es'

const tables: Record<string, Record<string, string>> = { en, es }

export const lang = writable<string>('en')

export const t = derived(lang, ($lang) => {
  const table = tables[$lang] ?? tables.en
  return (key: string): string => table[key] ?? tables.en[key] ?? key
})

// ---------- open databases (tabs) ----------
export interface TabState {
  info: DBInfo
  tree: GroupNode | null
  selectedGroupId: string
  selectedEntryId: string | null
  entries: EntryRow[]
  searchMode: boolean
  searchQuery: string
  searchResults: EntryRow[]
}

export const tabs = writable<TabState[]>([])
export const activeTabId = writable<string>('')

export const activeTab = derived(
  [tabs, activeTabId],
  ([$tabs, $id]) => $tabs.find((x) => x.info.id === $id) ?? null,
)

// ---------- global UI state ----------
export const currentView = writable<'welcome' | 'database' | 'settings' | 'generator'>('welcome')

export interface ModalState {
  kind:
    | null
    | 'entryEditor'
    | 'groupEditor'
    | 'newDatabase'
    | 'unlock'
    | 'totpSetup'
    | 'totpShow'
    | 'generator'
    | 'settings'
    | 'about'
    | 'moveToGroup'
    | 'masterKey'
    | 'databaseSettings'
    | 'reportsHealth'
    | 'reportsHibp'
    | 'reportsStats'
  // payload for the modal (entry id, group id, ...)
  payload: Record<string, any>
}
export const modal = writable<ModalState>({ kind: null, payload: {} })

export const settings = writable<Settings>({
  language: 'en',
  hidePasswords: true,
  clipClearSeconds: 10,
  lockOnIdle: false,
  lockIdleSeconds: 300,
  autoSaveOnExit: false,
  autoSaveOnLock: false,
  showGroupPanel: true,
  showPreviewPanel: true,
  rememberLastFile: false,
  lastFile: '',
  theme: 'auto',
  confirmDelete: true,
})

// ---------- theme (light / dark / auto) ----------

export function applyThemeNow(theme: string) {
  if (typeof document === 'undefined') return
  const prefersDark =
    typeof matchMedia === 'function' && matchMedia('(prefers-color-scheme: dark)').matches
  const dark = theme === 'dark' || (theme === 'auto' && prefersDark)
  document.documentElement.classList.toggle('theme-dark', dark)
}

function applyTheme(theme: string) {
  applyThemeNow(theme)
}

settings.subscribe((s) => applyTheme(s.theme))

// ---------- activity tracking for lock-on-idle ----------

let idleTimer: ReturnType<typeof setTimeout> | null = null

function bumpIdle() {
  const s = get(settings)
  if (!s.lockOnIdle || s.lockIdleSeconds <= 0) return
  if (idleTimer) clearTimeout(idleTimer)
  idleTimer = setTimeout(() => {
    if (get(tabs).length > 0) {
      window.dispatchEvent(new CustomEvent('keepass:lock'))
    }
  }, s.lockIdleSeconds * 1000)
}

if (typeof window !== 'undefined') {
  const events = ['mousemove', 'mousedown', 'keydown', 'wheel', 'touchstart']
  events.forEach((ev) => window.addEventListener(ev, bumpIdle, { passive: true }))
}

export const statusMessage = writable<string>('')

// ---------- toast notifications ----------
export interface Toast {
  id: number
  text: string
  kind: 'info' | 'error'
}
export const toasts = writable<Toast[]>([])
let toastSeq = 1

export function toast(text: string, kind: 'info' | 'error' = 'info') {
  const id = toastSeq++
  toasts.update((all) => [...all, { id, text, kind }])
  setTimeout(() => {
    toasts.update((all) => all.filter((x) => x.id !== id))
  }, 2600)
}

// ---------- clipboard helper ----------
export async function copyText(text: string) {
  let clear = 10
  settings.subscribe((s) => (clear = s.clipClearSeconds))()
  const res = await api.CopyToClipboard(text, clear)
  if (res && !res.ok) {
    toast(String(res.error), 'error')
  }
}

// ---------- tab actions ----------

export function makeTab(info: DBInfo, tree: GroupNode | null): TabState {
  return {
    info,
    tree,
    selectedGroupId: tree?.id ?? '',
    selectedEntryId: null,
    entries: [],
    searchMode: false,
    searchQuery: '',
    searchResults: [],
  }
}

export async function refreshTree(tab: TabState) {
  const tree = await api.GetTree(tab.info.id)
  tabs.update((all) =>
    all.map((x) => (x.info.id === tab.info.id ? { ...x, tree } : x)),
  )
}

export async function refreshEntries(tab: TabState) {
  if (tab.searchMode) {
    const rows = await api.Search(tab.info.id, tab.searchQuery, '')
    tabs.update((all) =>
      all.map((x) => (x.info.id === tab.info.id ? { ...x, searchResults: rows } : x)),
    )
  } else if (tab.selectedGroupId) {
    const rows = await api.GetEntries(tab.info.id, tab.selectedGroupId)
    tabs.update((all) =>
      all.map((x) => (x.info.id === tab.info.id ? { ...x, entries: rows } : x)),
    )
  }
}

export function selectGroup(sessionId: string, groupId: string) {
  tabs.update((all) =>
    all.map((x) =>
      x.info.id === sessionId
        ? { ...x, selectedGroupId: groupId, selectedEntryId: null, searchMode: false }
        : x,
    ),
  )
}

export function selectEntry(sessionId: string, entryId: string | null) {
  tabs.update((all) =>
    all.map((x) => (x.info.id === sessionId ? { ...x, selectedEntryId: entryId } : x)),
  )
}

export function markDirty(sessionId: string, dirty: boolean) {
  tabs.update((all) =>
    all.map((x) => (x.info.id === sessionId ? { ...x, info: { ...x.info, dirty } } : x)),
  )
}

// ---------- settings bootstrap ----------

export async function loadSettings() {
  const s = await api.GetSettings()
  if (s) {
    settings.set(s as Settings)
    if (s.language) lang.set(s.language)
  }
}

export async function changeLanguage(l: string) {
  await api.SetLanguage(l)
  lang.set(l)
  settings.update((s) => ({ ...s, language: l }))
}

// Derived store: the active tab, for use in $derived contexts and templates.
export const currentTabStore = derived(
  [tabs, activeTabId],
  ([$tabs, $id]) => $tabs.find((x) => x.info.id === $id) ?? null,
)
