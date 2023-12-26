<script setup>
import { ref } from 'vue';
import { notificationsComponent } from '../../../js_modules/reactive_elements/notificationComponent';
const showNotifications = ref({
    visible: false,
    show() {
        this.visible = !this.visible
    }
})
const fakeNotifications = {
    data: [
        "notification1",
        "notification2",
        "notification3",
        "notification4",
        "notification5",
    ]
}
//notificationsComponent.value.getNotifications(currentUser.value.userInfo.id)
notificationsComponent.value.renderNotifications(fakeNotifications)
</script>


<template>
    <button class="mr-4" title="Notifications" @click="showNotifications.show"><i class="material-icons">notifications</i></button> <!-- TODO: will need to get current user notifications in a reactive object -->
    <div v-if="showNotifications.visible" class="notification-list">
        <div v-for="notification in notificationsComponent.notifications">{{ notification }}</div>
    </div>
</template>

<style scoped>
.notification-list {
    position: absolute;
}
</style>