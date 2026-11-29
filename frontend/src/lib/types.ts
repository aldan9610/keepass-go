// Types mirroring the Go DTOs (frontend/wailsjs/go/models.ts is generated,
// but a local, stable copy keeps the components decoupled from regen noise).

export interface GroupNode {
  id: string
  name: string
  notes: string
  iconId: number
  customIconUuid?: string
  expanded: boolean
  entries: number
  allEntries: number
  isRecycleBin: boolean
  children?: GroupNode[]
}

export interface EntryRow {
  id: string
  groupId: string
  groupPath: string
  title: string
  username: string
  password: string
  url: string
  notes: string
  tags: string[]
  iconId: number
  customIconUuid?: string
  fgColor?: string
  bgColor?: string
  expires: boolean
  expiryTime?: string
  expired: boolean
  created: string
  modified: string
  accessed: string
  usageCount: number
  hasAttachments: boolean
  hasTotp: boolean
  autoTypeEnabled: boolean
  autoTypeSequence: string
}

export interface EntryAttribute {
  key: string
  value: string
  protected: boolean
}

export interface AttachmentInfo {
  id: number
  name: string
  size: number
}

export interface AutoTypeAssoc {
  window: string
  sequence: string
}

export interface EntryDetail extends EntryRow {
  attributes: EntryAttribute[]
  attachments: AttachmentInfo[]
  autoTypeAssociations: AutoTypeAssoc[]
  historyCount: number
  overrideUrl: string
  excludeFromReports: boolean
}

export interface EntryInput {
  title: string
  username: string
  password: string
  url: string
  notes: string
  tags: string[]
  iconId: number
  customIconUuid: string
  fgColor: string
  bgColor: string
  expires: boolean
  expiryTime: string
  autoTypeEnabled: boolean
  autoTypeSequence: string
  autoTypeAssociations: AutoTypeAssoc[]
  attributes: EntryAttribute[]
  overrideUrl: string
  excludeFromReports: boolean
}

export interface GroupInput {
  name: string
  notes: string
  iconId: number
  customIconUuid: string
  expires: boolean
  expiryTime: string
  autoType: 'inherit' | 'enable' | 'disable'
  searching: 'inherit' | 'enable' | 'disable'
  defaultAutoTypeSequence: string
}

export interface DBInfo {
  id: string
  fileName: string
  path: string
  version: string
  name: string
  description: string
  dirty: boolean
  recycleBinEnabled: boolean
}

export interface HistoryItem {
  title: string
  username: string
  password: string
  url: string
  notes: string
  modified: string
}

export interface TotpConfig {
  secret: string
  issuer: string
  algorithm: string
  digits: number
  period: number
  encoder: string
}

export interface GeneratorConfig {
  length: number
  upper: boolean
  lower: boolean
  numbers: boolean
  braces: boolean
  punctuation: boolean
  quotes: boolean
  dashes: boolean
  math: boolean
  logograms: boolean
  extendedAscii: boolean
  excludeChars: string
  extraChars: string
  excludeLookAlike: boolean
  everyGroup: boolean
  hex: boolean
  mode: string
  wordCount: number
  separator: string
  wordCase: string
}

export interface GeneratorResult {
  value: string
  entropy: number
  strength: string
  error?: string
}

export interface TotpResult {
  code: string
  seconds: number
  error?: string
}

export interface CustomIcon {
  uuid: string
  data: string
  name?: string
}

export interface Settings {
  language: string
  hidePasswords: boolean
  clipClearSeconds: number
  lockOnIdle: boolean
  lockIdleSeconds: number
  autoSaveOnExit: boolean
  showGroupPanel: boolean
  showPreviewPanel: boolean
  rememberLastFile: boolean
  lastFile: string
  theme: string
  confirmDelete: boolean
}

export function emptyEntryInput(): EntryInput {
  return {
    title: '',
    username: '',
    password: '',
    url: '',
    notes: '',
    tags: [],
    iconId: 0,
    customIconUuid: '',
    fgColor: '',
    bgColor: '',
    expires: false,
    expiryTime: '',
    autoTypeEnabled: true,
    autoTypeSequence: '',
    autoTypeAssociations: [],
    attributes: [],
    overrideUrl: '',
    excludeFromReports: false,
  }
}

export function emptyGroupInput(): GroupInput {
  return {
    name: '',
    notes: '',
    iconId: 48,
    customIconUuid: '',
    expires: false,
    expiryTime: '',
    autoType: 'inherit',
    searching: 'inherit',
    defaultAutoTypeSequence: '',
  }
}
