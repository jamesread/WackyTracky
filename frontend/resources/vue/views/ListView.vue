<template>
	<Section :title="sectionTitle" :padding="!zenMode">
		<template #toolbar>
			<button v-if="listId && !searchQuery && isOnline" type="button" class="list-options-btn list-options-btn-icon" aria-label="List options" @click="openListOptions">
				<HugeiconsIcon :icon="MoreVerticalIcon" width="1.1em" height="1.1em" />
			</button>
		</template>
		<div v-if="searchQuery" class="search-heading">
			<p v-if="isOnline">Search results for "{{ searchQuery }}"</p>
			<p v-else class="search-offline-msg">Search unavailable offline. Switch to Inbox to view and edit tasks.</p>
		</div>
		<div v-if="loading" class="list-loading" aria-live="polite">
			<span class="list-loading-spinner" aria-hidden="true"></span>
			<p>Loading…</p>
		</div>
		<div v-else-if="searchError" class="list-search-error" role="alert">
			<p class="list-search-error-title">Search failed. Please try again.</p>
			<p class="list-search-error-reason">{{ searchError }}</p>
		</div>
		<div v-else-if="!items.length" class="list-empty">
			<p>{{ emptyStateMessage }}</p>
		</div>
		<div v-else class="task-list-container">
			<NotificationBlock v-if="visualAnchorId" class="visual-mode-bar" type="info" label="VISUAL" aria-live="polite">
				{{ taskCount(visualSelection.length) }} selected
				<span class="subtle visual-mode-keys">
					<kbd>d</kbd> done · <kbd>x</kbd> cut · <kbd>y</kbd> yank · <kbd>Shift</kbd>+<kbd>M</kbd> move · <kbd>Esc</kbd> cancel
				</span>
			</NotificationBlock>
			<TransitionGroup
				tag="ul"
				name="task-row"
				class="task-list"
				@before-leave="onRowBeforeLeave"
			>
				<li
					v-for="(row, index) in items"
					:key="row.task.id"
					class="task-row"
					:class="{ 'task-row-editing': currentEditingId === row.task.id, 'task-row-focused': !currentEditingId && focusedIndex === index, 'task-row-subtask': displayMode === 'hierarchy' && row.depth > 0, 'task-row-project': displayMode === 'hierarchy' && row.task.countSubitems > 0, 'task-row-selected': visualSelectedIds.has(row.task.id), 'task-row-yanked': clipboardMode(row.task.id) === 'yank', 'task-row-cut': clipboardMode(row.task.id) === 'cut', 'task-row-waiting': isFutureWait(row.task), 'task-row-offline-only': isOfflineTask(row.task) }"
					:style="displayMode === 'hierarchy' && row.depth > 0 ? { marginLeft: row.depth * 2.25 + 'rem' } : {}"
					@dblclick="currentEditingId !== row.task.id && injectedStartEdit(row.task)"
					@contextmenu.prevent="onTaskContextMenu(row.task)"
					@touchstart.passive="onRowTouchStart(row, index, $event)"
					@touchmove="onRowTouchMove"
					@touchend="onRowTouchEnd"
					@touchcancel="onRowTouchEnd"
					@click="onRowClick(row, index)"
				>
					<template v-if="currentEditingId === row.task.id">
						<div class="task-inline-edit-row">
							<input
								ref="inlineEditInputRef"
								type="text"
								class="task-inline-input"
								:value="currentEditingDraft"
								@input="setEditingDraft($event.target.value)"
								@keydown.enter.prevent="onInlineEditEnter()"
								@keydown.escape.prevent="injectedCancelEdit()"
								@click.stop
							/>
							<button type="button" class="task-inline-save-btn" title="Save (Enter)" @click.stop="onInlineEditSave">Save</button>
							<button type="button" class="task-inline-cancel-btn" title="Cancel (Escape)" @click.stop="injectedCancelEdit()">Cancel</button>
						</div>
					</template>
					<template v-else>
						<span v-if="displayMode === 'hierarchy' && row.task.countSubitems > 0" class="task-project-indicator" :title="collapsedParentIds.includes(row.task.id) ? 'Expand subtasks' : 'Collapse subtasks'" @click.stop="toggleCollapse(row.task.id)">
							<HugeiconsIcon :icon="collapsedParentIds.includes(row.task.id) ? Folder01Icon : FolderOpenIcon" width="1.1em" height="1.1em" />
						</span>
						<span v-else-if="row.isNextAction" class="task-next-action-indicator" title="Next action for project">
							<HugeiconsIcon :icon="PlayIcon" width="1.1em" height="1.1em" />
						</span>
						<span v-else-if="isFutureWait(row.task)" class="task-wait-indicator" :title="'Waiting until ' + formatDateDisplay(row.task.waitUntil)">
							<HugeiconsIcon :icon="ClockIcon" width="1.1em" height="1.1em" />
						</span>
						<span class="task-content" :class="{ 'task-content-waiting': isFutureWait(row.task) }">{{ row.task.content }}</span>
						<span v-if="isOfflineTask(row.task)" class="task-offline-badge" title="Saved locally, will sync when online">offline only</span>
						<span v-if="(row.task.priority || row.task.tags?.length || row.task.contexts?.length || row.task.dueDate)" class="task-meta">
							<span v-if="row.task.priority" class="task-priority" :title="'Priority ' + row.task.priority">{{ row.task.priority }}</span>
							<span v-for="tag in (row.task.tags || [])" :key="'tag-' + tag" class="tag task-meta-clickable" :style="tagStyle(tag)" title="Search for #{{ tag }}" @click.stop="setSearchQuery('#' + tag)">#{{ tag }}</span>
							<span v-for="ctx in (row.task.contexts || [])" :key="'ctx-' + ctx" class="context task-meta-clickable" :style="contextStyle(ctx)" title="Search for @{{ ctx }}" @click.stop="setSearchQuery('@' + ctx)">@{{ ctx }}</span>
							<span v-if="row.task.dueDate" class="task-due task-meta-clickable" :class="{ 'task-due-overdue': isOverdue(row.task) }" :title="'Due ' + formatDateDisplay(row.task.dueDate)">
								<HugeiconsIcon :icon="Calendar03Icon" width="1em" height="1em" />
								due {{ formatDateDisplay(row.task.dueDate) }}
							</span>
						</span>
					</template>
				</li>
			</TransitionGroup>
		</div>
		<div v-if="listId && !searchQuery && (hiddenTagNames.length > 0 || hiddenContextNames.length > 0)" class="list-hidden-footer" role="status" aria-live="polite">
			<span class="list-hidden-label">Hidden by hide-at-times:</span>
			<span class="task-meta">
				<span v-for="tag in hiddenTagNames" :key="'ht-' + tag" class="tag task-meta-clickable" :style="tagStyle(tag)" :title="'Search for #' + tag" @click.stop="setSearchQuery('#' + tag)">#{{ tag }}</span>
				<span v-for="ctx in hiddenContextNames" :key="'hc-' + ctx" class="context task-meta-clickable" :style="contextStyle(ctx)" :title="'Search for @' + ctx" @click.stop="setSearchQuery('@' + ctx)">@{{ ctx }}</span>
			</span>
		</div>
		<Dialog
			ref="taskDetailsDialogRef"
			:open="!!taskDetailsTask"
			title="Task details"
			@update:open="(v) => { if (!v) closeTaskDetails(); }"
		>
			<template v-if="taskDetailsTask">
				<div class="dialog-stack">
					<p class="task-details-content">{{ taskDetailsTask.content }}</p>
					<div class="task-details-due" v-if="taskDetailsTask.dueDate">
						<label>Due date</label>
						<span class="task-details-due-value">{{ formatDateDisplay(taskDetailsTask.dueDate) }}</span>
						<button v-if="isOnline" type="button" class="list-options-btn" @click="openDueDialogFromDetails">Change</button>
					</div>
					<div class="task-details-due" v-else>
						<label>Due date</label>
						<button v-if="isOnline" type="button" class="list-options-btn" @click="openDueDialogFromDetails">Set due date</button>
					</div>
					<div v-if="isOnline" class="task-details-priority">
						<label for="task-details-priority-slider">Priority: {{ prioritySliderLabel }}</label>
						<input
							id="task-details-priority-slider"
							v-model.number="prioritySliderValue"
							type="range"
							min="0"
							max="26"
							class="task-details-priority-slider"
						/>
					</div>
					<div v-if="isOnline" class="task-details-notes">
						<label for="task-details-notes-input">Notes</label>
						<p v-if="taskNotesLoadError" class="task-details-notes-error" role="alert">Could not load notes.</p>
						<textarea id="task-details-notes-input" v-model="notesDraft" class="task-details-notes-textarea" rows="6" placeholder="Notes…"></textarea>
					</div>
					<div v-if="isOnline && allLists.length > 1" class="task-details-move">
						<label for="task-details-move-select">Move to list</label>
						<select id="task-details-move-select" v-model="moveTargetListId" class="task-details-move-select">
							<option v-for="list in allLists" :key="list.id" :value="list.id">{{ list.title }}</option>
						</select>
						<button type="button" class="list-options-btn" :disabled="moveTargetListId === currentTaskListId(taskDetailsTask)" @click="moveTaskToSelectedList">
							Move
						</button>
					</div>
				</div>
			</template>
			<template v-if="isOnline" #actions>
				<button type="button" class="task-details-done-btn good" title="Mark task done" @click="openDoneConfirmFromDetails">
					Mark done
					<HugeiconsIcon :icon="CheckmarkBadge01Icon" width="1.25em" height="1.25em" />
				</button>
			</template>
		</Dialog>
		<Dialog :open="!!taskForWait" title="Wait until" size="small" @update:open="(v) => { if (!v) closeWaitDialog(); }">
			<div v-if="taskForWait" class="dialog-stack">
				<p class="task-details-content">{{ taskForWait.content }}</p>
				<div class="wait-dialog-shortcuts">
					<button type="button" class="neutral small" @click="setWaitRelativeDays(1)">+1 day</button>
					<button type="button" class="neutral small" @click="setWaitRelativeDays(2)">+2 days</button>
					<button type="button" class="neutral small" @click="setWaitRelativeDays(3)">+3 days</button>
				</div>
				<FormLayout @submit.prevent="saveWaitAndClose">
					<FormField label="Date and time" for="wait-datetime-input">
						<input id="wait-datetime-input" v-model="waitDateTimeDraft" type="datetime-local" />
					</FormField>
					<template #actions>
						<button type="button" class="neutral" @click="closeWaitDialog">Cancel</button>
						<button type="button" class="neutral" @click="clearWaitAndClose">Clear wait</button>
						<button type="submit" class="good">Save</button>
					</template>
				</FormLayout>
			</div>
		</Dialog>
		<Dialog :open="!!taskForDue" title="Due date" size="small" @update:open="(v) => { if (!v) closeDueDialog(); }">
			<div v-if="taskForDue" class="dialog-stack">
				<p class="task-details-content">{{ taskForDue.content }}</p>
				<div class="wait-dialog-shortcuts">
					<button type="button" class="neutral small" @click="setDueRelativeDays(1)">+1 day</button>
					<button type="button" class="neutral small" @click="setDueRelativeDays(2)">+2 days</button>
					<button type="button" class="neutral small" @click="setDueRelativeDays(7)">+7 days</button>
				</div>
				<FormLayout @submit.prevent="saveDueAndClose">
					<FormField label="Date" for="due-date-input">
						<input id="due-date-input" v-model="dueDateDraft" type="date" />
					</FormField>
					<template #actions>
						<button type="button" class="neutral" @click="closeDueDialog">Cancel</button>
						<button type="button" class="neutral" @click="clearDueAndClose">Clear due</button>
						<button type="submit" class="good">Save</button>
					</template>
				</FormLayout>
			</div>
		</Dialog>
		<Dialog :open="!!tasksForMove" title="Move to list" size="small" @update:open="(v) => { if (!v) closeMovePicker(); }">
			<template v-if="tasksForMove">
				<div class="dialog-stack">
					<p class="task-details-content">{{ tasksSummary(tasksForMove) }}</p>
					<input
						ref="movePickerInputRef"
						v-model="movePickerFilter"
						type="text"
						class="move-picker-filter"
						placeholder="Filter lists…"
						aria-label="Filter lists"
						@keydown.down.prevent="focusMoveOption(0)"
						@keydown.enter.prevent="confirmMovePicker()"
					/>
					<ul class="noListStyle move-picker-options" aria-label="Lists">
						<li v-for="(list, i) in movePickerOptions" :key="list.id">
							<button
								:ref="(el) => { moveOptionRefs[i] = el; }"
								type="button"
								class="neutral move-picker-option"
								@click="confirmMovePicker(list)"
								@keydown.down.prevent="focusMoveOption(i + 1)"
								@keydown.up.prevent="focusMoveOption(i - 1)"
							>{{ list.title }}</button>
						</li>
						<li v-if="movePickerOptions.length === 0" class="subtle move-picker-empty">No other lists match</li>
					</ul>
					<p class="subtle move-picker-hint">
						<kbd>Tab</kbd> or <kbd>↑</kbd> <kbd>↓</kbd> to choose a list, <kbd>Enter</kbd> to move.
						<kbd>Enter</kbd> in the filter moves to the first match.
					</p>
				</div>
			</template>
		</Dialog>
		<Dialog :open="!!pendingDoneTasks" :title="doneConfirmTitle" size="small" @update:open="(v) => { if (!v) pendingDoneTasks = null; }">
			<p class="confirm-message">{{ doneConfirmMessage }}</p>
			<template #actions>
				<button type="button" class="neutral" @click="pendingDoneTasks = null">Cancel</button>
				<button ref="doneConfirmBtnRef" type="button" class="task-details-done-btn good" @click="confirmDone">
					Done
					<HugeiconsIcon :icon="CheckmarkBadge01Icon" width="1.25em" height="1.25em" />
				</button>
			</template>
		</Dialog>
		<Dialog v-model:open="listOptionsOpen" title="List options" size="small">
			<FormLayout @submit.prevent="renameList">
				<FormField label="Rename list" for="list-rename-input">
					<input id="list-rename-input" v-model="listRenameTitle" type="text" />
				</FormField>
				<template #actions>
					<button type="submit" class="neutral">Rename</button>
				</template>
			</FormLayout>
			<div class="list-options-delete">
				<button type="button" class="bad" @click="confirmDeleteList">Delete list</button>
				<p v-if="deleteListConfirm" class="list-options-delete-confirm">
					Tasks will be moved to Inbox.
					<button type="button" class="bad small" @click="deleteList">Confirm delete</button>
					<button type="button" class="neutral small" @click="deleteListConfirm = false">Cancel</button>
				</p>
			</div>
		</Dialog>
	</Section>
</template>

<script setup>
	import { onMounted, onUnmounted, watch, computed, inject, nextTick } from 'vue';
	import { ref } from 'vue';
	import { useRouter } from 'vue-router';
	import { HugeiconsIcon } from '@hugeicons/vue';
	import { Folder01Icon, FolderOpenIcon, CheckmarkBadge01Icon, PlayIcon, ClockIcon, Calendar03Icon, MoreVerticalIcon } from '@hugeicons/core-free-icons';
	import Section from 'picocrank/vue/components/Section.vue';
	import FormField from 'picocrank/vue/components/FormField.vue';
	import FormLayout from 'picocrank/vue/components/FormLayout.vue';
	import Dialog from 'picocrank/vue/components/Dialog.vue';
	import NotificationBlock from 'picocrank/vue/components/NotificationBlock.vue';
	import { useSettings } from '../composables/useSettings.js';
	import { getCachedList, getOfflineTasks, getOfflineEdits, INBOX_LIST_ID } from '../../../js/modules/offlineStorage.js';
	import { describeApiError } from '../../../js/modules/apiError.js';
	import { taskClipboard, setTaskClipboard, clearTaskClipboard, clipboardMode, pasteTarget } from '../../../js/modules/taskClipboard.js';
	import { selectedTasks, topLevelTasks, taskCount } from '../../../js/modules/visualSelection.js';

	const router = useRouter();
	const { formatDateDisplay, zenMode } = useSettings();
	const items = ref([]);
	const allItems = ref([]);
	const hiddenTagNames = ref([]);
	const hiddenContextNames = ref([]);
	const loading = ref(false);
	const searchError = ref(null);
	const collapsedParentIds = ref([]);
	// Tasks awaiting the "Mark done?" confirmation (one, or a visual-mode selection).
	const pendingDoneTasks = ref(null);
	const doneConfirmBtnRef = ref(null);
	const taskDetailsDialogRef = ref(null);
	const taskDetailsTask = ref(null);
	const notesDraft = ref('');
	const taskNotesLoadError = ref(false);
	const priorityDraft = ref('');
	const taskForWait = ref(null);
	// Slider 0 = none, 1–26 = A–Z
	const prioritySliderValue = ref(0);
	const prioritySliderLabel = computed(() => {
		const v = prioritySliderValue.value;
		if (v <= 0 || v > 26) return 'None';
		return String.fromCharCode(64 + v);
	});
	const waitDateTimeDraft = ref('');
	const taskForDue = ref(null);
	const dueDateDraft = ref('');
	const listOptionsOpen = ref(false);
	const listRenameTitle = ref('');
	const listTitle = ref('');
	const deleteListConfirm = ref(false);
	const allLists = inject('lists', ref([]));
	const listsChangedTrigger = inject('listsChangedTrigger', ref(0));
	const moveTargetListId = ref('');
	// Shift+M quick move picker
	const tasksForMove = ref(null);
	const movePickerFilter = ref('');
	const movePickerInputRef = ref(null);
	const moveOptionRefs = [];
	let movePickerSubmitting = false;
	const inlineEditInputRef = ref(null);
	const injectedStartEdit = inject('startEdit', () => {});
	const editingTaskId = inject('editingTaskId', ref(null));
	const editingDraft = inject('editingDraft', ref(''));
	const injectedCancelEdit = inject('cancelEdit', () => {});
	const injectedSubmitEdit = inject('submitEdit', () => {});
	const refreshTrigger = inject('refreshTrigger', ref(0));
	const focusFirstListItemTrigger = inject('focusFirstListItemTrigger', ref(0));
	const setSearchQuery = inject('setSearchQuery', () => {});
	const displayMode = inject('displayMode', ref('hierarchy'));
	const focusAddTaskInput = inject('focusAddTaskInput', () => {});
	const showToast = inject('showToast', () => {});
	const taskPropertyProperties = inject('taskPropertyProperties', ref({ tagProperties: {}, contextProperties: {} }));
	const isOnline = inject('isOnline', ref(true));
	const cacheInbox = inject('cacheInbox', () => {});

	const currentListTitle = inject('currentListTitle');
	if (currentListTitle) {
		watch(listTitle, (v) => { currentListTitle.value = (v ?? '').trim(); }, { immediate: true });
		onUnmounted(() => { currentListTitle.value = ''; });
	}

	const selectedTaskForSubtask = inject('selectedTaskForSubtask');

	const focusedIndex = ref(0);
	// Visual mode (v): selection runs from the anchor row to the focused row.
	const visualAnchorId = ref(null);
	const visualAnchorIndex = computed(() => (visualAnchorId.value ? items.value.findIndex((r) => r.task.id === visualAnchorId.value) : -1));
	const visualSelection = computed(() => selectedTasks(items.value, visualAnchorIndex.value, focusedIndex.value));
	const visualSelectedIds = computed(() => new Set(visualSelection.value.map((t) => t.id)));
	const ddLastKey = ref(null);
	const ddLastTime = ref(0);
	const DD_TIMEOUT_MS = 500;

	const sectionTitle = computed(() => {
		if (props.searchQuery) return 'Search results';
		return listTitle.value || 'Tasks';
	});
	const emptyStateMessage = computed(() => {
		if (props.searchQuery) return 'No matching tasks.';
		const filtering = (displayMode.value === 'onlyNextAction' || displayMode.value === 'onlyWaiting') && allItems.value.length > 0;
		if (filtering) return `${allItems.value.length} items filtered`;
		return 'This list is empty.';
	});
	const currentEditingId = computed(() => editingTaskId?.value ?? null);
	const currentEditingDraft = computed(() => editingDraft?.value ?? '');
	function setEditingDraft(v) {
		if (editingDraft) editingDraft.value = v;
	}
	function onInlineEditSave() {
		const content = (currentEditingDraft.value ?? '').trim();
		if (!content) {
			showToast('Task content cannot be empty', 'error');
			return;
		}
		injectedSubmitEdit();
	}
	function onInlineEditEnter() {
		onInlineEditSave();
	}

	const props = defineProps({
		listId: {
			type: String,
			default: null,
		},
		searchQuery: {
			type: String,
			default: '',
		},
	});

	function defaultPastelStyle(name) {
		let h = 0;
		const s = String(name || '');
		for (let i = 0; i < s.length; i++) {
			h = ((h << 5) - h) + s.charCodeAt(i);
			h |= 0;
		}
		const hue = ((h % 360) + 360) % 360;
		return {
			backgroundColor: `hsl(${hue}, 65%, 88%)`,
			color: `hsl(${hue}, 45%, 35%)`,
		};
	}

	function tagStyle(name) {
		const props = taskPropertyProperties?.value?.tagProperties?.[name]?.props;
		if (!props) return defaultPastelStyle(name);
		const css = props.css?.trim();
		if (css) return css;
		const bg = props.bgcolor;
		if (bg) return { backgroundColor: bg, color: '#333' };
		return defaultPastelStyle(name);
	}

	function contextStyle(name) {
		const props = taskPropertyProperties?.value?.contextProperties?.[name]?.props;
		if (!props) return defaultPastelStyle(name);
		const css = props.css?.trim();
		if (css) return css;
		const bg = props.bgcolor;
		if (bg) return { backgroundColor: bg, color: '#333' };
		return defaultPastelStyle(name);
	}

	function isFutureWait(task) {
		if (!task?.waitUntil) return false;
		const t = new Date(task.waitUntil);
		return !isNaN(t.getTime()) && t > new Date();
	}

	function isOfflineTask(task) {
		return task?.id?.startsWith?.('offline-') ?? false;
	}

	function getFilteredByCollapsed() {
		const full = allItems.value;
		const collapsed = collapsedParentIds.value;
		if (full.length === 0) return [];
		const idToTask = new Map();
		for (const row of full) {
			idToTask.set(row.task.id, row.task);
		}
		return full.filter((row) => {
			let id = row.task.parentId;
			while (id) {
				if (collapsed.includes(id)) return false;
				const parent = idToTask.get(id);
				id = parent?.parentId ?? '';
			}
			return true;
		});
	}

	function getOnlyNextActionList() {
		const full = allItems.value.filter((row) => !isFutureWait(row.task));
		if (full.length === 0) return [];
		const idToRow = new Map();
		for (const row of full) {
			idToRow.set(row.task.id, row);
		}
		function findFirstAction(taskId) {
			const row = idToRow.get(taskId);
			if (!row) return null;
			if (row.task.countSubitems === 0) return row.task;
			const children = full.filter((r) => r.task.parentId === taskId);
			if (children.length === 0) return null;
			const firstChild = children[0];
			return findFirstAction(firstChild.task.id);
		}
		const result = [];
		const roots = full.filter((r) => r.depth === 0);
		for (const rootRow of roots) {
			if (rootRow.task.countSubitems === 0) {
				result.push({ task: rootRow.task, depth: 0, isNextAction: false });
			} else {
				const firstAction = findFirstAction(rootRow.task.id);
				if (firstAction) {
					result.push({ task: firstAction, depth: 0, isNextAction: true });
				}
			}
		}
		return result;
	}

	function getOnlyWaitingList() {
		return allItems.value
			.filter((row) => isFutureWait(row.task))
			.map((row) => ({ ...row, depth: 0 }));
	}

	function updateItems() {
		if (props.searchQuery) return;
		if (!allItems.value.length) {
			items.value = [];
			return;
		}
		if (displayMode.value === 'onlyNextAction') {
			items.value = getOnlyNextActionList();
		} else if (displayMode.value === 'onlyWaiting') {
			items.value = getOnlyWaitingList();
		} else {
			items.value = getFilteredByCollapsed();
		}
	}

	async function loadListTasks() {
		if (!props.listId) return;
		if (!isOnline.value) {
			loadListTasksFromCache();
			return;
		}
		if (!window.client) return;
		try {
			const ret = await window.client.listTasks({
				parentType: 'list',
				parentId: props.listId,
			});
			const tasks = ret.tasks || [];
			const tree = ret.tree || {};
			hiddenTagNames.value = ret.hiddenTagNames || [];
			hiddenContextNames.value = ret.hiddenContextNames || [];
			cacheInbox(props.listId, listTitle.value || 'Inbox', {
					tasks,
					tree,
					hiddenTagNames: ret.hiddenTagNames || [],
					hiddenContextNames: ret.hiddenContextNames || [],
			});
			const idToTask = new Map(tasks.map((t) => [t.id, t]));
			const flat = [];
			function walk(parentId, depth) {
				const childIds = tree[parentId]?.ids ?? [];
				for (const childId of childIds) {
					const task = idToTask.get(childId);
					if (task) {
						flat.push({ task, depth });
						walk(childId, depth + 1);
					}
				}
			}
			walk(props.listId, 0);
			allItems.value = flat;
			updateItems();
		} catch {
			loadListTasksFromCache();
		}
	}

	function loadListTasksFromCache() {
		const cached = getCachedList(props.listId);
		const edits = getOfflineEdits();
		const offlineTasks = getOfflineTasks();
		if (!cached) {
			allItems.value = [];
			hiddenTagNames.value = [];
			hiddenContextNames.value = [];
			listTitle.value = listTitle.value || 'Inbox';
			updateItems();
			return;
		}
		listTitle.value = cached.listTitle || 'Inbox';
		hiddenTagNames.value = cached.hiddenTagNames || [];
		hiddenContextNames.value = cached.hiddenContextNames || [];
		const idToTask = new Map((cached.tasks || []).map((t) => [t.id, { ...t }]));
		for (const ot of offlineTasks) {
			const isRootInList = ot.parentType === 'list' && (ot.parentId === props.listId || ot.parentId === INBOX_LIST_ID);
			const isSubtask = ot.parentType === 'task' && ot.parentId;
			if (isRootInList || isSubtask) {
				const task = {
					id: ot.id,
					content: ot.content,
					parentId: ot.parentId || props.listId,
					parentType: ot.parentType || 'list',
					countSubitems: 0,
					tags: ot.tags || [],
					contexts: ot.contexts || [],
					waitUntil: '',
					priority: '',
					dueDate: '',
				};
				idToTask.set(ot.id, task);
			}
		}
		for (const [taskId, { content }] of Object.entries(edits)) {
			const t = idToTask.get(taskId);
			if (t) t.content = content;
		}
		const tree = { ...(cached.tree || {}) };
		const rootIds = [...(tree[props.listId]?.ids ?? [])];
		for (const ot of offlineTasks) {
			if (ot.parentType === 'list' && (ot.parentId === props.listId || ot.parentId === INBOX_LIST_ID)) {
				rootIds.push(ot.id);
			} else if (ot.parentType === 'task' && ot.parentId) {
				const parentIds = tree[ot.parentId]?.ids ?? [];
				parentIds.push(ot.id);
				tree[ot.parentId] = { ids: parentIds };
			}
		}
		tree[props.listId] = { ids: [...new Set(rootIds)] };
		const flat = [];
		function walk(parentId, depth) {
			const childIds = tree[parentId]?.ids ?? [];
			for (const childId of childIds) {
				const task = idToTask.get(childId);
				if (task) {
					flat.push({ task, depth });
					walk(childId, depth + 1);
				}
			}
		}
		walk(props.listId, 0);
		allItems.value = flat;
		updateItems();
	}

	function toggleCollapse(taskId) {
		const c = collapsedParentIds.value;
		if (c.includes(taskId)) {
			collapsedParentIds.value = c.filter((x) => x !== taskId);
		} else {
			collapsedParentIds.value = [...c, taskId];
		}
		updateItems();
	}

	const LONG_PRESS_MS = 500;
	const LONG_PRESS_MOVE_TOLERANCE_PX = 10;
	let longPressTimer = null;
	let longPressStart = null;
	let longPressSuppressedClick = false;

	function isTouchLikeDevice() {
		return window.matchMedia('(pointer: coarse)').matches || 'ontouchstart' in window;
	}

	function clearLongPressTimer() {
		if (longPressTimer) {
			clearTimeout(longPressTimer);
			longPressTimer = null;
		}
	}

	function onRowTouchStart(row, index, e) {
		if (!isTouchLikeDevice() || currentEditingId.value) return;
		clearLongPressTimer();
		longPressSuppressedClick = false;
		const touch = e.changedTouches[0];
		if (!touch) return;
		longPressStart = { x: touch.clientX, y: touch.clientY };
		longPressTimer = setTimeout(() => {
			longPressTimer = null;
			longPressStart = null;
			longPressSuppressedClick = true;
			focusedIndex.value = index;
			onTaskContextMenu(row.task);
		}, LONG_PRESS_MS);
	}

	function onRowTouchMove(e) {
		if (!longPressStart) return;
		const touch = e.changedTouches[0];
		if (!touch) return;
		const dx = Math.abs(touch.clientX - longPressStart.x);
		const dy = Math.abs(touch.clientY - longPressStart.y);
		if (dx > LONG_PRESS_MOVE_TOLERANCE_PX || dy > LONG_PRESS_MOVE_TOLERANCE_PX) {
			clearLongPressTimer();
			longPressStart = null;
		}
	}

	function onRowTouchEnd() {
		clearLongPressTimer();
		longPressStart = null;
	}

	function onRowClick(row, index) {
		if (longPressSuppressedClick) {
			longPressSuppressedClick = false;
			return;
		}
		if (isTouchLikeDevice() && focusedIndex.value === index) {
			focusedIndex.value = -1;
			return;
		}
		if (row.task.countSubitems > 0) {
			toggleCollapse(row.task.id);
		}
		focusedIndex.value = index;
	}

	async function loadSearchResults() {
		const q = (props.searchQuery || '').trim();
		searchError.value = null;
		if (!q || !window.client) {
			items.value = [];
			return;
		}
		try {
			const res = await window.client.searchTasks({ query: q });
			items.value = (res.tasks || []).map((t) => ({ task: t, depth: 0 }));
		} catch (e) {
			const message = describeApiError(e, 'Search failed');
			searchError.value = message;
			items.value = [];
			showToast(message, 'error');
		}
	}

	// Spinner only for the first load of a list/search; refreshes after
	// add/edit/delete update rows in place so TransitionGroup can animate them.
	let hasLoadedOnce = false;
	let loadSeq = 0;
	async function load({ silent = false } = {}) {
		const seq = ++loadSeq;
		const showSpinner = !(silent && hasLoadedOnce);
		if (showSpinner) loading.value = true;
		if (!props.searchQuery?.trim()) {
			searchError.value = null;
		}
		try {
			if (props.searchQuery?.trim()) {
				await loadSearchResults();
			} else if (props.listId) {
				await loadListTasks();
			} else {
				items.value = [];
				hiddenTagNames.value = [];
				hiddenContextNames.value = [];
			}
		} finally {
			if (seq === loadSeq) {
				hasLoadedOnce = true;
				loading.value = false;
			}
		}
	}

	function refresh() {
		return load({ silent: true });
	}

	// Pin a leaving row where it is (absolute) so siblings can FLIP-slide into
	// its space via the .task-row-move transform transition.
	function onRowBeforeLeave(el) {
		const { offsetTop, offsetLeft, offsetWidth, offsetHeight } = el;
		Object.assign(el.style, {
			position: 'absolute',
			top: offsetTop + 'px',
			left: offsetLeft + 'px',
			width: offsetWidth + 'px',
			height: offsetHeight + 'px',
			marginLeft: '0',
			pointerEvents: 'none',
		});
	}

	function removeTaskLocally(id) {
		const drop = new Set([id]);
		// Hierarchy: completing a parent removes its subtree too.
		let changed = true;
		while (changed) {
			changed = false;
			for (const r of allItems.value) {
				const pid = r.task.parentId;
				if (pid && drop.has(pid) && !drop.has(r.task.id)) { drop.add(r.task.id); changed = true; }
			}
		}
		allItems.value = allItems.value.filter((r) => !drop.has(r.task.id));
		items.value = items.value.filter((r) => !drop.has(r.task.id));
	}

	function exitVisualMode() {
		visualAnchorId.value = null;
	}

	// The selection to act on: ancestors cover their subtasks, so drop selected
	// descendants (acting on both would fail once the ancestor is gone).
	function visualActionTasks() {
		const known = new Map(allItems.value.map((r) => [r.task.id, r.task]));
		for (const t of visualSelection.value) known.set(t.id, t);
		return topLevelTasks(visualSelection.value, known);
	}

	// Keys while visual mode is on. Returns true when the key was consumed;
	// j/k/arrows fall through to normal navigation, which extends the selection.
	function handleVisualKey(e) {
		if (e.ctrlKey || e.metaKey || e.altKey) return false;
		const k = e.key;
		if (k === 'j' || k === 'k' || k === 'ArrowDown' || k === 'ArrowUp') return false;
		e.preventDefault();
		ddLastKey.value = null;
		if (k === 'Escape' || k === 'v' || k === 'V') {
			exitVisualMode();
			return true;
		}
		const all = visualSelection.value;
		if (!all.length) {
			exitVisualMode();
			return true;
		}
		if (k === 'y') {
			setTaskClipboard('yank', all);
			showToast(`Yanked ${taskCount(all.length)}`);
		} else if (k === 'x') {
			const tasks = visualActionTasks();
			setTaskClipboard('cut', tasks);
			showToast(`Cut ${taskCount(tasks.length)}; press p to paste`);
		} else if ((k === 'd' || k === 'Delete') && isOnline.value) {
			pendingDoneTasks.value = visualActionTasks();
		} else if (k === 'M' && isOnline.value) {
			openMovePicker(visualActionTasks());
		} else {
			return true; // other keys do nothing in visual mode
		}
		exitVisualMode();
		return true;
	}

	function onListKeydown(e) {
		// Any open modal <dialog> (ours or App's) holds focus and handles its own keys,
		// including Escape (native cancel), so list shortcuts must not fire behind it.
		if (e.target.closest('dialog, input, textarea, select, [contenteditable="true"]')) return;
		if (listOptionsOpen.value || pendingDoneTasks.value || taskDetailsTask.value || taskForWait.value || taskForDue.value || tasksForMove.value) return;
		if (currentEditingId.value) return;

		const len = items.value.length;

		if (visualAnchorId.value && handleVisualKey(e)) return;

		if (e.key === 'Escape') {
			e.preventDefault();
			focusedIndex.value = -1;
			return;
		}

		if (len === 0) {
			if (e.key === 'i' && !e.ctrlKey && !e.metaKey && !e.altKey) {
				e.preventDefault();
				focusAddTaskInput(null);
			}
			return;
		}

		if ((e.key === 'v' || e.key === 'V') && !e.ctrlKey && !e.metaKey && !e.altKey) {
			e.preventDefault();
			ddLastKey.value = null;
			if (focusedIndex.value < 0) focusedIndex.value = 0;
			visualAnchorId.value = items.value[focusedIndex.value]?.task.id ?? null;
			return;
		}
		if (e.key === 'j' || e.key === 'ArrowDown') {
			e.preventDefault();
			ddLastKey.value = null;
			focusedIndex.value = focusedIndex.value < 0 ? 0 : Math.min(focusedIndex.value + 1, len - 1);
			return;
		}
		if (e.key === 'k' || e.key === 'ArrowUp') {
			e.preventDefault();
			ddLastKey.value = null;
			focusedIndex.value = focusedIndex.value < 0 ? -1 : Math.max(0, focusedIndex.value - 1);
			return;
		}
		if (e.key === 'Enter' || e.key === 'e' || e.key === 'F2') {
			e.preventDefault();
			ddLastKey.value = null;
			const row = items.value[focusedIndex.value];
			if (row) injectedStartEdit(row.task);
			return;
		}
		if (e.key === 'd') {
			if (isOnline.value && ddLastKey.value === 'd' && Date.now() - ddLastTime.value < DD_TIMEOUT_MS) {
				e.preventDefault();
				ddLastKey.value = null;
				const row = items.value[focusedIndex.value];
				if (row) doneTasks([row.task]);
				return;
			}
			ddLastKey.value = 'd';
			ddLastTime.value = Date.now();
			return;
		}
		if (e.key === 'Delete' && focusedIndex.value >= 0 && isOnline.value) {
			e.preventDefault();
			ddLastKey.value = null;
			const row = items.value[focusedIndex.value];
			if (row) pendingDoneTasks.value = [row.task];
			return;
		}
		if (e.key === 'y') {
			if (ddLastKey.value === 'y' && Date.now() - ddLastTime.value < DD_TIMEOUT_MS) {
				e.preventDefault();
				ddLastKey.value = null;
				const row = items.value[focusedIndex.value];
				if (row) setTaskClipboard('yank', [row.task]);
				return;
			}
			ddLastKey.value = 'y';
			ddLastTime.value = Date.now();
			return;
		}
		if (e.key === 'x') {
			if (ddLastKey.value === 'x' && Date.now() - ddLastTime.value < DD_TIMEOUT_MS) {
				e.preventDefault();
				ddLastKey.value = null;
				const row = items.value[focusedIndex.value];
				if (row) setTaskClipboard('cut', [row.task]);
				return;
			}
			ddLastKey.value = 'x';
			ddLastTime.value = Date.now();
			return;
		}
		if (e.key === 'M' && !e.ctrlKey && !e.metaKey && !e.altKey && focusedIndex.value >= 0 && isOnline.value) {
			e.preventDefault();
			ddLastKey.value = null;
			const row = items.value[focusedIndex.value];
			if (row) openMovePicker([row.task]);
			return;
		}
		if ((e.key === 'w' || e.key === 'W') && focusedIndex.value >= 0 && isOnline.value) {
			e.preventDefault();
			ddLastKey.value = null;
			const row = items.value[focusedIndex.value];
			if (row) openWaitDialog(row.task);
			return;
		}
		if ((e.key === 'u' || e.key === 'U') && focusedIndex.value >= 0 && isOnline.value) {
			e.preventDefault();
			ddLastKey.value = null;
			const row = items.value[focusedIndex.value];
			if (row) openDueDialog(row.task);
			return;
		}
		if (e.key === 'p') {
			e.preventDefault();
			ddLastKey.value = null;
			pasteClipboard();
			return;
		}
		if (e.key === 'r' && len > 0) {
			e.preventDefault();
			ddLastKey.value = null;
			const prevRow = items.value[focusedIndex.value];
			const arr = [...items.value];
			for (let i = arr.length - 1; i > 0; i--) {
				const j = Math.floor(Math.random() * (i + 1));
				[arr[i], arr[j]] = [arr[j], arr[i]];
			}
			items.value = arr;
			if (prevRow) {
				const newIndex = items.value.findIndex((r) => r.task.id === prevRow.task.id);
				if (newIndex >= 0) focusedIndex.value = newIndex;
			}
			return;
		}
		ddLastKey.value = null;
		if (e.key === 'i' && !e.ctrlKey && !e.metaKey && !e.altKey) {
			e.preventDefault();
			const row = items.value[focusedIndex.value];
			focusAddTaskInput(row ? row.task.id : null);
		}
	}

	// p: a cut is a real move (MoveTask keeps ID, notes, dates and subtasks),
	// under the focused row or to this list's top level; a yank pastes copies.
	async function pasteClipboard() {
		const clip = taskClipboard.value;
		if (!clip || !isOnline.value || !window.client) return;
		const row = items.value[focusedIndex.value];
		if (clip.mode === 'cut') {
			const target = pasteTarget(clip, row?.task.id ?? '', props.listId);
			if (target.error) {
				showToast(target.error, 'error');
				return;
			}
			let moved = 0;
			try {
				for (const t of clip.tasks) {
					await window.client.moveTask({ taskId: t.id, ...target });
					moved++;
				}
				clearTaskClipboard();
				showToast(moved === 1 ? 'Task moved' : `${moved} tasks moved`);
			} catch (err) {
				// Keep the not-yet-moved tasks on the clipboard so the user can retry.
				setTaskClipboard('cut', clip.tasks.slice(moved));
				showToast(describeApiError(err, 'Could not move task'), 'error');
			}
			if (moved && refreshTrigger) refreshTrigger.value++;
			return;
		}
		const parentTaskId = row ? row.task.id : '';
		let added = 0;
		try {
			for (const t of clip.tasks) {
				await window.client.createTask({ content: t.content, parentListId: props.listId || '', parentTaskId });
				added++;
			}
			showToast(added === 1 ? 'Task added' : `${added} tasks added`);
		} catch (err) {
			showToast(describeApiError(err, 'Could not add task'), 'error');
		}
		if (added && refreshTrigger) refreshTrigger.value++;
	}

	// Title comes from the lists App already fetched for the nav.
	function syncListTitle() {
		if (!props.listId) return;
		const list = allLists.value.find((l) => l.id === props.listId);
		if (!list) return;
		listTitle.value = list.title;
		listRenameTitle.value = list.title;
	}

	function openListOptions() {
		listRenameTitle.value = listTitle.value;
		deleteListConfirm.value = false;
		listOptionsOpen.value = true;
	}

	function closeListOptions() {
		listOptionsOpen.value = false;
	}

	async function renameList() {
		const title = (listRenameTitle.value || '').trim();
		if (!title || !props.listId || !window.client) return;
		try {
			await window.client.updateList({ id: props.listId, title });
			listTitle.value = title;
			closeListOptions();
			listsChangedTrigger.value++;
			showToast('List renamed');
		} catch (e) {
			const reason = e?.message || String(e);
			showToast('Could not rename list: ' + reason, 'error');
			// keep dialog open so user can retry
		}
	}

	function confirmDeleteList() {
		deleteListConfirm.value = true;
	}

	async function deleteList() {
		if (!props.listId || !window.client) return;
		try {
			await window.client.deleteList({ id: props.listId });
			closeListOptions();
			router.push('/');
			listsChangedTrigger.value++;
			showToast('List deleted');
		} catch (e) {
			const reason = e?.message || String(e);
			showToast('Could not delete list: ' + reason, 'error');
			// keep dialog open so user can retry
		}
		deleteListConfirm.value = false;
	}

	// Complete tasks one by one; on failure keep the rest in the confirm dialog
	// so the user can retry.
	async function doneTasks(tasks) {
		if (!tasks?.length || !window.client) return;
		let done = 0;
		try {
			for (const t of tasks) {
				await window.client.doneTask({ id: t.id });
				if (currentEditingId.value === t.id) injectedCancelEdit();
				removeTaskLocally(t.id);
				done++;
			}
			pendingDoneTasks.value = null;
			showToast(done === 1 ? 'Task completed' : `${taskCount(done)} completed`);
		} catch (e) {
			if (pendingDoneTasks.value) pendingDoneTasks.value = tasks.slice(done);
			showToast(describeApiError(e, 'Could not complete task'), 'error');
		}
		if (done && refreshTrigger) refreshTrigger.value++;
	}

	function truncate(text, max = 60) {
		const c = text || '';
		return c.length > max ? c.slice(0, max) + '…' : c;
	}

	// One task: its quoted text. Several: the count and the first few titles.
	function tasksSummary(tasks) {
		if (!tasks?.length) return '';
		if (tasks.length === 1) return tasks[0].content ? `"${truncate(tasks[0].content)}"` : 'This task';
		const names = tasks.slice(0, 3).map((t) => `"${truncate(t.content, 30)}"`).join(', ');
		return `${taskCount(tasks.length)}: ${names}${tasks.length > 3 ? ` and ${tasks.length - 3} more` : ''}`;
	}

	const doneConfirmTitle = computed(() => {
		const n = pendingDoneTasks.value?.length ?? 0;
		return n > 1 ? `Mark ${n} tasks done?` : 'Mark task done?';
	});
	const doneConfirmMessage = computed(() => tasksSummary(pendingDoneTasks.value));

	function onTaskContextMenu(item) {
		taskDetailsTask.value = item;
	}

	function priorityLetterToSlider(letter) {
		const p = (letter ?? '').trim().toUpperCase();
		if (!p || p.length === 0) return 0;
		const code = p.charCodeAt(0);
		if (code >= 65 && code <= 90) return code - 64; // A=1, Z=26
		return 0;
	}

	// Values as loaded from the server; null until loaded (or if loading failed),
	// in which case the field is never saved so real data can't be overwritten.
	let loadedNotes = null;
	let loadedPrioritySlider = null;

	async function loadTaskNotes() {
		if (!taskDetailsTask.value?.id || !window.client) return;
		const taskId = taskDetailsTask.value.id;
		loadedNotes = null;
		loadedPrioritySlider = null;
		priorityDraft.value = (taskDetailsTask.value.priority ?? '').trim().toUpperCase().slice(0, 1) || '';
		taskNotesLoadError.value = null;
		try {
			const res = await window.client.getTaskMetadata({ taskId });
			if (taskDetailsTask.value?.id !== taskId) return;
			notesDraft.value = res.fields?.notes ?? '';
			loadedNotes = notesDraft.value;
			if (res.fields?.priority != null) {
				const p = (res.fields.priority ?? '').trim().toUpperCase().slice(0, 1);
				priorityDraft.value = p;
			}
			loadedPrioritySlider = priorityLetterToSlider(priorityDraft.value);
		} catch (e) {
			if (taskDetailsTask.value?.id !== taskId) return;
			const reason = e?.message || String(e);
			showToast('Could not load task details: ' + reason, 'error');
			taskNotesLoadError.value = true;
		}
		prioritySliderValue.value = priorityLetterToSlider(priorityDraft.value);
	}

	async function closeTaskDetails() {
		const id = taskDetailsTask.value?.id;
		if (id && window.client) {
			const notesChanged = loadedNotes !== null && (notesDraft.value ?? '') !== loadedNotes;
			const priorityChanged = loadedPrioritySlider !== null && prioritySliderValue.value !== loadedPrioritySlider;
			try {
				if (notesChanged) await saveTaskNotes(id);
				if (priorityChanged) await saveTaskPriority(id);
			} catch (e) {
				showToast('Could not save: ' + (e?.message || String(e)), 'error');
				// Escape/backdrop already closed the native dialog; reopen so edits aren't lost.
				taskDetailsDialogRef.value?.show();
				return;
			}
			if (priorityChanged && refreshTrigger) refreshTrigger.value++;
		}
		taskDetailsTask.value = null;
	}

	async function saveTaskNotes(taskId) {
		await window.client.setTaskMetadata({
			taskId,
			field: 'notes',
			value: notesDraft.value ?? '',
		});
		loadedNotes = notesDraft.value ?? '';
	}

	async function saveTaskPriority(taskId) {
		const v = prioritySliderValue.value;
		const val = v >= 1 && v <= 26 ? String.fromCharCode(64 + v) : '';
		await window.client.setTaskMetadata({
			taskId,
			field: 'priority',
			value: val,
		});
		loadedPrioritySlider = v;
	}

	function formatWaitForInput(isoStr) {
		if (!isoStr) return '';
		const d = new Date(isoStr);
		if (isNaN(d.getTime())) return '';
		const y = d.getFullYear();
		const m = String(d.getMonth() + 1).padStart(2, '0');
		const day = String(d.getDate()).padStart(2, '0');
		const h = String(d.getHours()).padStart(2, '0');
		const min = String(d.getMinutes()).padStart(2, '0');
		return `${y}-${m}-${day}T${h}:${min}`;
	}

	function openWaitDialog(task) {
		taskForWait.value = task;
		waitDateTimeDraft.value = formatWaitForInput(task.waitUntil);
	}

	function setWaitRelativeDays(days) {
		const d = new Date();
		d.setDate(d.getDate() + days);
		waitDateTimeDraft.value = formatWaitForInput(d.toISOString());
	}

	function closeWaitDialog() {
		taskForWait.value = null;
		waitDateTimeDraft.value = '';
	}

	async function saveWaitAndClose() {
		if (!taskForWait.value?.id || !window.client) {
			closeWaitDialog();
			return;
		}
		const val = waitDateTimeDraft.value?.trim();
		const iso = val ? new Date(val).toISOString() : '';
		try {
			await window.client.setTaskMetadata({
				taskId: taskForWait.value.id,
				field: 'wait',
				value: iso,
			});
			if (refreshTrigger) refreshTrigger.value++;
			showToast('Wait until saved');
			closeWaitDialog();
		} catch (e) {
			showToast('Could not save wait until: ' + (e?.message || String(e)), 'error');
			// keep dialog open so user can retry
		}
	}

	async function clearWaitAndClose() {
		if (!taskForWait.value?.id || !window.client) {
			closeWaitDialog();
			return;
		}
		try {
			await window.client.setTaskMetadata({
				taskId: taskForWait.value.id,
				field: 'wait',
				value: '',
			});
			if (refreshTrigger) refreshTrigger.value++;
			closeWaitDialog();
		} catch (e) {
			showToast('Could not clear wait until: ' + (e?.message || String(e)), 'error');
			// keep dialog open so user can retry
		}
	}

	function formatDueForInput(isoStr) {
		if (!isoStr) return '';
		const d = new Date(isoStr);
		if (isNaN(d.getTime())) return '';
		const y = d.getFullYear();
		const m = String(d.getMonth() + 1).padStart(2, '0');
		const day = String(d.getDate()).padStart(2, '0');
		return `${y}-${m}-${day}`;
	}

	function isOverdue(task) {
		if (!task?.dueDate) return false;
		const d = new Date((task.dueDate || '').includes('T') ? task.dueDate : task.dueDate + 'T23:59:59');
		if (isNaN(d.getTime())) return false;
		return d < new Date();
	}

	function openDueDialog(task) {
		taskForDue.value = task;
		dueDateDraft.value = formatDueForInput(task.dueDate);
	}

	function openDueDialogFromDetails() {
		if (taskDetailsTask.value) {
			taskForDue.value = taskDetailsTask.value;
			dueDateDraft.value = formatDueForInput(taskDetailsTask.value.dueDate ?? '');
		}
	}

	function setDueRelativeDays(days) {
		const d = new Date();
		d.setDate(d.getDate() + days);
		dueDateDraft.value = formatDueForInput(d.toISOString());
	}

	function closeDueDialog() {
		taskForDue.value = null;
		dueDateDraft.value = '';
	}

	async function saveDueAndClose() {
		if (!taskForDue.value?.id || !window.client) {
			closeDueDialog();
			return;
		}
		const val = (dueDateDraft.value ?? '').trim();
		try {
			await window.client.setTaskMetadata({
				taskId: taskForDue.value.id,
				field: 'due',
				value: val,
			});
			if (refreshTrigger) refreshTrigger.value++;
			showToast('Due date saved');
			closeDueDialog();
		} catch (e) {
			showToast('Could not save due date: ' + (e?.message || String(e)), 'error');
			// keep dialog open so user can retry
		}
	}

	async function clearDueAndClose() {
		if (!taskForDue.value?.id || !window.client) {
			closeDueDialog();
			return;
		}
		try {
			await window.client.setTaskMetadata({
				taskId: taskForDue.value.id,
				field: 'due',
				value: '',
			});
			if (refreshTrigger) refreshTrigger.value++;
			closeDueDialog();
		} catch (e) {
			showToast('Could not clear due date: ' + (e?.message || String(e)), 'error');
			// keep dialog open so user can retry
		}
	}

	function openDoneConfirmFromDetails() {
		if (taskDetailsTask.value) {
			pendingDoneTasks.value = [taskDetailsTask.value];
			closeTaskDetails();
		}
	}

	function confirmDone() {
		// Cleared by doneTasks on success; on error the dialog stays open.
		if (pendingDoneTasks.value) doneTasks(pendingDoneTasks.value);
	}

	watch(pendingDoneTasks, (tasks) => {
		if (tasks) nextTick(() => doneConfirmBtnRef.value?.focus());
	});

	onMounted(() => {
		load();
		document.addEventListener('keydown', onListKeydown);
	});
	onUnmounted(() => {
		clearLongPressTimer();
		document.removeEventListener('keydown', onListKeydown);
		if (selectedTaskForSubtask) selectedTaskForSubtask.value = null;
	});
	watch([focusedIndex, items], () => {
		if (!selectedTaskForSubtask) return;
		if (focusedIndex.value < 0 || !items.value.length) {
			selectedTaskForSubtask.value = null;
			return;
		}
		const row = items.value[focusedIndex.value];
		selectedTaskForSubtask.value = row ? { id: row.task.id, content: row.task.content || '' } : null;
	}, { immediate: true });
	watch([() => props.listId, () => props.searchQuery], () => { hasLoadedOnce = false; load(); });
	watch([() => props.listId, allLists], syncListTitle, { immediate: true });
	watch(refreshTrigger, refresh);
	watch(displayMode, () => { if (!props.searchQuery) updateItems(); });
	watch([allItems, collapsedParentIds], () => { if (!props.searchQuery && allItems.value.length) updateItems(); });
	// Root tasks carry their list as parentId; subtasks live in the list being viewed.
	function currentTaskListId(task) {
		if (task?.parentType === 'list' && task.parentId) return task.parentId;
		return props.listId || '';
	}

	function initMoveTarget() {
		const currentListId = currentTaskListId(taskDetailsTask.value);
		moveTargetListId.value = currentListId && allLists.value.some((l) => l.id === currentListId)
			? currentListId
			: (allLists.value[0]?.id ?? '');
	}

	// Move tasks to a list; returns true when all moved. Search results stay in
	// place (they span lists); in a list view the rows animate out.
	async function moveTasksToList(tasks, targetId) {
		if (!tasks?.length || !targetId || !window.client) return false;
		let moved = 0;
		try {
			for (const t of tasks) {
				await window.client.moveTask({ taskId: t.id, targetListId: targetId });
				if (!props.searchQuery) removeTaskLocally(t.id);
				moved++;
			}
			const title = allLists.value.find((l) => l.id === targetId)?.title;
			const what = moved === 1 ? 'Task' : taskCount(moved);
			showToast(title ? `${what} moved to ${title}` : `${what} moved`);
			return true;
		} catch (e) {
			showToast(describeApiError(e, 'Could not move task'), 'error');
			if (tasksForMove.value) tasksForMove.value = tasks.slice(moved);
			return false;
		} finally {
			if (moved && refreshTrigger) refreshTrigger.value++;
		}
	}

	async function moveTaskToSelectedList() {
		const task = taskDetailsTask.value;
		if (await moveTasksToList([task], moveTargetListId.value)) closeTaskDetails();
	}

	// The list all the tasks are in, or '' when they span lists (e.g. search).
	function sharedListId(tasks) {
		const ids = new Set((tasks || []).map(currentTaskListId));
		return ids.size === 1 ? [...ids][0] : '';
	}

	const movePickerOptions = computed(() => {
		if (!tasksForMove.value) return [];
		const current = sharedListId(tasksForMove.value);
		const q = movePickerFilter.value.trim().toLowerCase();
		return allLists.value.filter((l) => l.id !== current && (!q || l.title.toLowerCase().includes(q)));
	});

	function openMovePicker(tasks) {
		if (!tasks?.length) return;
		const current = sharedListId(tasks);
		if (!allLists.value.some((l) => l.id !== current)) {
			showToast('No other lists to move to', 'error');
			return;
		}
		tasksForMove.value = tasks;
		movePickerFilter.value = '';
		nextTick(() => movePickerInputRef.value?.focus());
	}

	function closeMovePicker() {
		tasksForMove.value = null;
	}

	// ↑/↓ move real focus between the list buttons (Tab works natively);
	// ↑ from the first returns to the filter box.
	function focusMoveOption(i) {
		const n = movePickerOptions.value.length;
		if (i < 0 || n === 0) {
			movePickerInputRef.value?.focus();
			return;
		}
		moveOptionRefs[Math.min(i, n - 1)]?.focus();
	}

	async function confirmMovePicker(list) {
		const target = list ?? movePickerOptions.value[0];
		if (!target || movePickerSubmitting) return;
		movePickerSubmitting = true;
		try {
			if (await moveTasksToList(tasksForMove.value, target.id)) closeMovePicker();
		} finally {
			movePickerSubmitting = false;
		}
	}

	watch(taskDetailsTask, (task) => {
		if (task) {
			loadTaskNotes();
			initMoveTarget();
		} else {
			notesDraft.value = '';
			taskNotesLoadError.value = false;
			priorityDraft.value = '';
			prioritySliderValue.value = 0;
		}
	});
	watch(focusFirstListItemTrigger, () => {
		if (items.value.length > 0) focusedIndex.value = 0;
	});
	watch([visualAnchorIndex, focusedIndex], ([anchor, focus]) => {
		if (visualAnchorId.value && (anchor < 0 || focus < 0)) exitVisualMode();
	});
	watch(items, (newItems) => {
		focusedIndex.value = Math.min(focusedIndex.value, Math.max(0, newItems.length - 1));
	}, { immediate: true });
	watch(currentEditingId, (id) => {
		if (id) nextTick(() => (Array.isArray(inlineEditInputRef.value) ? inlineEditInputRef.value[0] : inlineEditInputRef.value)?.focus());
	});
</script>

<style scoped>
	.list-loading,
	.list-empty {
		text-align: center;
		padding: 1.5rem 1rem;
	}
	.list-loading {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.75rem;
	}
	.list-loading p,
	.list-empty p {
		margin: 0;
		color: #555;
		font-size: 0.95rem;
	}
	.list-search-error {
		padding: 1.25rem 1rem;
		text-align: center;
		background: #fff5f5;
		border: 1px solid #feb2b2;
		border-radius: 0.35rem;
		margin: 0 0.25rem;
	}
	.list-search-error-title {
		margin: 0 0 0.35rem 0;
		font-weight: 600;
		color: #c00;
		font-size: 0.95rem;
	}
	.list-search-error-reason {
		margin: 0;
		color: #666;
		font-size: 0.875rem;
		word-break: break-word;
	}
	.list-loading-spinner {
		display: inline-block;
		width: 1.5rem;
		height: 1.5rem;
		border: 2px solid #e0e0e0;
		border-top-color: var(--femtocrank-primary, #2dae82);
		border-radius: 50%;
		animation: list-loading-spin 0.7s linear infinite;
	}
	@keyframes list-loading-spin {
		to { transform: rotate(360deg); }
	}
	.search-heading {
		margin-bottom: 1rem;
		padding: 0 0.25rem;
	}
	.search-heading p {
		margin: 0;
		font-size: 0.95rem;
		color: #555;
	}
	.search-offline-msg {
		color: #b45309;
		font-weight: 500;
	}
	.task-offline-badge {
		font-size: 0.75rem;
		color: #b45309;
		background: #fef3c7;
		padding: 0.15rem 0.4rem;
		border-radius: 0.25rem;
		margin-left: 0.35rem;
	}
	li.task-row-offline-only {
		border-left: 3px solid #f59e0b;
	}

	.task-list {
		position: relative;
	}
	.task-row-move,
	.task-row-enter-active,
	.task-row-leave-active {
		transition: transform 240ms cubic-bezier(0.2, 0, 0, 1), opacity 180ms ease;
	}
	.task-row-enter-from {
		opacity: 0;
		transform: translateY(-6px);
	}
	.task-row-leave-to {
		opacity: 0;
		transform: scale(0.98);
	}
	.task-row-leave-active {
		z-index: 0;
	}
	@media (prefers-reduced-motion: reduce) {
		.task-row-move,
		.task-row-enter-active,
		.task-row-leave-active {
			transition: none;
		}
	}

	li.task-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		background-color: white;
		padding: 0.5rem;
		border-radius: 0;
		margin-bottom: 0.2em;
		box-shadow: none;
		border-bottom: 1px solid #e5e5e5;
		cursor: pointer;
		-webkit-touch-callout: none;
	}
	li.task-row:hover {
		background-color: #f9f9f9;
	}
	li.task-row-project {
		background-color: #fafafa;
	}
	li.task-row-project:hover {
		background-color: #f0f0f0;
	}
	li.task-row-editing {
		background-color: #f0f6ff;
		box-shadow: inset 0 0 0 1px rgba(59, 130, 246, 0.25);
	}
	/* Same treatment as selected rows in PicoCrank's Table (femtocrank tokens, theme-aware). */
	li.task-row.task-row-selected {
		background-color: var(--control-checked-bg);
		color: var(--control-checked-fg);
	}
	li.task-row.task-row-selected:hover {
		background-color: var(--control-checked-hover-bg);
	}
	.visual-mode-keys {
		margin-left: 0.75em;
	}
	li.task-row-focused {
		box-shadow: 0 0 0 2px #000;
		outline: none;
	}
	li.task-row-yanked {
		border-left: 3px solid #2563eb;
		background-color: #eff6ff;
	}
	li.task-row-cut {
		border-left: 3px dashed #d97706;
		background-color: #fffbeb;
		opacity: 0.88;
	}

	.task-project-indicator {
		display: inline-flex;
		flex-shrink: 0;
		color: #c00;
		margin-right: 0.35rem;
		cursor: pointer;
	}
	.task-next-action-indicator {
		display: inline-flex;
		flex-shrink: 0;
		color: #0a7c42;
		margin-right: 0.35rem;
	}
	.task-wait-indicator {
		display: inline-flex;
		flex-shrink: 0;
		color: #6b7280;
		margin-right: 0.35rem;
	}
	.task-content-waiting {
		color: #9ca3af;
	}
	li.task-row-waiting .task-content {
		color: #9ca3af;
	}
	.task-content {
		flex: 1;
		min-width: 0;
		user-select: none;
		-webkit-user-select: none;
	}

	.task-inline-edit-row {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		flex: 1;
		min-width: 0;
	}
	.task-inline-input {
		flex: 1;
		min-width: 0;
		padding: 0.35rem 0.5rem;
		border: 1px solid rgba(59, 130, 246, 0.5);
		border-radius: 0.35rem;
		font-size: inherit;
		background: #fff;
	}
	.task-inline-input:focus {
		outline: none;
		border-color: rgba(59, 130, 246, 0.8);
		box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.15);
	}
	.task-inline-save-btn,
	.task-inline-cancel-btn {
		flex-shrink: 0;
		padding: 0.35rem 0.6rem;
		border-radius: 0.35rem;
		font-size: 0.875rem;
		cursor: pointer;
		border: 1px solid #ccc;
		background: #fff;
	}
	.task-inline-save-btn {
		border-color: var(--femtocrank-primary, #2dae82);
		background: var(--femtocrank-primary, #2dae82);
		color: #fff;
	}
	.task-inline-save-btn:hover {
		filter: brightness(1.05);
	}
	.task-inline-cancel-btn:hover {
		background: #f0f0f0;
	}

	.task-meta {
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem;
		justify-content: flex-end;
		flex-shrink: 0;
	}

	.task-meta span {
		padding: 0.3rem 0.6rem;
	}
	.task-meta-clickable {
		cursor: pointer;
	}

	.task-meta .task-priority {
		font-size: 0.85em;
		font-weight: 600;
		color: #555;
		background: #e8e8e8;
		border-radius: 0.25rem;
		padding: 0.2rem 0.45rem;
		margin-bottom: 0;
	}

	.task-meta .tag {
		font-size: 0.85em;
		border-radius: 0.25rem;
		margin-bottom: 0;
	}

	.task-meta .context {
		font-weight: bold;
		color: #2c5282;
		background: #c6d0d7;
		border-radius: 0.25rem;
	}
	.task-meta .task-due {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
		font-size: 0.85em;
		color: #555;
		background: #e8f4e8;
		border-radius: 0.25rem;
		padding: 0.2rem 0.45rem;
	}
	.task-meta .task-due-overdue {
		background: #ffe8e8;
		color: #a00;
	}
	.task-details-due {
		margin-bottom: 0.5rem;
	}
	.task-details-due label {
		display: block;
		margin-bottom: 0.35rem;
		font-size: 0.9rem;
		color: #555;
	}
	.task-details-due-value {
		margin-right: 0.5rem;
	}
	.task-details-due .list-options-btn {
		margin-top: 0.25rem;
	}
	.task-details-move {
		margin-bottom: 0.5rem;
	}
	.task-details-move label {
		display: block;
		margin-bottom: 0.35rem;
		font-size: 0.9rem;
		color: #555;
	}
	.task-details-move-select {
		display: block;
		width: 100%;
		max-width: 20rem;
		margin-bottom: 0.35rem;
		padding: 0.35rem 0.5rem;
		border: 1px solid #ccc;
		border-radius: 0.35rem;
		font-size: 0.9rem;
	}
	.task-details-move .list-options-btn {
		margin-top: 0.25rem;
	}
	.list-options-btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	ul {
		list-style: none;
		padding: 0;
		margin: 0;
	}

	.task-details-content {
		margin: 0;
		color: #333;
		font-size: 0.95rem;
		line-height: 1.4;
		padding: 0.5rem 0;
		border-bottom: 1px solid #eee;
	}
	.task-details-priority {
		margin-bottom: 0.5rem;
	}
	.task-details-priority label {
		display: block;
		margin-bottom: 0.35rem;
		font-size: 0.9rem;
		color: #555;
	}
	.task-details-priority-slider {
		width: 100%;
		max-width: 14rem;
		height: 0.5rem;
		margin-top: 0.25rem;
		accent-color: var(--femtocrank-primary, #2dae82);
		cursor: pointer;
	}
	.task-details-notes label {
		display: block;
		margin-bottom: 0.35rem;
		font-size: 0.9rem;
		color: #555;
	}
	.task-details-notes-error {
		margin: 0 0 0.35rem 0;
		font-size: 0.875rem;
		color: #c00;
	}
	.task-details-notes-textarea {
		width: 100%;
		box-sizing: border-box;
		padding: 0.5rem;
		border: 1px solid #ccc;
		border-radius: 0.35rem;
		font-size: 0.95rem;
		font-family: inherit;
		resize: vertical;
		min-height: 6em;
	}
	.task-details-done-btn {
		padding: 0.35rem 0.5rem;
		border: none;
		border-radius: 0.35rem;
		cursor: pointer;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.35rem;
	}
	.wait-datetime-input {
		width: 100%;
		box-sizing: border-box;
		padding: 0.4rem 0.5rem;
		border: 1px solid #ccc;
		border-radius: 0.35rem;
		font-size: 0.95rem;
	}
	.move-picker-filter {
		width: 100%;
		box-sizing: border-box;
	}
	.move-picker-options {
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
		max-height: 16rem;
		overflow-y: auto;
		/* room for femtocrank's focus-visible outline inside the scroll box */
		padding: 4px;
		margin: -4px;
	}
	.move-picker-option {
		width: 100%;
		text-align: left;
	}
	.move-picker-empty {
		font-style: italic;
	}
	.move-picker-hint {
		margin: 0;
	}
	.wait-dialog-shortcuts {
		display: flex;
		gap: 0.5rem;
		flex-wrap: wrap;
	}
	.dialog-stack {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	.confirm-message {
		margin: 0;
		color: #555;
		font-size: 0.95rem;
	}

	.list-hidden-footer {
		margin-top: 1rem;
		padding: 0.5rem 0.25rem;
		font-size: 0.875rem;
		color: var(--femtocrank-text-muted, #666);
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.35rem;
	}
	.list-hidden-label {
		margin-right: 0.25rem;
	}
	.list-options-btn {
		padding: 0.4rem 0.75rem;
		border: 1px solid #ccc;
		border-radius: 0.35rem;
		background: #fff;
		font-size: 0.9rem;
		cursor: pointer;
	}
	.list-options-btn-icon {
		padding: 0.4rem;
	}
	.list-options-btn:hover {
		background: #f5f5f5;
	}

	.list-rename-input {
		width: 100%;
		box-sizing: border-box;
		padding: 0.4rem 0.5rem;
		border: 1px solid #ccc;
		border-radius: 0.35rem;
		font-size: 0.95rem;
		margin-bottom: 0.5rem;
	}
	.list-options-delete {
		margin-bottom: 1rem;
	}
	.list-options-delete-confirm {
		margin: 0.5rem 0 0 0;
		font-size: 0.85rem;
		color: #555;
	}
</style>
