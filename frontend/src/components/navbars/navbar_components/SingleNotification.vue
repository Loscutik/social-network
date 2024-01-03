<script setup>
import { RouterLink } from 'vue-router';
import { followersComponent } from '../../../js_modules/reactive_elements/followerComponent';
import { routerParams } from '../../../js_modules/models/routeParamModel';
    
    const props = defineProps({
        notification: Object
    })

    const notificationID = props.notification.id
    function acceptFollow() {
        followersComponent.value.acceptFollowRequest({id: notificationID, userID: props.notification.fromUserId.String} )
    }
    function declineFollow() {
        followersComponent.value.declineFollowRequest({id: notificationID, userID: props.notification.fromUserId.String})
    }
</script>



<template>
    <div v-if="notification.type == 'follow request'" class="flex flex-col">
        <RouterLink :to="new routerParams('profile', notification.fromUserId.String)">{{ notification.body }}</RouterLink>
        <div class="flex-row">
            <button class="text-center font-bold gradient-animation rounded cursor-pointer text-white" @click="acceptFollow">Accept</button>
            <button @click="declineFollow">Decline</button>
        </div>
    </div>
    <div v-else-if="notification.type == 'group invite'" class="flex flex-col">
        <RouterLink :to="new routerParams('profile', notification.fromUserId.String)">{{ notification.body }}</RouterLink>
        <div class="flex-row">
            <button class="text-center font-bold gradient-animation rounded cursor-pointer text-white" @click="acceptFollow">Accept</button>
            <button @click="declineFollow">Decline</button>
        </div>
    </div>
    <div v-else>
        <p>{{ notification.body }}</p>
    </div>
    
</template>

<style scoped>
</style>