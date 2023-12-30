<script setup>
    import { onMounted } from 'vue';
    import { followersComponent } from '../../js_modules/reactive_elements/followerComponent';
    import { currentUser } from '../../js_modules/reactive_elements/userComponent';
    import { useRoute } from 'vue-router';
    const route = useRoute().params.id
    function followUser() {
        followersComponent.value.followUser(route)
    }
    function unfollowUser() {

    }


</script>

<template>
    <div v-if="currentUser.userInfo.id != route">
        <button v-if="followersComponent.followStatus='Following'" class="gradient-animation text-white ml-60 h-12 pl-12 pr-12 rounded-full">Following</button>
        <button v-else-if="followersComponent.followStatus='Requested'" class="gradient-animation">Requested</button>
        <button v-else @click="followUser" class="gradient-animation">Follow</button>
    </div>
</template>