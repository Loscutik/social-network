<script setup>
    import { onMounted } from 'vue';
    import { followersComponent } from '../../js_modules/reactive_elements/followerComponent';
    import { currentUser } from '../../js_modules/reactive_elements/userComponent';
    import { useRoute } from 'vue-router';
import ws from '../../js_modules/ws';
    const route = useRoute().params.id
    function loadFollowerStatus() {
        followersComponent.value.getFollowStatus(route)
    }
    ws.loadPageAfterWsOpen(loadFollowerStatus)
</script>

<template>
    
       <!--  mustkass -->
        <button v-if="followersComponent.followStatus=='Following'" class="gradient-animation text-white ml-60 h-12 pl-12 pr-12 rounded-full" @click="followersComponent.unFollowUser(route)">
            Unfollow
        </button>
        <button v-else-if="followersComponent.followStatus=='Requested'" class="gradient-animation text-white ml-60 h-12 pl-12 pr-12 rounded-full">
            Requested
        </button>
        <button v-else @click="followersComponent.followUser(route)" class="gradient-animation text-white ml-60 h-12 pl-12 pr-12 rounded-full">
        Follow
        </button>
</template>