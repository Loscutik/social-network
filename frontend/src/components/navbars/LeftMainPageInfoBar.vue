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
        <div class="bg-[#ffffff]">
        <div class="flex bg-[#4a1eb3] items-center shadow-md pl-4 font-merriweather text-white h-12">
              <p class="font-medium">My groups</p>
          </div>
          <ul class="p-3 overflow-y-auto h-screen">
        <li v-for="group in groupListComponent.groups" :key="group.id" class="flex mb-2 items-center chatlist cursor-pointer">
        <router-link :to="new routerParams('groups', group.id)" class="flex cursor-pointer text-black">
            <img src="/favicon.ico" class="mr-2 h-8 w-8 rounded-full"/>
            <p class="text-sm font-medium pt-1.5">{{ group.name }}</p>
        </router-link>
    </li>
    </ul>
    </div>
    </div>
</template>