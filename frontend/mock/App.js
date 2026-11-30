// Mock of the Wails Go bindings for browser-only visual testing.
// Served at /wailsjs/go/main/App.js path by the dev server.
const tree = {
  id: 'root',
  name: 'Root',
  notes: '',
  iconId: 48,
  expanded: true,
  entries: 5,
  allEntries: 8,
  isRecycleBin: false,
  children: [
    {
      id: 'g1', name: 'Internet', iconId: 1, expanded: true, entries: 3, allEntries: 3,
      isRecycleBin: false, children: [
        { id: 'g2', name: 'Email', iconId: 12, expanded: false, entries: 1, allEntries: 1, isRecycleBin: false, children: [] },
      ],
    },
    { id: 'g3', name: 'Work', iconId: 30, expanded: false, entries: 2, allEntries: 2, isRecycleBin: false, children: [] },
    { id: 'g4', name: 'Banking', iconId: 26, expanded: false, entries: 1, allEntries: 1, isRecycleBin: false, children: [] },
    { id: 'bin', name: 'Recycle Bin', iconId: 43, expanded: false, entries: 1, allEntries: 1, isRecycleBin: true, children: [] },
  ],
}

const entries = [
  { id: 'e1', groupId: 'g1', groupPath: '/Internet', title: 'GitHub', username: 'octocat', password: 'Xk9#mP2$vLq8', url: 'https://github.com', notes: 'Work account', tags: ['dev', 'git'], iconId: 9, expires: false, expired: false, hasTotp: true, hasAttachments: false, created: '2026-01-15T10:00:00Z', modified: '2026-11-20T15:30:00Z', autoTypeEnabled: true, autoTypeSequence: '' },
  { id: 'e2', groupId: 'g1', groupPath: '/Internet', title: 'Wikipedia', username: 'reader', password: 'correct horse battery', url: 'https://wikipedia.org', notes: '', tags: [], iconId: 23, expires: false, expired: false, hasTotp: false, hasAttachments: false, created: '2026-02-01T09:00:00Z', modified: '2026-02-01T09:00:00Z', autoTypeEnabled: true, autoTypeSequence: '' },
  { id: 'e3', groupId: 'g2', groupPath: '/Internet/Email', title: 'Gmail', username: 'user@gmail.com', password: 'aVeryL0ngP@ss!', url: 'https://mail.google.com', notes: '2FA backup codes in attachments', tags: ['email'], iconId: 12, expires: false, expired: false, hasTotp: true, hasAttachments: true, created: '2025-11-03T08:00:00Z', modified: '2026-10-11T12:00:00Z', autoTypeEnabled: true, autoTypeSequence: '' },
  { id: 'e4', groupId: 'g3', groupPath: '/Work', title: 'Jira', username: 'jdoe', password: 'old', url: 'https://jira.corp', notes: '', tags: ['work'], iconId: 38, expires: true, expiryTime: '2026-11-01T00:00:00Z', expired: true, hasTotp: false, hasAttachments: false, created: '2025-06-10T00:00:00Z', modified: '2025-06-10T00:00:00Z', autoTypeEnabled: false, autoTypeSequence: '' },
  { id: 'e5', groupId: 'g4', groupPath: '/Banking', title: 'Bank of Internet', username: 'jdoe', password: 'Tr0ub4dor&3', url: 'https://bank.example', notes: '', tags: ['finance'], iconId: 26, expires: false, expired: false, hasTotp: true, hasAttachments: false, created: '2026-03-12T00:00:00Z', modified: '2026-03-12T00:00:00Z', autoTypeEnabled: true, autoTypeSequence: '' },
]

const info = {
  id: 'db-1', fileName: 'test.kdbx', path: '/home/user/test.kdbx', version: 'KDBX 4.1',
  name: 'Test DB', description: 'demo database', dirty: false, recycleBinEnabled: true,
}

let all = [...entries]

export function GetTree() { return Promise.resolve(structuredClone(tree)) }
export function GetEntries(_s, groupID) {
  let pool = groupID === 'root' ? all : all.filter((e) => e.groupId === groupID)
  if (groupID === 'g1') pool = all.filter((e) => e.groupId === 'g1' || e.groupId === 'g2')
  return Promise.resolve(structuredClone(pool))
}
export function Search(_s, q) {
  const needle = q.toLowerCase()
  return Promise.resolve(structuredClone(all.filter((e) => e.title.toLowerCase().includes(needle) || e.username.toLowerCase().includes(needle))))
}
export function DatabaseInfo() { return Promise.resolve(info) }
export function GetSettings() {
  return Promise.resolve({ language: 'en', hidePasswords: true, clipClearSeconds: 10, lockOnIdle: false, lockIdleSeconds: 300, autoSaveOnExit: false, showGroupPanel: true, showPreviewPanel: true, rememberLastFile: false, lastFile: '', theme: 'auto', confirmDelete: true })
}
export function SetSettings() { return Promise.resolve({ ok: true }) }
export function SetLanguage() { return Promise.resolve({ ok: true }) }
export function GetEntryDetail(_s, id) {
  const e = all.find((x) => x.id === id)
  if (!e) return Promise.resolve(null)
  return Promise.resolve({ ...structuredClone(e), attributes: [{ key: 'API Key', value: 'sk-123', protected: true }], attachments: [{ id: 1, name: 'backup-codes.txt', size: 128 }], autoTypeAssociations: [], historyCount: 2, overrideUrl: '', excludeFromReports: false })
}
export function GetHistory() { return Promise.resolve([{ index: 0, title: 'GitHub', username: 'octo', password: 'old', url: '', notes: '', modified: '2026-05-01T10:00:00Z' }, { index: 1, title: 'GitHub', username: 'octocat', password: 'Xk9#mP2$vLq8', url: 'https://github.com', notes: '', modified: '2026-08-14T09:20:00Z' }]) }
export function GetTOTP() { return Promise.resolve({ code: '123456', seconds: 18 }) }
export function GeneratePassword(cfg) {
  const chars = 'abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789!@#$%^&*'
  let v = ''
  for (let i = 0; i < (cfg.length || 32); i++) v += chars[Math.floor(Math.random() * chars.length)]
  return Promise.resolve({ value: v, entropy: Math.round(cfg.length * 5.7), strength: 'good' })
}
export function EstimateEntropy(pw) { return Math.round((pw || '').length * 5.7) }
export function CopyToClipboard() { return Promise.resolve({ ok: true }) }
export function AllTags() { return Promise.resolve(['dev', 'email', 'work', 'finance']) }
export function OpenFileDialog2(title, kind) {
  if (kind === 'kdbx') return Promise.resolve('/home/user/test.kdbx')
  if ((title || '').toLowerCase().includes('hibp') || (title || '').toLowerCase().includes('pwned')) return Promise.resolve('/home/user/pwned-passwords-sha1.txt')
  return Promise.resolve('')
}
export function SaveFileDialog2(title, kind) {
  if (kind === 'csv') return Promise.resolve('/home/user/test.csv')
  return Promise.resolve('')
}
export function ConfirmQuestion() { return Promise.resolve(true) }
export function CreateEntry(_s, _g, in_) {
  const e = { ...in_, id: 'e-new-' + Math.random().toString(36).slice(2, 7), groupId: _g, groupPath: '', expires: in_.expires ?? false, expired: false, hasTotp: false, hasAttachments: false, created: new Date().toISOString(), modified: new Date().toISOString(), autoTypeEnabled: true, autoTypeSequence: in_.autoTypeSequence ?? '', tags: in_.tags ?? [] }
  all.push(e)
  return Promise.resolve({ ok: true, entry: e })
}
export function UpdateEntry(_s, id, in_) {
  const i = all.findIndex((x) => x.id === id)
  if (i >= 0) all[i] = { ...all[i], ...in_ }
  return Promise.resolve({ ok: true, entry: all[i] })
}
export function DeleteEntry(_s, id) { all = all.filter((e) => e.id !== id); return Promise.resolve({ ok: true }) }
export function CreateGroup(_s, _p, in_) {
  const g = { ...in_, id: 'g-new-' + Math.random().toString(36).slice(2, 7), expanded: false, entries: 0, allEntries: 0, isRecycleBin: false, children: [] }
  return Promise.resolve({ ok: true, group: g })
}
export function GetCustomIcons() { return Promise.resolve([]) }
export function SaveDatabase() { return Promise.resolve({ ok: true }) }
export function CloseDatabase() { return Promise.resolve({ ok: true }) }

export function CreateDatabase() {
  return Promise.resolve({ ok: true, session: 'db-1', info, tree: structuredClone(tree) })
}
export function OpenDatabase() {
  return Promise.resolve({ ok: true, session: 'db-1', info, tree: structuredClone(tree) })
}

// ---- new bindings (lock/quit, db settings, kdf, history, icons) ----

export function LockAll() {
  return Promise.resolve({ ok: true, locked: [{ path: '/home/user/test.kdbx', dirty: false }] })
}
export function LockDatabase() { return Promise.resolve({ ok: true, path: '/home/user/test.kdbx', dirty: false }) }
export function Quit() { return Promise.resolve({ ok: true }) }
export function ListDatabases() { return Promise.resolve([info]) }

export function GetKdfInfo() {
  return Promise.resolve({ ok: true, algorithm: 'Argon2d', iterations: 47, memoryKB: 65536, parallelism: 2 })
}
export function SetKdfParams() { return Promise.resolve({ ok: true }) }
export function CalibrateKdf(targetMs) {
  // ~0.8 iterations per ms per 64 MiB on this class of machine
  return Promise.resolve({ ok: true, iterations: Math.max(1, Math.round(targetMs / 13)), memoryKB: 65536, parallelism: 2 })
}
export function CreateDatabaseWithKdf(_p, _pw, _kf, _v, name, description) {
  return Promise.resolve({ ok: true, session: 'db-1', info: { ...info, name: name || 'Test DB', description }, tree: structuredClone(tree) })
}
export function UpdateDatabaseSettings(_s, in_) {
  return Promise.resolve({ ok: true, info: { ...info, name: in_.name, description: in_.description, recycleBinEnabled: in_.recycleBinEnabled } })
}
export function RestoreHistoryItem() { return Promise.resolve({ ok: true }) }
export function DeleteHistoryItem() { return Promise.resolve({ ok: true }) }
export function AddCustomIconFromFile() {
  return Promise.resolve({ ok: true, uuid: 'ci-1', name: 'icon.png' })
}

// ---- reports bindings (health check / hibp / stats) ----

const healthItems = [
  { entryId: 'e4', title: 'Jira', username: 'jdoe', groupPath: '/Work', password: 'old', entropy: 21, age: 900, reasons: ['short', 'weak', 'old'] },
  { entryId: 'e2', title: 'Wikipedia', username: 'reader', groupPath: '/Internet', password: 'correct horse battery', entropy: 58, age: 300, reasons: ['similar', 'reused'] },
  { entryId: 'e5', title: 'Bank of Internet', username: 'jdoe', groupPath: '/Banking', password: 'Tr0ub4dor&3', entropy: 34, age: 260, reasons: ['similar'] },
]
export function GetHealthCheck() {
  return Promise.resolve({
    ok: true,
    report: {
      items: healthItems,
      weak: 2, short: 1, reused: 1, old: 1, similar: 2, empty: 0,
    },
  })
}
export function CheckHIBP() {
  return Promise.resolve({
    ok: true,
    hashes: 613584,
    report: {
      checked: 5, skipped: 0,
      compromised: [
        { entryId: 'e5', title: 'Bank of Internet', username: 'jdoe', groupPath: '/Banking', password: 'Tr0ub4dor&3', occurrences: 17 },
        { entryId: 'e2', title: 'Wikipedia', username: 'reader', groupPath: '/Internet', password: 'correct horse battery', occurrences: 3 },
      ],
    },
  })
}
export function GetStatistics() {
  return Promise.resolve({
    ok: true,
    report: {
      totalEntries: 5, withPassword: 5, withTotp: 3, withAttachments: 1, withURL: 5,
      expired: 1, expiringSoon: 0, uniquePasswords: 4, avgEntropy: 62.4, minEntropy: 21,
      maxEntropy: 96, avgAgeDays: 180.6, groups: 6, recycleBin: 1,
    },
  })
}

// ---- csv / duplicate / auto-type / drag&drop bindings ----

export function DuplicateEntry(_s, id) {
  const e = all.find((x) => x.id === id)
  if (!e) return Promise.resolve({ ok: false, error: 'not found' })
  const copy = {
    ...structuredClone(e),
    id: 'e-copy-' + Math.random().toString(36).slice(2, 7),
    created: new Date().toISOString(),
    modified: new Date().toISOString(),
  }
  all.push(copy)
  return Promise.resolve({ ok: true, entry: copy })
}
export function MoveGroup() { return Promise.resolve({ ok: true }) }
export function MoveEntry() { return Promise.resolve({ ok: true }) }
export function AutoTypeEntry() { return Promise.resolve({ ok: true }) }
export function ParseCSVHeader() {
  return Promise.resolve({
    ok: true,
    header: ['Group', 'Title', 'Username', 'Password', 'URL', 'Notes', 'TOTP', 'Icon'],
    mapping: { group: 0, title: 1, username: 2, password: 3, url: 4, notes: 5, totp: 6, icon: 7 },
  })
}
export function ImportDatabaseCSV() {
  return Promise.resolve({ ok: true, result: { created: 3, skipped: 0, errors: [] } })
}
export function ExportDatabaseCSV() { return Promise.resolve({ ok: true }) }
