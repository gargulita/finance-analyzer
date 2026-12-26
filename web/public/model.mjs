export function filterRows(rows, query, type) {
  const part = query.trim().toLocaleLowerCase('ru')
  return rows.filter(x => (!type || x.type === type) &&
    [x.category,x.note].some(s => s.toLocaleLowerCase('ru').includes(part)))
}

export function summarize(rows) {
  let income = 0, expense = 0
  const byCategory = new Map()
  for (const {type, amount_cents: value, category, currency} of rows) {
    if (currency !== 'RUB') continue
    if (type === 'income') income += value
    else {
      expense += value
      byCategory.set(category, (byCategory.get(category) || 0) + value)
    }
  }
  return {income, expense, balance: income - expense,
          groups: [...byCategory].sort((a,b) => b[1] - a[1])}
}

export function monthAt(month, offset) {
  const d = new Date(month + '-01T00:00:00Z')
  d.setUTCMonth(d.getUTCMonth() + offset)
  return d.toISOString().slice(0,7)
}
