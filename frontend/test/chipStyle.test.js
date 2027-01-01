import { test } from 'node:test';
import assert from 'node:assert/strict';
import { chipStyle, nameHue } from '../js/modules/chipStyle.js';

test('default chips only set a stable hue, so the theme decides the colours', () => {
	assert.deepEqual(chipStyle('work'), { '--chip-hue': nameHue('work') });
	assert.equal(nameHue('work'), nameHue('work'));
	for (const name of ['', 'work', 'urgent', 'ünïcode', 'a'.repeat(200)]) {
		assert.ok(nameHue(name) >= 0 && nameHue(name) < 360, name);
	}
});

test('a custom background keeps dark text, which custom CSS can override', () => {
	assert.deepEqual(chipStyle('work', { bgcolor: '#eee' }), { backgroundColor: '#eee', color: '#333' });
	assert.deepEqual(chipStyle('work', { css: ' background: #eee; color: #00f ' }), [{ color: '#333' }, 'background: #eee; color: #00f']);
});

test('custom CSS without a background keeps the default chip colours', () => {
	assert.deepEqual(chipStyle('work', { css: 'font-style: italic' }), [{ '--chip-hue': nameHue('work') }, 'font-style: italic']);
});
