import { describe, it, before, after, afterEach } from 'mocha'
import { expect } from 'chai'
import { By, until } from 'selenium-webdriver'
import {
  loginViaForm,
  headerName,
  waitForHeaderName,
  takeScreenshotOnFailure
} from '../../lib/elements.js'
import { Api } from '../../lib/api.mjs'

const prefsInput = By.id('pref-display-name')
const prefsSave = By.xpath("//input[@id='pref-display-name']/ancestor::form//button[@type='submit']")

async function openPreferencesFromHeader () {
  await webdriver.findElement(By.css('button.user-info')).click()
  const tile = await webdriver.wait(until.elementLocated(By.xpath("//*[normalize-space(text())='User Preferences']")), 10000)
  await tile.click()
  return webdriver.wait(until.elementLocated(prefsInput), 10000)
}

describe('user preferences: display name', function () {
  before(async function () {
    await runner.start({ auth: true })
    await loginViaForm('admin', 'admin')
  })

  after(async function () {
    await runner.stop()
  })

  afterEach(function () {
    takeScreenshotOnFailure(this.currentTest, webdriver)
  })

  it('shows the username in the header until a display name is set', async function () {
    expect(await headerName()).to.equal('admin')
  })

  it('opens from the header via the account page, with Save disabled until changed', async function () {
    const input = await openPreferencesFromHeader()
    expect(await input.getAttribute('value')).to.equal('')
    expect(await input.getAttribute('placeholder')).to.equal('admin')
    expect(await webdriver.findElement(prefsSave).isEnabled()).to.equal(false)
  })

  it('saves a normalised display name and shows it in the header', async function () {
    await webdriver.findElement(prefsInput).sendKeys('  Ada   Lovelace ')
    await webdriver.findElement(prefsSave).click()
    await waitForHeaderName('Ada Lovelace')

    const api = new Api(runner.baseUrl())
    await api.login('admin', 'admin')
    expect((await api.call('GetUserPreferences')).displayName).to.equal('Ada Lovelace')
    const status = await api.call('GetStatus')
    expect(status.username).to.equal('admin')
    expect(status.displayName).to.equal('Ada Lovelace')
  })

  it('keeps the display name across a reload and shows it on the account page', async function () {
    await webdriver.navigate().refresh()
    await waitForHeaderName('Ada Lovelace')
    await webdriver.findElement(By.css('button.user-info')).click()
    await webdriver.wait(until.elementLocated(By.xpath("//h3[normalize-space(text())='Ada Lovelace']")), 10000)
    await webdriver.wait(until.elementLocated(By.xpath("//dt[normalize-space(text())='Display name']")), 10000)
  })

  it('falls back to the username when cleared', async function () {
    await webdriver.findElement(By.xpath("//*[normalize-space(text())='User Preferences']")).click()
    const input = await webdriver.wait(until.elementLocated(prefsInput), 10000)
    await webdriver.wait(async () => (await input.getAttribute('value')) === 'Ada Lovelace', 10000)
    await webdriver.executeScript(
      "const el = arguments[0]; el.value = ''; el.dispatchEvent(new Event('input', { bubbles: true }))",
      input
    )
    await webdriver.findElement(prefsSave).click()
    await waitForHeaderName('admin')
  })
})
