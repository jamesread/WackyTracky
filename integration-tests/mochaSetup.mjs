import { Options } from 'selenium-webdriver/chrome.js'
import { Builder, Browser } from 'selenium-webdriver'
import getRunner from './runner.mjs'

export async function mochaGlobalSetup () {
  global.runner = getRunner()
  console.log('Runner: ' + global.runner.constructor.name)
  // Build once for the whole suite; each test file then starts its own server.
  await global.runner.build()

  const options = new Options()
  options.addArguments('--headless', '--window-size=1280,900')

  global.webdriver = await new Builder()
    .forBrowser(Browser.CHROME)
    .setChromeOptions(options)
    .build()
}

export async function mochaGlobalTeardown () {
  await global.webdriver?.quit()
}
