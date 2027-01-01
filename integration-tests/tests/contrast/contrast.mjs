import { describe, it, before, after, afterEach } from 'mocha'
import { expect } from 'chai'
import { By, Key, until } from 'selenium-webdriver'
import {
  openList,
  clickRow,
  pressKeys,
  openDialog,
  takeScreenshotOnFailure
} from '../../lib/elements.js'
import { lowContrastText } from '../../lib/contrast.mjs'
import { Api } from '../../lib/api.mjs'

async function setTheme (theme) {
  await webdriver.get(runner.baseUrl())
  await webdriver.executeScript("localStorage.setItem('picocrank-theme', arguments[0])", theme)
  await webdriver.navigate().refresh()
}

async function expectReadable () {
  expect(await lowContrastText()).to.deep.equal([])
}

for (const theme of ['light', 'dark']) {
  describe(`text contrast: ${theme} theme`, function () {
    let inbox

    before(async function () {
      await runner.start()
      const api = new Api(runner.baseUrl())
      inbox = await api.inbox()
      await api.createTask('Buy milk @shop #urgent', { listId: inbox.id })
      await api.createTask('Walk dog', { listId: inbox.id })
      await setTheme(theme)
    })

    after(async function () {
      await webdriver.executeScript("localStorage.removeItem('picocrank-theme')")
      await runner.stop()
    })

    afterEach(function () {
      takeScreenshotOnFailure(this.currentTest, webdriver)
    })

    for (const path of ['', 'control-panel', 'control-panel/iam', 'control-panel/task-property-properties', 'users']) {
      it(`/${path} is readable`, async function () {
        await webdriver.get(runner.baseUrl() + path)
        await webdriver.wait(until.elementLocated(By.css('main section')), 10000)
        await webdriver.wait(async () => !(await webdriver.findElement(By.css('main')).getText()).includes('Loading…'), 10000)
        await expectReadable()
      })
    }

    it('the page background follows the theme', async function () {
      const [body, expected] = await webdriver.executeScript(`
        const probe = document.body.appendChild(document.createElement('div'))
        probe.style.backgroundColor = 'var(--body-bg-color)'
        const colors = [document.body, probe].map((el) => getComputedStyle(el).backgroundColor)
        probe.remove()
        return colors`)
      expect(body).to.equal(expected)
    })

    it('a task list is readable, including cut rows and inline edit', async function () {
      await openList(inbox.id, { expectRows: 2 })
      await expectReadable()
      await clickRow('Buy milk')
      await pressKeys('x', 'x')
      await expectReadable()
      await pressKeys('e')
      await webdriver.wait(until.elementLocated(By.css('.task-inline-input')), 10000)
      await expectReadable()
    })

    it('the task details and shortcuts dialogs are readable', async function () {
      await openList(inbox.id, { expectRows: 2 })
      await webdriver.actions().contextClick(await webdriver.findElement(By.css('.task-row'))).perform()
      await openDialog('Task details')
      await expectReadable()
      await pressKeys(Key.ESCAPE)
      await openList(inbox.id, { expectRows: 2 })
      await pressKeys('?')
      await openDialog('Keyboard shortcuts')
      await expectReadable()
    })
  })
}
