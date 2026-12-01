import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
	taskClipboard,
	setTaskClipboard,
	clearTaskClipboard,
	clipboardMode,
	pasteTarget,
} from '../js/modules/taskClipboard.js';

test('setTaskClipboard keeps id/content and ignores empty selections', () => {
	setTaskClipboard('cut', [{ id: 'a', content: 'A', extra: 1 }, null, { content: 'no id' }]);
	assert.deepEqual(taskClipboard.value, { mode: 'cut', tasks: [{ id: 'a', content: 'A' }] });
	setTaskClipboard('yank', []);
	assert.equal(taskClipboard.value, null);
});

test('clipboardMode reports the mode only for tasks on the clipboard', () => {
	setTaskClipboard('yank', [{ id: 'a' }, { id: 'b' }]);
	assert.equal(clipboardMode('b'), 'yank');
	assert.equal(clipboardMode('c'), null);
	clearTaskClipboard();
	assert.equal(clipboardMode('a'), null);
});

test('pasteTarget moves under the focused task, else to the list', () => {
	const clip = { mode: 'cut', tasks: [{ id: 'a' }, { id: 'b' }] };
	assert.deepEqual(pasteTarget(clip, 'p', 'inbox'), { targetParentTaskId: 'p' });
	assert.deepEqual(pasteTarget(clip, '', 'inbox'), { targetListId: 'inbox' });
	assert.match(pasteTarget(clip, 'b', 'inbox').error, /under itself/);
	assert.match(pasteTarget(clip, '', '').error, /open a list/);
});
