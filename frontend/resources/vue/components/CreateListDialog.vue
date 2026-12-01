<template>
	<Dialog
		:open="modelValue"
		title="New list"
		size="small"
		@update:open="emit('update:modelValue', $event)"
	>
		<FormLayout :id="formId" @submit.prevent="submit">
			<FormField label="List name" :for="inputId">
				<input
					:id="inputId"
					v-model="title"
					type="text"
					autofocus
					required
					placeholder="Enter list name"
				/>
			</FormField>
			<p v-if="error" class="inline-notification error">{{ error }}</p>
		</FormLayout>
		<template #actions>
			<button type="button" class="neutral" @click="cancel">Cancel</button>
			<button type="submit" :form="formId" class="good" :disabled="!title.trim()">Create</button>
		</template>
	</Dialog>
</template>

<script setup>
import { ref, useId, watch } from 'vue';
import Dialog from 'picocrank/vue/components/Dialog.vue';
import FormField from 'picocrank/vue/components/FormField.vue';
import FormLayout from 'picocrank/vue/components/FormLayout.vue';

const props = defineProps({
	modelValue: { type: Boolean, default: false },
});

const emit = defineEmits(['update:modelValue', 'created']);

const uid = useId();
const formId = `create-list-form-${uid}`;
const inputId = `create-list-name-${uid}`;

const title = ref('');
const error = ref('');

watch(() => props.modelValue, (open) => {
	if (open) {
		title.value = '';
		error.value = '';
	}
});

function cancel() {
	emit('update:modelValue', false);
}

async function submit() {
	error.value = '';
	if (!title.value.trim()) return;
	if (!window.client) {
		error.value = 'Not connected';
		return;
	}
	try {
		await window.client.createList({ title: title.value.trim() });
		emit('created');
		emit('update:modelValue', false);
	} catch (e) {
		error.value = e?.message || 'Failed to create list';
	}
}
</script>

