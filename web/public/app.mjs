import {monthAt, summarize, filterRows} from './model.mjs'

const $ = selector => document.querySelector(selector)
const $$ = selector => [...document.querySelectorAll(selector)]
const today = new Date().toISOString().slice(0,10)
let month = today.slice(0,7), current = 0, registering = false, generation = 0
let token = sessionStorage.token, rows = [], budgets = [], reports = []
const palette = ['#4861f2','#22bda7','#ffab58','#9973ed','#fc7891','#55b8ee']
const money = v => (v/100).toLocaleString('ru-RU',{maximumFractionDigits:2})+' ₽'
const safe = s => String(s).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;')
const icons = {
  left:'M15 6l-6 6 6 6', right:'M9 6l6 6-6 6', plus:'M5 12h14M12 5v14',
  close:'M6 6l12 12M6 18L18 6', exit:'M10 4H4v16h6M9 12h12l-4-4m4 4-4 4',
  in:'M18 6L6 18V8m0 10h10', out:'M6 18L18 6v10m0-10H8',
  Продукты:'M3 4h3l3 12h10l2-8H7M10 20h.2M18 20h.2',
  Жильё:'M3 11l9-8 9 8M5 10v10h14V10M10 20v-6h4v6',
  Транспорт:'M4 16h16V8q0-4-4-4H8Q4 4 4 8ZM4 11h16M8 14h.2M16 14h.2M7 16v4m10-4v4',
  Кафе:'M4 8h13v6q0 5-6 5H9q-5 0-5-5ZM17 9h2q5 3-2 6M8 3v2m5-2v2',
  Досуг:'M9 17V6l10-2v11M9 17a3 3 0 1 1-3-3h3m10 1a3 3 0 1 1-3-3h3',
  other:'M4 5h16v14H4zM4 10h16M8 15h3'
}
const icon = key => `<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="${Object.hasOwn(icons,key)?icons[key]:icons.other}"/></svg>`
$$('[data-icon]').forEach(e => e.innerHTML = icon(e.dataset.icon))
const waves = `<svg viewBox="0 0 650 300" preserveAspectRatio="none">${Array.from({length:42},(_,i)=>
  `<path d="M 0 ${255+i*2} C 240 ${390-i*3} 330 ${80+i*6} 470 ${175+i*3} S 590 ${90+i*4} 690 ${-70+i*5}" fill="none" stroke="white" opacity=".24" stroke-width=".9"/>`).join('')}</svg>`
$('.waves').innerHTML = waves
const messages = {EMAIL_ALREADY_EXISTS:'Этот адрес уже зарегистрирован',INVALID_CREDENTIALS:'Проверьте почту и пароль',
  BUDGET_EXCEEDED:'Расход превышает лимит категории. Измените сумму или бюджет.', DATE_IN_FUTURE:'Выберите дату не позднее сегодняшней.'}

async function api(path, body) {
  const response = await fetch('/api/'+path, {
    method: body?'POST':'GET', body: JSON.stringify(body),
    headers:{'Content-Type':'application/json', ...(token?{Authorization:'Bearer '+token}:{})}
  })
  const data = await response.json()
  if (!response.ok) {
    if (response.status===401 && token) logout()
    throw Error(messages[data.code] || data.message || 'Ошибка API')
  }
  return data
}

async function list(path) {
  const items = []
  for (;;) {
    const page = await api(path+(path.includes('?')?'&':'?')+'limit=100&offset='+items.length)
    items.push(...(page.items || []))
    if (items.length >= page.total || !page.items?.length) return items
  }
}

async function seed() {
  const examples = [
    ['Зарплата',135000,'Аванс и оклад'],['Жильё',35000,'Аренда квартиры'],
    ['Продукты',5300,'Покупки на неделю'],['Досуг',2900,'Билеты в театр'],
    ['Транспорт',3400,'Проездной'],['Кафе',1150,'Завтрак'],
    ['Подработка',18000,'Дизайн сайта'],['Продукты',6400,'Супермаркет'],
    ['Досуг',1350,'Кино'],['Кафе',2850,'Ужин с друзьями'],
    ['Транспорт',780,'Такси'],['Продукты',2340,'Фермерский рынок']
  ]
  for (const [i,[category,value,note]] of examples.entries()) {
    const date = Math.max(1,Number(today.slice(-2))-examples.length+i+1)
    await api('transactions',{category,note,type:i===0||i===6?'income':'expense',
      currency:'RUB',amount_cents:value*100,occurred_at:month+'-'+String(date).padStart(2,'0')+'T00:00:00Z'})
  }
  for(const [category,limit] of [['Продукты',20000],['Транспорт',8000],['Досуг',5000],['Кафе',10000]]) {
    await api('budgets',{month:month+'-01T00:00:00Z',category,limit_cents:limit*100,currency:'RUB'})
  }
}

function logout() {
  sessionStorage.removeItem('token')
  sessionStorage.removeItem('email')
  location.reload()
}
$('#exit').onclick = logout
$('#toggle').onclick = () => {
  registering = !registering
  $('#auth h2').textContent = registering?'Новый аккаунт':'Вход в аккаунт'
  $('#auth .primary').textContent = registering?'Зарегистрироваться':'Войти'
  $('#toggle').textContent = registering?'Уже есть аккаунт':'Создать аккаунт'
  $('#auth .error').textContent = ''
}
$('#demo').onclick = () => login(true)
$('#auth').onsubmit = e => {e.preventDefault();login(false)}
async function login(demo) {
  const form = $('#auth')
  const auth = demo ? {email:crypto.randomUUID()+'@example.test',password:crypto.randomUUID()} : Object.fromEntries(new FormData(form))
  $$('#auth button').forEach(b=>b.disabled=true)
  try {
    if (demo || registering) await api('users',auth)
    token = (await api('auth/login',auth)).access_token
    if (demo) await seed()
    sessionStorage.token = token
    sessionStorage.email = demo?'Демо':auth.email
    start()
  } catch(e) {token = null; $('#auth .error').textContent = e.message}
  finally {$$('#auth button').forEach(b=>b.disabled=false)}
}

function start() {
  $('#account').hidden = $('nav').hidden = $('#dashboard').hidden = false
  $('#login').hidden = true
  $('#email').textContent = sessionStorage.email
  $('#avatar').textContent = sessionStorage.email[0].toUpperCase()
  refresh()
}

async function refresh() {
  const id = ++generation
  $('#status').textContent = 'Загрузка…'
  $('#content').replaceChildren()
  $('#period').textContent = new Date(month+'-01T00:00:00Z').toLocaleString('ru-RU',{month:'long',year:'numeric',timeZone:'UTC'}).replace(' г.','')
  $('#next').disabled = month>=today.slice(0,7)
  const from = month+'-01T00:00:00Z', to = monthAt(month,1)+'-01T00:00:00Z'
  try {
    const result = await Promise.all([list(`transactions?from=${from}&to=${to}`),list('budgets'),list('reports?month='+month)])
    if (generation !== id) return
    rows = result[0].filter(x=>x.currency==='RUB')
    budgets = result[1].filter(x=>x.currency==='RUB' && x.month.startsWith(month))
    reports = result[2]
    $('#status').textContent = ''
    render()
  } catch(e) {if (generation===id) $('#status').textContent = e.message}
}

function overview({income,expense,balance,groups}) {
  let progress = 0
  const stops = groups.map(([,v],i)=>{
    const start = progress
    progress += v*100/expense
    return `${palette[i%6]} ${start}% ${progress}%`
  })
  return `<article class="hero"><span class="waves">${waves}</span>
    <div class="between">Баланс за месяц${income && balance>=0?'<span class="rate">Накоплено '+Math.round(balance/income*100)+'%</span>':''}</div><strong>${money(balance)}</strong>
    <div class="totals">${[income,expense].map((n,i)=>`<div><i>${icon(i?'out':'in')}</i><div>${i?'Расходы':'Доходы'}<b>${money(n)}</b></div></div>`).join('')}</div>
  </article>
  <article><h2>Расходы по категориям</h2><div class="chart">
    <div class="ring" style="background:${expense?'conic-gradient('+stops.join(',')+')':'#e9edf8'}"><div><small>Потрачено</small><b>${money(expense)}</b></div></div>
    <div class="legend">${groups.map(([k,v],i)=>`<div><i style="background:${palette[i%6]}"></i>${safe(k)}<b>${money(v)}</b></div>`).join('') || 'Пока нет расходов'}</div>
  </div></article>`
}
function operations(items) {
  return items.map(x=>{
    const incoming = x.type==='income'
    const date = new Date(x.occurred_at).toLocaleDateString('ru-RU',{day:'numeric',month:'short',timeZone:'UTC'})
    return `<div class="row"><i class="tile ${incoming?'positive':''}">${icon(incoming?'in':x.category)}</i>
      <div><b>${safe(x.note||x.category)}</b><small>${safe(x.category)} · ${date}</small></div>
      <b class="amount ${incoming?'positive':''}">${incoming?'+':'−'}${money(x.amount_cents)}</b></div>`
  }).join('') || '<p>В этом месяце пока нет операций.</p>'
}
function limits(groups) {
  const spent = new Map(groups)
  return budgets.map(({category,limit_cents:limit},i)=>{
    const value = spent.get(category)||0
    return `<button class="budget" data-budget="${i}"><span class="between"><b>${safe(category)}</b><span>${money(value)} <small>из ${money(limit)}</small></span></span>
      <span class="track"><span style="width:${Math.min(100,value/limit*100)}%;background:${value>=limit?'#df4859':palette[i%6]}"></span></span></button>`
  }).join('') || '<p>Задайте лимит расходов по категории.</p>'
}
function render() {
  const totals = summarize(rows)
  const short = current===0
  const tabs = $$('nav button')
  tabs.forEach((b,i)=>b.classList.toggle('active',i===current))
  $('#title').textContent = tabs[current].textContent
  const transactions = `<article><div class="between"><h2>${short?'Последние операции':'Все операции'}</h2>${short?'<button class="link" data-tab="1">Все операции →</button>':''}</div>
    ${short?'':'<div class="filters"><input type="search" id="search" aria-label="Поиск операций" placeholder="Категория или описание"><select aria-label="Тип операций" id="kind"><option value="">Все типы</option><option value="expense">Расходы</option><option value="income">Доходы</option></select></div><p id="matches"></p>'}
    <div id="rows">${operations(short?rows.slice(0,5):rows)}</div></article>`
  const plans = `<article><div class="between"><h2>Бюджеты</h2><button class="link" id="plan">+ Лимит</button></div>${limits(totals.groups)}</article>`
  const summary = `<article><h2>Отчёт за месяц</h2>${reports.map(r=>`<p>Обновлено ${new Date(r.updated_at).toLocaleString('ru-RU')}</p>
    <p>Доходы <b>${money(r.total_income_cents)}</b> · Расходы <b>${money(r.total_expense_cents)}</b></p>
    ${Object.entries(r.expenses_by_category||{}).map(([k,v])=>`<div class="row">${safe(k)}<b class="amount">${money(v)}</b></div>`).join('')}`).join('') ||
    '<p>Отчёта пока нет. Воркер пересчитывает текущий месяц раз в минуту.</p>'}<button class="link" id="reload">Обновить</button></article>`
  $('#content').innerHTML = [`<div class="grid">${overview(totals)}${transactions}${plans}</div>`,transactions,plans,summary][current]
}
document.addEventListener('input', e=>{
  if (!['search','kind'].includes(e.target.id)) return
  const filtered = filterRows(rows,$('#search').value,$('#kind').value)
  const {income,expense} = summarize(filtered)
  $('#matches').textContent = 'Найдено: '+filtered.length+' · Доходы '+money(income)+' · Расходы '+money(expense)
  $('#rows').innerHTML = filtered.length?operations(filtered):'<p>Измените запрос или тип операции.</p>'
})
document.addEventListener('click', e=>{
  const button = e.target.closest('button')
  if (!button) return
  if (button.hasAttribute('data-tab')) {current=Number(button.dataset.tab);refresh()}
  if (button.id==='reload') refresh()
  if (button.id==='prev'||button.id==='next') {month=monthAt(month,button.id==='prev'?-1:1); refresh()}
  if (button.id==='plan'||button.hasAttribute('data-budget')) openEntry(true,budgets[button.dataset.budget])
})
const form = $('#entry'), modal = $('dialog')
$('#add').onclick = ()=>openEntry(false)
$('#close').onclick = ()=>modal.close()
function openEntry(plan,item) {
  form.reset()
  form.dataset.plan = String(plan)
  $('#entry h2').textContent = plan?'Лимит на месяц':'Новая операция'
  $('#entry .error').textContent = ''
  for (const name of ['type','date','note']) {
    form.elements[name].disabled = plan
    form.elements[name].parentElement.hidden = plan
  }
  const categories = new Set(['Продукты','Кафе','Жильё','Транспорт','Досуг','Зарплата',...budgets.map(x=>x.category),...rows.map(x=>x.category)])
  $('#categories').innerHTML = [...categories].map(c=>`<option value="${safe(c)}"></option>`).join('')
  form.elements.category.readOnly = !!item
  if (item) {form.elements.category.value=item.category; form.elements.amount.value=item.limit_cents/100}
  const date = form.elements.date
  date.min = month+'-01'
  date.max = month===today.slice(0,7)?today:new Date(Date.parse(monthAt(month,1)+'-01')-86400000).toISOString().slice(0,10)
  date.value = date.max
  modal.showModal()
}
form.onsubmit = async e=>{
  e.preventDefault()
  const {category,amount,type,date,note} = Object.fromEntries(new FormData(form))
  const value = Math.round(Number(amount)*100)
  const base = {category:category.trim(),currency:'RUB'}
  $('#entry .primary').disabled = true
  try {
    if (form.dataset.plan==='true') await api('budgets',{...base,month:month+'-01T00:00:00Z',limit_cents:value})
    else await api('transactions',{...base,type,note,occurred_at:date+'T00:00:00Z',amount_cents:value})
    modal.close()
    if (current===3) current=0
    refresh()
  } catch(e) {$('#entry .error').textContent=e.message}
  finally {$('#entry .primary').disabled=false}
}
api('health').then(data=>$('#version').textContent='Версия '+data.version).catch(()=>$('#version').textContent='API недоступен')
if (token) start()
