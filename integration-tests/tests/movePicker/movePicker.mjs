import { describe, it, before, after, afterEach } from 'mocha'
import { expect } from 'chai'
import { By, Key } from 'selenium-webdriver'
import {
  openList,
  clickRow,
  pressKeys,
  pressShift,
  openDialog,
  waitForRowGone,
  waitForNoOpenDialog,
  activeText,
  activeHasClass,
  takeScreenshotOnFailure
} from '../../lib/elements.js'
import { Api } from '../../lib/api.mjs'

describe('Shift+M move picker', function () {
  let api, inbox, ids

  before(async function () {
    await runner.start()
    api = new Api(runner.baseUrl())
    inbox = await api.inbox()
    for (const title of ['Work', 'Home', 'Someday']) await api.createList(title)
    ids = {
      milk: (await api.createTask('Buy milk', { listId: inbox.id })).id,
      dog: (await api.createTask('Walk dog', { listId: inbox.id })).id
    }
    await openList(inbox.id, { expectRows: 2 })
  })

  after(async function () {
    await runner.stop()
  })

  afterEach(function () {
    takeScreenshotOnFailure(this.currentTest, webdriver)
  })

  it('opens for the selected task with the filter focused and other lists offered', async function () {
    await clickRow('Buy milk')
    await pressShift('M')
    const dialog = await openDialog('Move to list')
    expect(await activeHasClass('move-picker-filter')).to.equal(true)
    const options = await dialog.findElements(By.css('button.move-picker-option'))
    expect(await Promise.all(options.map((o) => o.getText()))).to.deep.equal(['Work', 'Home', 'Someday'])
  })

  it('lets Tab and the arrow keys move between lists', async function () {
    await pressKeys(Key.TAB)
    expect(await activeText()).to.equal('Work')
    await pressKeys(Key.TAB)
    expect(await activeText()).to.equal('Home')
    await pressKeys(Key.ARROW_UP)
    expect(await activeText()).to.equal('Work')
    await pressKeys(Key.ARROW_UP)
    expect(await activeHasClass('move-picker-filter')).to.equal(true)
    await pressKeys(Key.ARROW_DOWN, Key.ARROW_DOWN)
    expect(await activeText()).to.equal('Home')
  })

  it('moves the task to the focused list on Enter, keeping its ID', async function () {
    await pressKeys(Key.ENTER)
    await waitForNoOpenDialog()
    await waitForRowGone('Buy milk')
    const home = await api.listByTitle('Home')
    const { tasks } = await api.listTasks(home.id)
    expect(tasks.map((t) => t.id)).to.deep.equal([ids.milk])
  })

  it('moves to the first match when Enter is pressed in the filter', async function () {
    await clickRow('Walk dog')
    await pressShift('M')
    await openDialog('Move to list')
    await pressKeys('som', Key.ENTER)
    await waitForRowGone('Walk dog')
    const someday = await api.listByTitle('Someday')
    expect((await api.listTasks(someday.id)).tasks.map((t) => t.id)).to.deep.equal([ids.dog])
  })
})
