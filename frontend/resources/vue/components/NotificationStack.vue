<template>
	<Teleport :to="target">
		<div class="notification-popup-stack" aria-live="polite" aria-relevant="additions">
			<TransitionGroup name="notification-popup">
				<NotificationPopup
					v-for="popup in notificationPopups"
					:key="popup.id"
					:popup="popup"
					@dismiss="dismissNotificationPopup"
				/>
			</TransitionGroup>
		</div>
	</Teleport>
</template>

<script setup>
/**
 * PicoCrank's <NotificationPopups />, but kept visible above modal dialogs.
 *
 * NotificationPopups always teleports to <body>; an open modal <dialog> sits in
 * the browser's top layer and makes <body> inert, so popups raised from inside
 * a dialog ("Could not save…") would be dimmed behind its backdrop and
 * unclickable. This renders the same NotificationPopup items from the same
 * shared state, but teleports the stack into the topmost open modal dialog
 * (PicoCrank's overlayTeleportTarget), re-targeting whenever a dialog opens or
 * closes. position: fixed still resolves against the viewport there.
 */
import { onMounted, onUnmounted, ref } from 'vue';
import NotificationPopup from 'picocrank/vue/components/NotificationPopup.vue';
import {
	notificationPopups,
	dismissNotificationPopup,
	clearNotificationPopupTimers,
} from 'picocrank/vue/composables/useNotificationPopups.js';
import { overlayTeleportTarget } from 'picocrank/vue/composables/overlayTarget.js';

const target = ref('body');
let observer = null;

function retarget() {
	target.value = overlayTeleportTarget(null);
}

onMounted(() => {
	retarget();
	// Dialogs toggle the `open` attribute on show/close; that's the signal to move.
	observer = new MutationObserver(retarget);
	observer.observe(document.body, { subtree: true, attributes: true, attributeFilter: ['open'] });
});

onUnmounted(() => {
	observer?.disconnect();
	clearNotificationPopupTimers();
});
</script>

<style scoped>
/* Same stack layout and motion as PicoCrank's NotificationPopups. */
.notification-popup-stack {
	position: fixed;
	right: 1rem;
	bottom: 1rem;
	z-index: 1000;
	display: flex;
	flex-direction: column;
	gap: 0.75rem;
	max-width: calc(100vw - 2rem);
	pointer-events: none;
}

.notification-popup-stack :deep(.notification-popup) {
	pointer-events: auto;
}

.notification-popup-enter-active,
.notification-popup-leave-active {
	transition: opacity 0.4s ease, transform 0.4s ease;
}

.notification-popup-enter-from,
.notification-popup-leave-to {
	opacity: 0;
	transform: translateX(1rem);
}

.notification-popup-move {
	transition: transform 0.3s ease;
}
</style>
