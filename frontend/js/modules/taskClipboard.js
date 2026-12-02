import { ref } from 'vue';

/**
 * Task clipboard for the vim-style yank (yy) / cut (xx) / paste (p) keys.
 *
 * Module-scoped rather than per-ListView so a cut survives switching list
 * (ListView remounts on every route change): cut in one list, open another,
 * paste there. Also kept in sessionStorage (this tab only) so it survives a
 * page reload, like a vim register.
 *
 * Shape: { mode: 'yank' | 'cut', tasks: [{ id, content }] } or null.
 */
const STORAGE_KEY = 'wackytracky.taskClipboard';

function readStored() {
	try {
		const raw = globalThis.sessionStorage?.getItem(STORAGE_KEY);
		const clip = raw ? JSON.parse(raw) : null;
		return clip && Array.isArray(clip.tasks) && clip.tasks.length ? clip : null;
	} catch {
		return null;
	}
}

function store(clip) {
	try {
		if (clip) globalThis.sessionStorage?.setItem(STORAGE_KEY, JSON.stringify(clip));
		else globalThis.sessionStorage?.removeItem(STORAGE_KEY);
	} catch {
		// Storage blocked or full: the in-memory clipboard still works.
	}
}

export const taskClipboard = ref(readStored());

export function setTaskClipboard(mode, tasks) {
	const list = (tasks || []).filter((t) => t?.id).map((t) => ({ id: t.id, content: t.content || '' }));
	taskClipboard.value = list.length ? { mode, tasks: list } : null;
	store(taskClipboard.value);
}

export function clearTaskClipboard() {
	taskClipboard.value = null;
	store(null);
}

export function clipboardMode(taskId) {
	const clip = taskClipboard.value;
	if (!clip || !clip.tasks.some((t) => t.id === taskId)) return null;
	return clip.mode;
}

/**
 * Where pasting should put cut tasks, given the focused row's task (or null)
 * and the current list id. Returns a MoveTask target, or an error message.
 */
export function pasteTarget(clip, focusedTaskId, listId) {
	if (focusedTaskId) {
		if (clip.tasks.some((t) => t.id === focusedTaskId)) {
			return { error: 'Cannot paste a cut task under itself' };
		}
		return { targetParentTaskId: focusedTaskId };
	}
	if (listId) return { targetListId: listId };
	return { error: 'Select a task or open a list to paste into' };
}
