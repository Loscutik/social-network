<script setup>
import { onMounted, ref } from 'vue';
import { routerParams } from '../../js_modules/models/routeParamModel';
import { followersComponent } from '../../js_modules/reactive_elements/followerComponent'
import { useRoute } from 'vue-router';

onMounted(() => {
})
const fakeFollowers = {
    data: 
        [
            { id: "1122334", userName: "aiiii" },
            { id: "1122yrety", userName: "aooooo" },
            { id: "112erty", userName: "auuuu" },
            { id: "112wert", userName: "aeeeee" },
]} ;
//followersComponent.value.renderFollowers(fakeFollowers)
</script>

<template>
        <div class="sideBar groups">
        <div class="bg-[#ffffff]">
        <div class="flex bg-[#4a1eb3] items-center shadow-md pl-4 font-merriweather text-white h-12">
              <p class="font-medium">Followers</p>
          </div>
          <ul class="p-3 overflow-y-auto h-screen">
            <li v-for="follower in followersComponent.followers" class="flex mb-2 items-center chatlist cursor-pointer">
                <router-link :to="new routerParams('profile', follower.id)" class="flex cursor-pointer text-black">
                    <img src="/favicon.ico" class="mr-2 h-8 w-8 rounded-full"/> <!-- Replace with actual follower avatar -->
                    <p class="text-sm font-medium pt-1.5">{{ follower.userName }}</p></router-link>
            </li>
        </ul>
        </div>
        </div>
</template>
