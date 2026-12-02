/**
 * Helpers for vim-style visual mode (v) in the task list.
 *
 * The selection is the contiguous range of rows between the anchor (where
 * `v` was pressed) and the cursor (focused row), in either direction.
 */

/** Inclusive [lo, hi] row range, or null when either end is missing. */
export function selectionRange(anchorIndex, cursorIndex) {
	if (anchorIndex < 0 || cursorIndex < 0) return null;
	return [Math.min(anchorIndex, cursorIndex), Math.max(anchorIndex, cursorIndex)];
}

/** Tasks in the selected range of rows ({ task } objects), in display order. */
export function selectedTasks(rows, anchorIndex, cursorIndex) {
	const range = selectionRange(anchorIndex, cursorIndex);
	if (!range) return [];
	return rows.slice(range[0], range[1] + 1).map((r) => r.task);
}

/**
 * Drop tasks whose parent (or any ancestor) is also in the selection: acting
 * on the ancestor already covers its subtree, and acting on both would fail
 * once the ancestor is gone. `knownTasks` maps id -> task for walking parents.
 */
export function topLevelTasks(tasks, knownTasks) {
	const ids = new Set(tasks.map((t) => t.id));
	return tasks.filter((task) => {
		const seen = new Set([task.id]); // a parent cycle back to itself isn't an ancestor
		let parentId = task.parentType === 'task' ? task.parentId : '';
		while (parentId && !seen.has(parentId)) {
			if (ids.has(parentId)) return false;
			seen.add(parentId);
			const parent = knownTasks.get(parentId);
			parentId = parent?.parentType === 'task' ? parent.parentId : '';
		}
		return true;
	});
}

/** "1 task" / "3 tasks". */
export function taskCount(n) {
	return n === 1 ? '1 task' : `${n} tasks`;
}
