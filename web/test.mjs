import test from 'node:test'
import assert from 'node:assert/strict'
import {summarize, monthAt, filterRows} from './public/model.mjs'

test('calculate integer kopecks, separate currencies and rank categories', () => {
  const row = {category:'A', amount_cents: 101, type:'expense', currency:'RUB'}
  assert.deepEqual(summarize([row, row, {...row,category:'B'}, {...row,type:'income'}, {...row,currency:'EUR'}]),
    {income:101,expense:303,balance:-202,groups:[['A',202],['B',101]]})
})
test('month selection crosses the year boundary', () => {
  assert.equal(monthAt('2026-01', -1), '2025-12')
  assert.equal(monthAt('2026-12', 1), '2027-01')
})
test('filter on the description or category and respect transaction type', () => {
  const row = {category:'Продукты',note:'Покупка',type:'expense'}
  assert.deepEqual(filterRows([row], ' проД ', 'expense'),[row])
  assert.deepEqual(filterRows([row], 'покупка', ''),[row])
  assert.deepEqual(filterRows([row], '', 'income'),[])
})
