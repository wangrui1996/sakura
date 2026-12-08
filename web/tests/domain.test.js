import test from 'node:test'
import assert from 'node:assert/strict'
import { canAnswer, sectionState, sectionSignature, duration, percent, trainingInput, clipBounds, chooseNumber } from '../src/utils/domain.js'
const start = Date.parse('2026-12-07T00:00:00Z'), finish = start + 60000
const s = { id: 1, paper_section_id: 15, started_at: new Date(start).toISOString(), deadline_at: new Date(finish).toISOString() }
test('考试分段边界：开始时开放，截止时锁定', () => {
  assert.equal(sectionState(s, start - 1), 'pending'); assert.equal(sectionState(s, start), 'open'); assert.equal(sectionState(s, finish), 'closed'); assert.equal(sectionSignature([s], finish), '1:closed')
})
test('模拟考试允许分段内修改选项，锁定后禁止', () => {
  const a = { status:'active', mode:'mock_exam', sections:[s] }, i = { section_id:15, selected_option_id:8, result:null }
  assert.equal(canAnswer(a,i,start),true); assert.equal(canAnswer(a,i,finish),false); assert.equal(canAnswer(a,{...i,section_id:16},start),false)
  assert.equal(canAnswer({...a,status:'submitted'},i,start),false)
})
test('普通训练判分后锁定', () => {
  const a={status:'active',mode:'specialized',sections:[]}; assert.equal(canAnswer(a,{result:null}),true);assert.equal(canAnswer(a,{result:'wrong'}),false)
})
test('正确率包括未答题，空数据不显示虚假零分',()=>{assert.equal(percent(3,4),'75.0%');assert.equal(percent(0,0),'—');assert.equal(duration(-100),'00:00');assert.equal(duration(3661000),'01:01:01')})
test('毫秒音频切片，整段音频和时长限制',()=>{assert.deepEqual(clipBounds({start_ms:1500,end_ms:3500},10),{start:1.5,end:3.5});assert.deepEqual(clipBounds({start_ms:null,end_ms:null},9),{start:0,end:9});assert.equal(clipBounds({end_ms:11000},10).end,10)})
test('训练参数与原题编号契约',()=>{assert.deepEqual(trainingInput('favorites','listening','listening_task','20'),{mode:'favorites',skill:'listening',type_code:'listening_task',limit:20});assert.equal(chooseNumber({}, {id:99,source_no:4},0),4)})
