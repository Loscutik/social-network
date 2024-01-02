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
const fakeNotifications = {
    data: [
        {body: "notification1"},
        {body: "notification2"},
        {body: "notification3"},
        {body: "notification4"},
        {body: "notification5"},
    ]
}
//notificationsComponent.value.getNotifications(currentUser.value.userInfo.id)
notificationsComponent.value.renderNotifications(fakeNotifications)
</script>


<template>
    <button class="mr-4" title="Notifications" @click="showNotifications.show"><i class="material-icons">notifications</i></button> <!-- TODO: will need to get current user notifications in a reactive object -->
    <div v-if="showNotifications.visible" class="notification-list bg-purple-800">
        <SingleNotification v-for="notification in notificationsComponent.notifications" :notification="notification">
        </SingleNotification>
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

</style>