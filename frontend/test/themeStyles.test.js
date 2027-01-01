import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';

const read = (path) => readFileSync(new URL(`../${path}`, import.meta.url), 'utf8');

// The splash styles stay in the page after the app mounts. Unlayered, they beat
// femtocrank's layered body colours and make dark mode unreadable.
test('splash page colours are in a layer, so the theme overrides them', () => {
	const style = read('index.html').match(/<style>([\s\S]*?)<\/style>/)[1];
	const layer = style.match(/@layer boot \{[\s\S]*?\n\t\t\}/)?.[0] ?? '';
	assert.match(layer, /html, body \{/);
	assert.doesNotMatch(style.replace(layer, ''), /^\s*(html|body)\b/m);
});

test('component styles use femtocrank tokens, not fixed colours', () => {
	const files = readdirSync(new URL('../resources/vue', import.meta.url), { recursive: true }).filter((f) => f.endsWith('.vue'));
	for (const file of files) {
		const styles = [...read(`resources/vue/${file}`).matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]).join('\n');
		assert.doesNotMatch(styles, /#[0-9a-f]{3,8}\b|rgba?\(/i, `${file} has a fixed colour`);
		assert.doesNotMatch(styles, /--(pico|femtocrank)-/, `${file} uses a variable neither library defines`);
	}
});
