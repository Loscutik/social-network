<script setup>
import { watch } from 'vue';
import { notificationsComponent } from './js_modules/reactive_elements/notificationComponent';
import { currentUser } from './js_modules/reactive_elements/userComponent';

watch(() => currentUser.value.userInfo.id, id => {
  getNotifications(id)
})

function getNotifications(userID) {
  notificationsComponent.value.getNotifications(userID)
}
</script>


<template>
  <router-view :key="$route.fullPath"/>
</template>