<script setup>
import { ref } from 'vue';
const showNotifications = ref({
    visible: false,
    show() {
        this.visible = !this.visible
    }
})
</script>


<template>
    <button @click="showNotifications.show">Notifications</button> <!-- TODO: will need to get current user notifications in a reactive object -->
    <div v-if="showNotifications.visible" class="notification-list">
        <div v-for="i in 5">Notification {{ i }}</div>
    </div>
</template>

<style scoped>
.notification-list {
    position: absolute;
}
</style>