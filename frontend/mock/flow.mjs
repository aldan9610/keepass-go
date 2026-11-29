// E2E visual flow for keepass-go UI (run in agent-browser eval context is hard;
// this is a bookmarklet-style script executed via a single eval call).
// It opens a database through the mock and drives the main views.
(function () {
  // After page reload, click "Open Database" -> Unlock dialog -> unlock
  const q = (sel) => document.querySelector(sel)
  const btnByText = (txt) =>
    Array.from(document.querySelectorAll('button')).find((b) => b.textContent.trim().includes(txt))

  const step = (fn, ms) => new Promise((res) => setTimeout(() => res(fn()), ms))

  return (async () => {
    // open the Open Database flow
    btnByText('Open Database')?.click()
    await step(() => {}, 300)
    // Unlock dialog: password + OK
    const pw = document.querySelector('.modal input[type=password]')
    if (!pw) return 'NO UNLOCK DIALOG'
    pw.value = 'masterpass'
    pw.dispatchEvent(new Event('input', { bubbles: true }))
    btnByText('OK')?.click()
    await step(() => {}, 500)
    return {
      tree: !!q('.group-tree'),
      rows: document.querySelectorAll('.entry-table tbody tr').length,
      tabs: document.querySelectorAll('.db-tab').length,
    }
  })()
})()
