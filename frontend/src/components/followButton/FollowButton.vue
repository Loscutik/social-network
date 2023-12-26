<script setup>
    import { onMounted } from 'vue';
    import { followersComponent } from '../../js_modules/reactive_elements/followerComponent';
    import { currentUser } from '../../js_modules/reactive_elements/userComponent';

    const route = useRoute().params.id
    function followUser() {
        followersComponent.value.followUser(route)
    }
    onMounted({

    })
</script>

<template>
    <div v-if="currentUser.userInfo.id != route">
        <button v-if="followersComponent.followStatus='Following'">Following</button>
        <button v-else-if="followersComponent.followStatus='Requested'">Requested</button>
        <button v-else @click="followUser">Follow</button>
    </div>
</template>