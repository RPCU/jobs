const $ = (id) => document.getElementById(id)
const ICONS = {
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.4 11.4 1.4 1.4M2 12h2m16 0h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
  close: '<path d="M6 6l12 12M18 6 6 18"/>',
  edit: '<path d="M4 20h4L19 9l-4-4L4 16zM13 7l4 4"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  trash: '<path d="M4 7h16M10 11v6m4-6v6M6 7l1 13h10l1-13M9 7V4h6v3"/>',
}
// Markup is only ever built from these constants; names always go through
// textContent.
function icon(name) {
  const t = document.createElement('template')
  t.innerHTML = `<svg class="i" viewBox="0 0 24 24" aria-hidden="true">${ICONS[name]}</svg>`
  return t.content.firstChild
}
function el(tag, props = {}, ...children) {
  const n = document.createElement(tag)
  for (const [k, v] of Object.entries(props)) {
    if (v === undefined || v === null || v === false) continue
    if (k.startsWith('on')) n.addEventListener(k.slice(2), v)
    else if (k === 'class') n.className = v
    else n.setAttribute(k, v === true ? '' : v)
  }
  n.append(...children.flat().filter((c) => c !== null && c !== undefined && c !== false))
  return n
}
const iconBtn = (name, label, onclick, cls = '') => el('button', { class: `icon-btn ${cls}`, type: 'button', 'aria-label': label, title: label, onclick }, icon(name))

let state = null
// The state, and when it was read: a form can stay open for long.
function take(next) { state = { ...next, at: Date.now() } }
const shown = ({ now, at, ...rest }) => JSON.stringify(rest)

async function api(path, method = 'GET', body) {
  let res
  try {
    res = await fetch(path, { method, headers: body && { 'Content-Type': 'application/json' }, body: body && JSON.stringify(body) })
  } catch { throw new Error('The server did not answer. Is the VPN on?') }
  if (res.status === 401) { location.href = '/auth/login'; return new Promise(() => {}) }
  const out = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(out.error || `The server answered ${res.status}.`)
  return out
}
// Every change answers with the new state. A second click while one is on its
// way must not do it twice.
const pending = new Set()
let changes = 0
async function change(path, method, body, done) {
  const key = `${method} ${path}`
  if (pending.has(key)) return false
  pending.add(key)
  try {
    const next = await api(path, method, body)
    changes++
    take(next)
    draw()
    if (done) toast(done)
    return true
  } catch (e) {
    toast(e.message, true)
    return false
  } finally {
    pending.delete(key)
  }
}
// Kept here: redrawing a dialog takes it off the page while it is inside.
const toasts = $('toasts')
function toast(text, bad) {
  const t = el('div', { class: bad ? 'toast bad' : 'toast' }, text)
  // An open dialog covers the page: show the message inside it.
  const host = $('confirm').open ? $('confirm') : $('drawer').open ? $('drawer') : document.body
  host.append(toasts)
  toasts.append(t)
  setTimeout(() => t.remove(), bad ? 8000 : 4000)
}
function confirm(title, text, action, run, tone = 'danger') {
  const d = $('confirm')
  d.replaceChildren(
    el('h2', { id: 'confirm-title' }, title), el('p', {}, text),
    el('div', { class: 'modal-act' },
      el('button', { class: 'btn', type: 'button', autofocus: true, onclick: () => d.close() }, 'Cancel'),
      el('button', { class: `btn ${tone}`, type: 'button', onclick: () => { d.close(); run() } }, action)))
  d.showModal()
}

// Page
const plural = (n, one, many = `${one}s`) => `${n} ${n === 1 ? one : many}`
const money = (n) => (n < 10000 ? n : `${Math.round(n / 1000)}k`)
const pay = (s) => (s.max ? `${s.min === s.max ? money(s.max) : `${money(s.min)}–${money(s.max)}`} ${s.currency} a year` : '')
const upper = (s) => s && s[0].toUpperCase() + s.slice(1)
const span = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })
function ago(at) {
  const h = Math.round((new Date(at) - Date.now()) / 3600e3)
  return h > -1 ? 'just now' : h > -24 ? span.format(h, 'hour') : span.format(Math.round(h / 24), 'day')
}

let open = location.hash.slice(1), found = null, asked = 0
function draw() {
  $('who').textContent = state.name
  $('demo').hidden = !state.demo
  const { bots } = state, on = bots.filter((b) => b.on && b.linked)
  $('hero').dataset.state = bots.some((b) => b.problem) ? 'bad' : on.length ? 'good' : 'loading'
  $('headline').textContent = on.length ? `${plural(on.length, 'bot')} looking for jobs` : bots.length ? 'Give your bot a Discord channel' : 'Make your first bot'
  $('subline').textContent = state.reading ? `${plural(state.jobs, 'job')} so far. Still reading where they come from: ${plural(state.reading, 'page')} left, about ${plural(Math.ceil(state.reading / 30), 'minute')}. Bots post by themselves once it is done.` : `Each bot looks through ${plural(state.jobs, 'job')} of ${state.companies} companies and a few other places, and posts the ones you want on Discord.`
  $('bots').replaceChildren(...bots.map(row))
  const credit = (list) => list.flatMap((s, i) => [i ? ', ' : '', el('a', { href: s.url, target: '_blank', rel: 'noopener' }, s.name), state.sources[s.name]?.problem ? ' (not answering)' : ''])
  const general = (s) => state.general.includes(s.name)
  $('sites').replaceChildren(`Jobs from the career pages of ${state.companies} companies, `, ...credit(state.sites.filter((s) => !general(s))), '. For bots that also want general job sites: ', ...credit(state.sites.filter(general)), '.')
  if (!bots.some((b) => b.id === open)) open = bots[0]?.id || ''
  results()
}

function where(f) { return f.places.length ? f.places.join(', ') : 'any country' }
function row(b) {
  const [tone, text] = !b.on ? ['off', 'Paused'] : b.problem ? ['bad', 'Can’t post'] : b.linked ? ['good', 'On'] : ['warn', 'No channel']
  return el('article', { class: `message ${tone}`, 'aria-current': b.id === open && 'true' },
    el('div', {}, el('h3', {}, b.name, ' ', el('span', { class: `pill ${tone}` }, text)),
      el('p', {}, `${b.filter.titles.slice(0, 4).join(', ')}${b.filter.titles.length > 4 ? ` and ${b.filter.titles.length - 4} more` : ''} · ${where(b.filter)}${b.filter.remote ? ' · remote' : ''}`),
      el('p', { class: 'sub' }, [b.linked ? `Posts through “${b.channel || 'webhook'}”, ${b.daily ? 'every morning' : 'as they come'}` : '', b.posted ? `${plural(b.posted, 'job')} posted` : '', b.team ? 'RPCU team' : ''].filter(Boolean).join(' · ')),
      b.problem && el('p', { class: 'why' }, b.problem)),
    el('div', { class: 'act' },
      el('button', { class: 'btn', type: 'button', onclick: () => show(b.id) }, b.found || !state.reading ? `See ${plural(b.found, 'job')}` : 'Still looking…'),
      b.linked ? el('button', { class: 'btn quiet', type: 'button', onclick: (e) => post(b, e.currentTarget) }, 'Post now') : el('button', { class: 'btn primary', type: 'button', onclick: () => edit(b, true) }, 'Add Discord'),
      iconBtn('edit', `Edit ${b.name}`, () => edit(b)),
      iconBtn('trash', `Delete ${b.name}`, () => confirm(`Delete ${b.name}?`, 'What it posted stays on Discord.', 'Delete', () => change(`/api/bots/${b.id}`, 'DELETE', undefined, 'Bot deleted')), 'delete')))
}

async function post(b, button) {
  button.disabled = true
  try {
    const { posted } = await api(`/api/bots/${b.id}/post`, 'POST')
    toast(posted ? `${plural(posted, 'job')} posted` : 'Everything that fits was posted already, or no job fits')
    take(await api('/api/state'))
    draw()
  } catch (e) { toast(e.message, true) } finally { button.disabled = false }
}

function show(id) {
  open = id
  history.replaceState(null, '', `#${id}`)
  draw()
  $('found').scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const about = (j) => [j.company, j.where, !j.remote && 'office or hybrid', upper(j.level), j.type && j.type !== 'full-time' && upper(j.type)].filter(Boolean).join(' · ')
const japanese = { none: 'No Japanese needed', some: 'Conversational Japanese', good: 'Business or fluent Japanese' }
const far = (j) => [j.abroad === 'yes' && 'Helps with a visa or the move', j.abroad === 'no' && 'No visa help', japanese[j.japanese]].filter(Boolean).join(' · ')
const tagList = (j, n) => j.skills.length > 0 && el('span', { class: 'tags' }, j.skills.slice(0, n).map((s) => el('span', {}, s)))
// read shows the whole offer here; the application itself is on its site.
async function read(j) {
  const text = el('div', { class: 'offer', 'aria-live': 'polite' }, el('p', { class: 'sub' }, 'Loading…'))
  drawer(j.title, el('div', { class: 'form' },
    el('div', {}, el('p', {}, about(j)), far(j) && el('p', { class: 'sub' }, far(j)), el('p', { class: 'sub' }, [pay(j.salary), ago(j.posted)].filter(Boolean).join(' · ')), tagList(j, 30)),
    text,
    el('div', { class: 'form-act' }, j.links.map((l, i) => el('a', { class: `btn ${i ? '' : 'primary'}`, href: l.url, target: '_blank', rel: 'noopener' }, `Open on ${l.source}`)))))
  try {
    const { text: all } = await api(`/api/jobs/${j.id}`)
    text.replaceChildren(...(all ? all.split('\n').map((l) => el('p', { class: l.startsWith('•') ? 'point' : l.length < 60 && !/[.,;]$/.test(l) ? 'head' : null }, l)) : [el('p', { class: 'sub' }, `${j.links[0].source} only shares the title and the link. The description is on its page.`)]))
  } catch (e) { text.replaceChildren(el('p', {}, e.message)) }
}
const card = (j) => el('a', { class: 'job', href: j.links[0].url, target: '_blank', rel: 'noopener', onclick: (e) => { if (!e.ctrlKey && !e.metaKey && !e.shiftKey) { e.preventDefault(); read(j) } } },
  el('span', { class: 'txt' }, el('b', {}, j.title), el('span', { class: 'sub' }, [about(j), far(j)].filter(Boolean).join(' · ')), tagList(j, 8)),
  el('span', { class: 'side' }, pay(j.salary) && el('b', { class: 'num' }, pay(j.salary)), el('span', { class: 'sub' }, `${ago(j.posted)} · ${j.links.map((l) => l.source).join(', ')}`)))

async function results() {
  const b = state.bots.find((x) => x.id === open), turn = ++asked
  $('found').hidden = !b
  if (!b) return
  $('found-title').textContent = `Found by ${b.name}`
  if (found?.id !== b.id) $('jobs').replaceChildren(el('p', { class: 'empty' }, 'Looking…'))
  try {
    const out = await api(`/api/bots/${b.id}/jobs`)
    if (turn !== asked) return
    found = { id: b.id, ...out }
    search()
  } catch (e) { if (turn === asked) $('jobs').replaceChildren(el('p', { class: 'empty' }, e.message)) }
}
function search() {
  if (!found) return
  const words = $('search').value.toLowerCase().split(/\s+/).filter(Boolean)
  const list = found.jobs.filter((j) => { const t = `${j.title} ${j.company} ${j.where} ${j.skills.join(' ')}`.toLowerCase(); return words.every((w) => t.includes(w)) })
  $('jobs').replaceChildren(...(list.length ? list.map(card) : [el('p', { class: 'empty' }, words.length ? 'No job has these words.' : state.reading ? 'Nothing yet. The job sites are still being read.' : 'No job fits. Try fewer limits.')]))
  $('more').hidden = found.total <= found.jobs.length
  $('more').textContent = `The newest ${found.jobs.length} of ${found.total}.`
}

// tags is a list of words to type: Enter or a comma adds one.
let lists = 0
function tags(values, { placeholder, choices, change }) {
  const chosen = [...values], known = choices && new Map(choices.map((c) => [c.toLowerCase(), c])), id = `list-${++lists}`
  const input = el('input', { placeholder, maxlength: 60, autocomplete: 'off', list: choices && id, enterkeyhint: 'done' })
  const box = el('span', { class: 'tagbox', onclick: (e) => e.target === box && input.focus() })
  const paint = () => { box.replaceChildren(...chosen.map((v) => el('span', { class: 'tag' }, v, el('button', { type: 'button', 'aria-label': `Remove ${v}`, onclick: () => { chosen.splice(chosen.indexOf(v), 1); paint(); change(); input.focus() } }, '×'))), input) }
  const add = (last) => {
    const parts = input.value.split(','), rest = last ? '' : parts.pop()
    let bad = ''
    for (const p of parts) {
      const v = known ? known.get(p.trim().toLowerCase()) : p.trim().toLowerCase()
      if (v && !chosen.includes(v)) chosen.push(v)
      else if (!v && p.trim()) bad = p.trim()
    }
    input.value = bad || rest
    input.setCustomValidity(bad ? 'Choose a place from the list.' : '')
    if (bad) input.reportValidity()
    paint()
    change()
    return !bad
  }
  input.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') { e.preventDefault(); if (input.value.trim()) add(true); input.focus() }
    if (e.key === 'Backspace' && !input.value && chosen.length) { chosen.pop(); paint(); change(); input.focus() }
  })
  input.addEventListener('input', () => {
    input.setCustomValidity('')
    if (input.value.includes(',') || known?.get(input.value.toLowerCase()) === input.value) { add(!input.value.includes(',')); input.focus() }
  })
  // What was typed and left there counts too.
  input.addEventListener('change', () => { if (input.value.trim()) add(true) })
  paint()
  return { node: el('span', {}, box, choices && el('datalist', { id }, choices.map((c) => el('option', { value: c })))), get: () => [...chosen] }
}
const group = (label, node, hint) => el('div', { class: 'field', role: 'group', 'aria-label': label }, el('span', {}, label), node, hint && el('small', {}, hint))
const boxes = (names, on, all) => names.map((n) => el('label', { class: 'check' }, el('input', { type: 'checkbox', value: n, checked: on.includes(n) }), all(n)))
const ticked = (list) => list.map((l) => l.firstChild).filter((i) => i.checked).map((i) => i.value)

function edit(b, discord, preset) {
  const v = b || { name: preset?.name || '', on: true, daily: false, team: state.admin, filter: { ...(preset || state.presets[0]).filter } }
  let timer, turn = 0
  const change1 = () => { clearTimeout(timer); timer = setTimeout(preview, 350) }
  const f = v.filter
  const titles = tags(f.titles, { placeholder: 'Add a title…', change: change1 })
  const skills = tags(f.skills, { placeholder: 'Add a skill…', change: change1 })
  const without = tags(f.without, { placeholder: 'Add a word…', change: change1 })
  const places = tags(f.places, { placeholder: f.places.length ? 'Add a place…' : 'Any country', choices: state.places, change: change1 })
  const towns = tags(f.towns || [], { placeholder: 'Any town', change: change1 })
  const levels = boxes(state.levels, f.levels, upper), types = boxes(state.types, f.types, upper)
  const i = {
    name: el('input', { required: true, maxlength: 60, value: v.name, placeholder: 'Platform jobs in Europe' }),
    min: el('input', { type: 'number', min: 0, max: 60, value: f.minSkills, inputmode: 'numeric' }),
    salary: el('input', { type: 'number', min: 0, max: 1000000, step: 1000, value: f.salary || '', placeholder: 'No minimum', inputmode: 'numeric' }),
    paid: el('input', { type: 'checkbox', checked: f.paid }), remote: el('input', { type: 'checkbox', checked: f.remote }), general: el('input', { type: 'checkbox', checked: f.general }),
    move: el('input', { type: 'checkbox', checked: f.move }),
    japanese: el('select', {}, [['', 'Doesn’t matter'], ['none', 'Not required'], ['some', 'Conversational at most']].map(([value, text]) => el('option', { value, selected: value === (f.japanese || '') }, text))),
    zone: el('input', { value: f.zone, placeholder: 'Any', list: 'zones', autocomplete: 'off' }),
    hook: el('input', { type: 'password', autocomplete: 'off', placeholder: b?.linked ? 'Paste another one to change it' : 'https://discord.com/api/webhooks/…' }),
    pace: el('select', {}, el('option', { value: '', selected: !v.daily }, 'As they come'), el('option', { value: 'daily', selected: v.daily }, 'Once a day, at 9:00')),
    on: el('input', { type: 'checkbox', checked: v.on }), team: el('input', { type: 'checkbox', checked: v.team }),
    off: el('input', { type: 'checkbox' }),
  }
  const filter = () => ({ titles: titles.get(), skills: skills.get(), without: without.get(), places: places.get(), towns: towns.get(), minSkills: Math.min(+i.min.value || 0, skills.get().length),
    remote: i.remote.checked, general: i.general.checked, levels: ticked(levels), types: ticked(types), salary: Math.round(+i.salary.value || 0), paid: i.paid.checked, zone: i.zone.value.trim(), move: i.move.checked, japanese: i.japanese.value })
  const out = el('div', { class: 'preview', 'aria-live': 'polite' })
  async function preview() {
    const mine = ++turn
    try {
      const { total, jobs } = await api('/api/preview', 'POST', filter())
      if (mine !== turn) return
      out.replaceChildren(el('b', {}, total ? `${plural(total, 'job')} right now` : state.reading ? 'No job yet, still reading the job sites' : 'No job right now'),
        el('small', {}, total ? jobs.map((j) => [j.title, j.company].filter(Boolean).join(', ')).join(' · ') : 'More are looked for once the bot is saved.'))
    } catch (e) { if (mine === turn) out.replaceChildren(el('b', {}, e.message)) }
  }
  const save = async (e) => {
    e.preventDefault()
    const body = { name: i.name.value, on: i.on.checked, daily: i.pace.value === 'daily', team: i.team.checked, filter: filter(), webhook: i.hook.value.trim(), off: i.off.checked }
    const button = e.submitter
    if (button) button.disabled = true
    if (await change(b ? `/api/bots/${b.id}` : '/api/bots', b ? 'PUT' : 'POST', body, b ? 'Saved' : 'Your bot starts looking now')) $('drawer').close()
    if (button) button.disabled = false
  }
  drawer(b ? `Edit ${b.name}` : 'New bot', el('form', { class: 'form', onsubmit: save, oninput: change1 },
    !b && group('Start from', el('div', { class: 'presets' }, state.presets.map((p) => el('button', { class: 'btn', type: 'button', 'aria-pressed': String(p === (preset || state.presets[0])), onclick: () => edit(null, false, p) }, p.name))), 'You can change everything after.'),
    out,
    field('Name', i.name, 'Also its name on Discord.'),
    el('fieldset', {}, el('legend', {}, 'Discord'),
      field(b?.linked ? `Channel (now through “${b.channel || 'webhook'}”)` : 'Channel webhook', i.hook, 'In Discord: Edit Channel, Integrations, Webhooks, New Webhook, Copy Webhook URL. It stays secret: nobody can read it here again.'),
      b?.linked && el('label', { class: 'check' }, i.off, 'Disconnect this channel'),
      field('Posts', i.pace)),
    group('Job titles', titles.node, 'One of them has to be in the title. Press Enter after each.'),
    group('Where', places.node, 'Countries or regions the job is open to. “Worldwide” means open to everyone. Empty: any country.'),
    el('label', { class: 'check' }, i.remote, 'Remote jobs only: leaves out offices, hybrid ones and those that don’t say'),
    el('label', { class: 'check' }, i.move, 'Only jobs that help with a visa or the move'),
    field('Japanese, for jobs in Japan', i.japanese, 'Taken from what the job asks for. Jobs that don’t say it are kept.'),
    group('Towns, for office jobs', towns.node, 'Only used when the box above isn’t ticked. For example Paris or Tokyo.'),
    el('label', { class: 'check' }, i.general, 'Also search general job sites: more jobs, but less carefully chosen'),
    group('Skills', skills.node, 'Looked for in the whole job offer.'),
    field('How many of these skills at least', i.min),
    group('Not in the title', without.node),
    group('Level', el('div', { class: 'checks' }, levels), 'None ticked: all. Taken from the title, or the years of experience asked for (junior: up to 2, mid: 3 or 4). Jobs that say neither are kept, unless only Junior is ticked.'),
    group('Contract', el('div', { class: 'checks' }, types)),
    el('fieldset', {}, field('Lowest salary, in euros a year', i.salary, 'Other currencies are converted roughly.'), el('label', { class: 'check' }, i.paid, 'Leave out jobs that don’t say their salary')),
    field('Your time zone', i.zone, 'Leaves out jobs that ask for other hours. For example Europe/Paris or Asia/Tokyo.'),
    el('datalist', { id: 'zones' }, (Intl.supportedValuesOf?.('timeZone') || []).map((z) => el('option', { value: z }))),
    el('div', { class: 'checks' }, el('label', { class: 'check' }, i.on, 'Switched on'), state.admin && el('label', { class: 'check' }, i.team, 'For the RPCU team: all admins see and change it')),
    el('div', { class: 'form-act' }, el('button', { class: 'btn', type: 'button', onclick: () => $('drawer').close() }, 'Cancel'), el('button', { class: 'btn primary', type: 'submit' }, b ? 'Save' : 'Make the bot'))))
  preview()
  if (discord) i.hook.focus()
}

// Dialogs
function drawer(title, ...content) {
  const d = $('drawer')
  d.replaceChildren(el('div', { class: 'd-head' }, el('div', {}, el('h2', { id: 'drawer-title' }, title)), iconBtn('close', 'Close', () => d.close())), ...content)
  if (!d.open) d.showModal()
  d.scrollTop = 0
}
const field = (label, input, hint) => el('label', { class: 'field' }, el('span', {}, label), input, hint && el('small', {}, hint))

// Start
$('theme').append(icon('sun'))
$('theme').addEventListener('click', () => {
  const root = document.documentElement
  const light = root.dataset.theme ? root.dataset.theme === 'light' : matchMedia('(prefers-color-scheme: light)').matches
  root.dataset.theme = light ? 'dark' : 'light'
  localStorage.setItem('theme', root.dataset.theme)
})
$('drawer').addEventListener('close', () => document.body.append(toasts))
$('confirm').addEventListener('close', () => ($('drawer').open ? $('drawer') : document.body).append(toasts))
$('add').addEventListener('click', () => edit())
$('search').addEventListener('input', search)
async function refresh() {
  // A form being filled in must not change under the user.
  if (document.hidden || $('drawer').open || $('confirm').open) return
  const before = changes
  try {
    const next = await api('/api/state')
    // Something changed meanwhile: this answer may be older.
    if (before !== changes) return
    const same = state && shown(state) === shown(next)
    take(next)
    // Drawing again would lose the focus and be read out loud each minute.
    if (!same) draw()
  } catch (e) {
    if (state) return
    $('hero').dataset.state = 'bad'
    $('headline').textContent = 'The bots could not be read'
    $('subline').textContent = e.message
  }
}
document.addEventListener('visibilitychange', refresh)
setInterval(() => { if (state?.reading) refresh() }, 10e3)
setInterval(refresh, 60e3)
refresh()
