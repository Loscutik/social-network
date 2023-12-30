<script setup>
    import { onMounted } from 'vue';
    import { followersComponent } from '../../js_modules/reactive_elements/followerComponent';
    import { currentUser } from '../../js_modules/reactive_elements/userComponent';
    import { useRoute } from 'vue-router';
    const route = useRoute().params.id
</script>

<template>
    <div v-if="currentUser.userInfo.id != route">
        <button v-if="followersComponent.followStatus=='Following'" @click="followersComponent.unFollowUser(route)">Unfollow</button>
        <button v-else-if="followersComponent.followStatus=='Requested'">Requested</button>
        <button v-else @click="followersComponent.value.followUser(route)">Follow</button>
    </div>
</template>