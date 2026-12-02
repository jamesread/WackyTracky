import { test } from 'node:test';
import assert from 'node:assert/strict';
import { selectionRange, selectedTasks, topLevelTasks, taskCount } from '../js/modules/visualSelection.js';

const rows = ['a', 'b', 'c', 'd', 'e'].map((id) => ({ task: { id } }));

test('selectionRange works in both directions and needs both ends', () => {
	assert.deepEqual(selectionRange(1, 3), [1, 3]);
	assert.deepEqual(selectionRange(3, 1), [1, 3]);
	assert.deepEqual(selectionRange(2, 2), [2, 2]);
	assert.equal(selectionRange(-1, 2), null);
	assert.equal(selectionRange(2, -1), null);
});

test('v then down, down selects three rows', () => {
	assert.deepEqual(selectedTasks(rows, 0, 2).map((t) => t.id), ['a', 'b', 'c']);
	assert.deepEqual(selectedTasks(rows, 4, 3).map((t) => t.id), ['d', 'e']);
	assert.deepEqual(selectedTasks(rows, -1, 3), []);
});

test('topLevelTasks drops tasks whose ancestor is selected', () => {
	const parent = { id: 'p', parentType: 'list', parentId: 'inbox' };
	const child = { id: 'c', parentType: 'task', parentId: 'p' };
	const grandchild = { id: 'g', parentType: 'task', parentId: 'c' };
	const other = { id: 'o', parentType: 'list', parentId: 'inbox' };
	const known = new Map([parent, child, grandchild, other].map((t) => [t.id, t]));

	assert.deepEqual(topLevelTasks([parent, child, other], known).map((t) => t.id), ['p', 'o']);
	// The grandchild is covered via its (unselected) parent's selected parent.
	assert.deepEqual(topLevelTasks([parent, grandchild], known).map((t) => t.id), ['p']);
	// Without the ancestor selected, subtasks stand on their own.
	assert.deepEqual(topLevelTasks([child, other], known).map((t) => t.id), ['c', 'o']);
});

test('topLevelTasks survives a parent cycle', () => {
	const a = { id: 'a', parentType: 'task', parentId: 'b' };
	const b = { id: 'b', parentType: 'task', parentId: 'a' };
	const known = new Map([[a.id, a], [b.id, b]]);
	assert.deepEqual(topLevelTasks([a], known).map((t) => t.id), ['a']);
});

test('taskCount pluralises', () => {
	assert.equal(taskCount(1), '1 task');
	assert.equal(taskCount(3), '3 tasks');
});
