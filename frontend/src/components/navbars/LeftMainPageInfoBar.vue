<script setup>
import { onMounted, watch } from 'vue';
import { routerParams } from '../../js_modules/models/routeParamModel';
import { groupListComponent } from '../../js_modules/reactive_elements/groupsComponent';
import { currentUser } from '../../js_modules/reactive_elements/userComponent';

watch(() => currentUser.value.userInfo.id, userID => {
    console.log("user loaded, ", userID)
    groupListComponent.value.getGroups(userID)
})
onMounted(() => {
    if (currentUser.value.loaded) {
        groupListComponent.value.getGroups(currentUser.value.userInfo.id)
    }
})
</script>

<template>
    <div class="sideBar groups">
        <div v-for="group in groupListComponent.groups" :key="group.id">
        <router-link :to="new routerParams('groups', group.id)" class="cursor-pointer text-black">
            <p>{{ group.name }}</p>
        </router-link>
        </div>
    </div>
</template>