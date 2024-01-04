<script setup>
import { ref } from 'vue';
import { notificationsComponent } from '../../../js_modules/reactive_elements/notificationComponent';
import SingleNotification from './SingleNotification.vue';
const showNotifications = ref({
    visible: false,
    show() {
        this.visible = !this.visible
    }
})
</script>


<template>
    <button class="mr-4" title="Notifications" @click="showNotifications.show"><i class="material-icons">notifications</i></button> <!-- TODO: will need to get current user notifications in a reactive object -->
    <div v-if="showNotifications.visible" class="notification-list bg-purple-800">
        <SingleNotification v-if="notificationsComponent.notifications.length" 
        v-for="notification in notificationsComponent.notifications" :notification="notification" class="singleNotification">
        </SingleNotification>
        <span v-else class="singleNotification">No new notifications</span>
    </div>
</template>

<style scoped>
.notification-list {
    padding: 10px;
    border-radius: 10px;
    margin-top: 40px;
    margin-right: 60px;
    position: absolute;
    z-index: 1;
}

.singleNotification {
    color: white;
    border: solid 1px black; 
    border-radius: 12px;
    padding: 5px;
    margin: 2px;
}
</style>