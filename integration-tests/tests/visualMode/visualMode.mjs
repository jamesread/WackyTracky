import { describe, it, before, after, afterEach } from 'mocha'
import { expect } from 'chai'
import { By, Key } from 'selenium-webdriver'
import {
  openList,
  clickRow,
  pressKeys,
  pressShift,
  openDialog,
  rowContents,
  waitForRowCount,
  waitForNoOpenDialog,
  textsOf,
  takeScreenshotOnFailure
} from '../../lib/elements.js'
import { Api } from '../../lib/api.mjs'

const NAMES = ['Alpha', 'Bravo', 'Charlie', 'Delta', 'Echo', 'Foxtrot', 'Golf']

async function selectedRowContents () {
  return textsOf('li.task-row-selected .task-content')
}

async function visualBarText () {
  return (await textsOf('.visual-mode-bar')).join(' ').replace(/\s+/g, ' ')
}

describe('visual mode (v) bulk actions', function () {
  let api, inbox, later, ids

  before(async function () {
    await runner.start()
    api = new Api(runner.baseUrl())
    inbox = await api.inbox()
    later = await api.createList('Later')
    ids = {}
    for (const name of NAMES) ids[name] = (await api.createTask(name, { listId: inbox.id })).id
    await openList(inbox.id, { expectRows: NAMES.length })
  })

  after(async function () {
    await runner.stop()
  })

  afterEach(function () {
    takeScreenshotOnFailure(this.currentTest, webdriver)
  })

  it('v then down, down selects three tasks', async function () {
    await clickRow('Alpha')
    await pressKeys('v', Key.ARROW_DOWN, Key.ARROW_DOWN)
    expect(await selectedRowContents()).to.deep.equal(['Alpha', 'Bravo', 'Charlie'])
    expect(await visualBarText()).to.include('3 tasks selected')
  })

  it('k shrinks the selection and Escape leaves visual mode', async function () {
    await pressKeys('k')
    expect(await selectedRowContents()).to.deep.equal(['Alpha', 'Bravo'])
    await pressKeys(Key.ESCAPE)
    expect(await selectedRowContents()).to.deep.equal([])
    expect(await visualBarText()).to.equal('')
  })

  it('Shift+M moves the whole selection to another list', async function () {
    await clickRow('Alpha')
    await pressKeys('v', 'j', 'j')
    await pressShift('M')
    const dialog = await openDialog('Move to list')
    expect(await dialog.findElement(By.css('.task-details-content')).getText()).to.match(/^3 tasks:/)
    await pressKeys(Key.ENTER) // first (only) other list: Later
    await waitForNoOpenDialog()
    await waitForRowCount(NAMES.length - 3)

    const moved = (await api.listTasks(later.id)).tasks.map((t) => t.id)
    expect(moved).to.have.members([ids.Alpha, ids.Bravo, ids.Charlie])
    expect(await rowContents()).to.deep.equal(['Delta', 'Echo', 'Foxtrot', 'Golf'])
  })

  it('d marks the selection done after one confirmation', async function () {
    await clickRow('Delta')
    await pressKeys('v', 'j')
    await pressKeys('d')
    const dialog = await openDialog('Mark 2 tasks done?')
    await dialog.findElement(By.xpath(".//button[normalize-space(.)='Done']")).click()
    await waitForNoOpenDialog()
    await waitForRowCount(2)
    expect(await api.taskContents(inbox.id)).to.deep.equal(['Foxtrot', 'Golf'])
  })

  it('x cuts the selection and p pastes it into another list', async function () {
    await clickRow('Foxtrot')
    await pressKeys('v', 'j', 'x')
    expect(await selectedRowContents()).to.deep.equal([])
    await openList(later.id, { expectRows: 3 })
    await pressKeys(Key.ESCAPE, 'p')
    await waitForRowCount(5)
    const laterIds = (await api.listTasks(later.id)).tasks.map((t) => t.id)
    expect(laterIds).to.include.members([ids.Foxtrot, ids.Golf])
    expect(await api.taskContents(inbox.id)).to.deep.equal([])
  })

  it('selecting a parent with its subtask acts on the parent once', async function () {
    const parent = await api.createTask('Trip', { listId: inbox.id })
    await api.createTask('Book hotel', { listId: inbox.id, parentTaskId: parent.id })
    await openList(inbox.id, { expectRows: 2 })
    await clickRow('Trip')
    await pressKeys('v', 'j', 'd')
    // Only the parent is confirmed; completing it covers the subtask.
    await openDialog('Mark task done?')
    await pressKeys(Key.ENTER)
    await waitForRowCount(0)
    expect(await api.taskContents(inbox.id)).to.deep.equal([])
  })
})
