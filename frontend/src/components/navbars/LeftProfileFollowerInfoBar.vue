<script setup>
import { onMounted, ref } from 'vue';
import { routerParams } from '../../js_modules/models/routeParamModel';
import { followersComponent } from '../../js_modules/reactive_elements/followerComponent'
import { useRoute } from 'vue-router';
import ListLinkElement from './navbar_components/ListLinkElement.vue';
onMounted(() => {
})
</script>

<template>
        <div class="sideBar groups">
        <div class="bg-[#ffffff]">
        <div v-if="followersComponent.displayFollowBar=='followers'">
            <div class="flex bg-[#4a1eb3] items-center shadow-md pl-4 font-merriweather text-white h-12">
                        <p class="font-medium">Followers</p>
                    </div>
                    <ul class="p-3 overflow-y-auto h-screen">
                        <li v-for="follower in followersComponent.followers" class="flex mb-2 items-center chatlist cursor-pointer">
                            <ListLinkElement :link-location="'profile'" :link-name="follower.userName" :link-param="follower.id"></ListLinkElement>
                        </li>
                    </ul>
        </div>
        <div v-else-if="followersComponent.displayFollowBar=='following'">
            <div class="flex bg-[#4a1eb3] items-center shadow-md pl-4 font-merriweather text-white h-12">
                        <p class="font-medium">Following</p>
                    </div>
                    <ul class="p-3 overflow-y-auto h-screen">
                        <li v-for="follower in followersComponent.following" class="flex mb-2 items-center chatlist cursor-pointer">
                            <ListLinkElement :link-location="'profile'" :link-name="follower.userName" :link-param="follower.id"></ListLinkElement>
                        </li>
                    </ul>
        </div>
        </div>
        </div>
</template>
