import { describe, it, before, after, afterEach } from 'mocha'
import { expect } from 'chai'
import { By, Key } from 'selenium-webdriver'
import {
  openList,
  clickRow,
  rowLocator,
  pressKeys,
  rowContents,
  waitForRowCount,
  takeScreenshotOnFailure
} from '../../lib/elements.js'
import { Api } from '../../lib/api.mjs'

describe('cut (xx) and paste (p) move tasks', function () {
  let api, inbox, work, ids

  before(async function () {
    await runner.start()
    api = new Api(runner.baseUrl())
    inbox = await api.inbox()
    work = await api.createList('Work')
    const rent = await api.createTask('Pay rent', { listId: inbox.id })
    await api.createTask('Landlord receipt', { listId: inbox.id, parentTaskId: rent.id })
    await api.setNote(rent.id, 'due on the 1st')
    ids = {
      rent: rent.id,
      mum: (await api.createTask('Call mum', { listId: inbox.id })).id,
      report: (await api.createTask('Quarterly report', { listId: work.id })).id
    }
  })

  after(async function () {
    await runner.stop()
  })

  afterEach(function () {
    takeScreenshotOnFailure(this.currentTest, webdriver)
  })

  it('marks the cut row', async function () {
    await openList(inbox.id, { expectRows: 3 })
    const row = await clickRow('Pay rent')
    await pressKeys('xx')
    await webdriver.wait(async () => (await row.getAttribute('class')).includes('task-row-cut'), 5000)
  })

  it('pastes into another list (top level) as a move: same ID, notes and subtasks kept', async function () {
    await openList(work.id, { expectRows: 1 })
    await pressKeys(Key.ESCAPE) // nothing focused: paste at the list's top level
    await pressKeys('p')
    await webdriver.wait(async () => (await rowContents()).includes('Pay rent'), 10000)

    const { tasks, tree } = await api.listTasks(work.id)
    const rent = tasks.find((t) => t.content === 'Pay rent')
    expect(rent.id).to.equal(ids.rent)
    expect(tree[work.id].ids).to.include(ids.rent)
    expect(tasks.map((t) => t.content)).to.include('Landlord receipt')
    expect(await api.notes(ids.rent)).to.equal('due on the 1st')
    expect(await api.taskContents(inbox.id)).to.deep.equal(['Call mum'])
  })

  it('pastes under the focused row', async function () {
    await openList(inbox.id, { expectRows: 1 })
    await clickRow('Call mum')
    await pressKeys('xx')
    await openList(work.id, { expectRows: 3 })
    await clickRow('Quarterly report')
    await pressKeys('p')
    await waitForRowCount(4)

    const { tasks } = await api.listTasks(work.id)
    const mum = tasks.find((t) => t.content === 'Call mum')
    expect(mum.id).to.equal(ids.mum)
    expect(mum.parentType).to.equal('task')
    expect(mum.parentId).to.equal(ids.report)
    expect(await api.taskContents(inbox.id)).to.deep.equal([])
  })

  it('refuses to paste a cut task under itself', async function () {
    await clickRow('Quarterly report')
    await pressKeys('xx')
    await pressKeys('p')
    await webdriver.wait(async () => (await webdriver.findElements(By.xpath("//*[contains(text(),'Cannot paste a cut task under itself')]"))).length > 0, 5000)
    const row = await webdriver.findElement(rowLocator('Quarterly report'))
    expect(await row.getAttribute('class')).to.include('task-row-cut')
  })
})
