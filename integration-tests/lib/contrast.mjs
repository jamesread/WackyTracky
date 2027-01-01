/* global document, getComputedStyle, Node */

/** Runs in the page: visible text in the open dialog (or page) below WCAG AA. */
function findLowContrast (ignore) {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 1
  const ctx = canvas.getContext('2d', { willReadFrequently: true })
  // Painting a pixel resolves any CSS colour syntax to RGBA.
  const rgba = (color) => {
    ctx.clearRect(0, 0, 1, 1)
    ctx.fillStyle = color
    ctx.fillRect(0, 0, 1, 1)
    const [r, g, b, a] = ctx.getImageData(0, 0, 1, 1).data
    return [r, g, b, a / 255]
  }
  const over = (top, under) => [0, 1, 2].map((i) => top[i] * top[3] + under[i] * (1 - top[3]))
  const luminance = (rgb) => {
    const [r, g, b] = rgb.map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
    return 0.2126 * r + 0.7152 * g + 0.0722 * b
  }
  const backgroundOf = (el) => {
    const layers = []
    for (let e = el; e; e = e.parentElement) {
      layers.push(rgba(getComputedStyle(e).backgroundColor))
      if (layers.at(-1)[3] === 1) break
    }
    return layers.reverse().reduce((under, layer) => over(layer, under), [255, 255, 255])
  }
  const hasText = (el) => el.matches('input:not([type=range], [type=checkbox], [type=radio]), textarea, select') ||
    [...el.childNodes].some((n) => n.nodeType === Node.TEXT_NODE && n.textContent.trim())

  const root = [...document.querySelectorAll('dialog[open]')].pop() ?? document.body
  return [...root.querySelectorAll('*')]
    .filter((el) => hasText(el) && el.checkVisibility({ opacityProperty: true, visibilityProperty: true }) && !(ignore && el.closest(ignore)))
    .map((el) => {
      const bg = backgroundOf(el)
      const [lo, hi] = [luminance(over(rgba(getComputedStyle(el).color), bg)), luminance(bg)].sort((a, b) => a - b)
      return { el, ratio: (hi + 0.05) / (lo + 0.05) }
    })
    .filter(({ ratio }) => ratio < 4.5)
    .map(({ el, ratio }) => `${ratio.toFixed(2)} ${el.tagName.toLowerCase()}.${el.className} "${el.textContent.trim().slice(0, 40)}"`)
}

export async function lowContrastText ({ ignore = '' } = {}) {
  return webdriver.executeScript(findLowContrast, ignore)
}
