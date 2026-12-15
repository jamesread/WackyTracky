import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, existsSync } from 'node:fs';

const publicDir = new URL('../public/', import.meta.url);
const manifest = JSON.parse(readFileSync(new URL('wt.webmanifest', publicDir), 'utf8'));

function pngSize(path) {
	const data = readFileSync(new URL(path.replace(/^\//, ''), publicDir));
	return `${data.readUInt32BE(16)}x${data.readUInt32BE(20)}`;
}

test('manifest offers the SVG icon first', () => {
	assert.deepEqual(manifest.icons[0], { src: '/icons/icon.svg', sizes: 'any', type: 'image/svg+xml', purpose: 'any' });
});

// The logo fills its canvas, so "maskable" made Android crop it into the launcher shape.
test('no icon is declared maskable', () => {
	for (const icon of manifest.icons) {
		assert.equal(icon.purpose, 'any', icon.src);
	}
});

test('manifest has the 192px and 512px PNG icons browsers need to install the app', () => {
	const sizes = manifest.icons.filter((icon) => icon.type === 'image/png').map((icon) => icon.sizes);
	assert.ok(sizes.includes('192x192'));
	assert.ok(sizes.includes('512x512'));
});

test('every manifest icon exists, and each PNG is its declared size', () => {
	for (const icon of manifest.icons) {
		assert.ok(existsSync(new URL(icon.src.replace(/^\//, ''), publicDir)), icon.src);
		if (icon.type === 'image/png') {
			assert.equal(pngSize(icon.src), icon.sizes, icon.src);
		}
	}
});
