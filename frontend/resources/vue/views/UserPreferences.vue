<script setup>
import FormField from 'picocrank/vue/components/FormField.vue'
import FormLayout from 'picocrank/vue/components/FormLayout.vue'
import Section from 'picocrank/vue/components/Section.vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { fetchAppStatus, useAppStatus } from '../../../js/modules/appStatus.js'
import { describeApiError } from '../../../js/modules/apiError.js'

// Keep in step with maxDisplayNameRunes in service/internal/clientapi/preferences.go.
const DISPLAY_NAME_MAX = 64

const router = useRouter()
const status = useAppStatus()
const showToast = inject('showToast', () => {})

const loading = ref(true)
const saving = ref(false)
const error = ref('')
const savedDisplayName = ref('')
const displayName = ref('')

const normalized = computed(() => displayName.value.trim().replace(/\s+/g, ' '))
const dirty = computed(() => normalized.value !== savedDisplayName.value)
const tooLong = computed(() => [...normalized.value].length > DISPLAY_NAME_MAX)
const username = computed(() => String(status.status?.username || ''))

async function load() {
	loading.value = true
	error.value = ''
	try {
		const res = await window.client.getUserPreferences({})
		savedDisplayName.value = res.displayName || ''
		displayName.value = savedDisplayName.value
	} catch (e) {
		error.value = describeApiError(e, 'Could not load preferences')
	} finally {
		loading.value = false
	}
}

async function save() {
	if (!dirty.value || tooLong.value) return
	saving.value = true
	error.value = ''
	try {
		const res = await window.client.saveUserPreferences({ displayName: normalized.value })
		savedDisplayName.value = res.displayName || ''
		displayName.value = savedDisplayName.value
		// The header reads the display name from GetStatus.
		await fetchAppStatus({ force: true })
		showToast('Preferences saved')
	} catch (e) {
		error.value = describeApiError(e, 'Could not save preferences')
	} finally {
		saving.value = false
	}
}

onMounted(load)
</script>

<template>
	<Section title="User Preferences" :padding="true">
		<template #toolbar>
			<button type="button" class="inline-icon neutral" @click="router.push({ name: 'userControlPanel' })">
				Back
			</button>
		</template>

		<p v-if="error" class="inline-notification error">{{ error }}</p>
		<p v-if="loading">Loading…</p>

		<FormLayout v-else @submit.prevent="save">
			<FormField
				label="Display name"
				for="pref-display-name"
				:description="`Shown in the header. Leave empty to use your username (${username}).`"
			>
				<input
					id="pref-display-name"
					v-model="displayName"
					type="text"
					autocomplete="name"
					:placeholder="username"
					:maxlength="DISPLAY_NAME_MAX * 2"
				/>
			</FormField>
			<p v-if="tooLong" class="inline-notification error">
				Display name must be at most {{ DISPLAY_NAME_MAX }} characters.
			</p>
			<template #actions>
				<button type="submit" class="good" :disabled="!dirty || tooLong || saving">
					{{ saving ? 'Saving…' : 'Save' }}
				</button>
			</template>
		</FormLayout>
	</Section>
</template>
