import { By, Condition, Key, until, error } from 'selenium-webdriver'
import fs from 'fs'

const WAIT_MS = 10000

export function takeScreenshotOnFailure (test, driver) {
  if (test.state === 'failed') {
    const title = test.fullTitle().replace(/[^\w\s-]/g, '_').replace(/\s+/g, '_')
    console.log('Test failed, taking screenshot: ' + title)
    driver.takeScreenshot().then((img) => {
      fs.mkdirSync('screenshots', { recursive: true })
      fs.writeFileSync('screenshots/' + title + '.failed.png', img, 'base64')
    })
  }
}

export async function getRootAndWait () {
  await webdriver.get(runner.baseUrl())
  await webdriver.wait(
    new Condition('page has title', async () => {
      const title = await webdriver.getTitle()
      return title != null && title.length > 0
    }),
    WAIT_MS
  )
}

/** Log in through the UI login form (auth-enabled servers). */
export async function loginViaForm (username = 'admin', password = 'admin') {
  await getRootAndWait()
  await webdriver.wait(until.elementLocated(By.id('username')), WAIT_MS)
  await webdriver.findElement(By.id('username')).sendKeys(username)
  await webdriver.findElement(By.id('password')).sendKeys(password)
  await webdriver.findElement(By.css('form.local-login-form button[type=submit]')).click()
  await waitForHeaderName(username)
}

/** The name shown on the header's user button. */
export async function headerName () {
  const el = await webdriver.wait(until.elementLocated(By.css('button.user-info span')), WAIT_MS)
  return el.getText()
}

export async function waitForHeaderName (name) {
  await webdriver.wait(async () => (await headerName().catch(() => '')) === name, WAIT_MS, `header should show "${name}"`)
}

/** Open a list view and wait until its task rows (if any) have rendered. */
export async function openList (listId, { expectRows = 0 } = {}) {
  await webdriver.get(`${runner.baseUrl()}lists/${listId}`)
  await webdriver.wait(until.elementLocated(By.css('.task-list-container, .list-empty')), WAIT_MS)
  if (expectRows) await waitForRowCount(expectRows)
}

export function rowLocator (content) {
  return By.xpath(`//li[contains(@class,'task-row')][.//span[contains(@class,'task-content') and normalize-space(text())=${xpathString(content)}]]`)
}

/**
 * Click a task row. Rows can be re-rendered by a background refresh between
 * locating and clicking, so retry on a stale element.
 */
export async function clickRow (content) {
  for (let attempt = 1; ; attempt++) {
    try {
      const row = await webdriver.wait(until.elementLocated(rowLocator(content)), WAIT_MS)
      await row.click()
      return row
    } catch (e) {
      if (!(e instanceof error.StaleElementReferenceError) || attempt >= 3) throw e
    }
  }
}

/** Run in the page: text of every element matching a selector, in one round trip. */
export async function textsOf (selector) {
  return webdriver.executeScript(
    'return [...document.querySelectorAll(arguments[0])].map((el) => el.textContent.trim())',
    selector
  )
}

/** Visible task contents in display order (ignores rows animating out). */
export async function rowContents () {
  return textsOf('li.task-row:not(.task-row-leave-active) .task-content')
}

export async function waitForRowCount (n) {
  await webdriver.wait(async () => (await rowContents()).length === n, WAIT_MS, `expected ${n} task rows`)
}

export async function waitForRowGone (content) {
  await webdriver.wait(async () => !(await rowContents()).includes(content), WAIT_MS, `"${content}" should leave the list`)
}

/** Send keys to the page (list shortcuts listen on document). */
export async function pressKeys (...keys) {
  await webdriver.actions().sendKeys(...keys).perform()
}

export async function pressShift (key) {
  await webdriver.actions().keyDown(Key.SHIFT).sendKeys(key).keyUp(Key.SHIFT).perform()
}

/**
 * The open dialog. PicoCrank Dialogs stay mounted when closed, so tests must
 * look inside dialog[open] rather than the whole page.
 */
export async function openDialog (title) {
  // normalize-space(.) not text(): the title is rendered through a slot, which
  // puts empty fragment-anchor text nodes before it in production builds.
  const locator = By.xpath(`//dialog[@open][.//*[contains(@class,'dialog-title') and normalize-space(.)=${xpathString(title)}]]`)
  return webdriver.wait(until.elementLocated(locator), WAIT_MS, `dialog "${title}" should open`)
}

export async function waitForNoOpenDialog () {
  await webdriver.wait(async () => (await webdriver.findElements(By.css('dialog[open]'))).length === 0, WAIT_MS, 'dialogs should close')
}

/** Text of the currently focused element. */
export async function activeText () {
  return (await webdriver.switchTo().activeElement()).getText()
}

export async function activeHasClass (cls) {
  const classes = (await (await webdriver.switchTo().activeElement()).getAttribute('class')) || ''
  return classes.split(/\s+/).includes(cls)
}

/** XPath string literal that copes with quotes in the value. */
function xpathString (s) {
  if (!s.includes("'")) return `'${s}'`
  if (!s.includes('"')) return `"${s}"`
  return `concat('${s.split("'").join(`', "'", '`)}')`
}
