<script setup>
import { routerParams } from '../../js_modules/models/routeParamModel';
import { groupInfoComponent, groupMembersComponent } from '../../js_modules/reactive_elements/groupsComponent';
import ListLinkElement from './navbar_components/ListLinkElement.vue';

for (var member in groupInfoComponent.value.groupInfo) delete groupInfoComponent.value.groupInfo[member];
</script>

<template>
  <div class="sideBar members block fixed left-0 top-0 h-full">
    <div class="bg-[#ffffff]">
        <div class="flex bg-[#4a1eb3] items-center shadow-md font-merriweather text-white h-12">
          <router-link to="/"><i class="material-icons mt-1 ml-2" title="Back">arrow_back</i></router-link>
          <p class="font-medium pt-1 pl-3">{{groupInfoComponent.groupInfo.name}}</p>
        </div>
        <div class="flex bg-[#423955] items-center shadow-md pl-4 font-merriweather text-white h-12">
              <p class="font-medium">Members</p>
        </div>
        <ul class="p-3 overflow-y-auto h-screen">
          <li v-for="(member,index) in groupMembersComponent.members" :key="member.id" class="flex mb-2 items-center chatlist cursor-pointer">
            <ListLinkElement :link-location="'profile'" :link-name="member.userName" :link-param="member.id"></ListLinkElement>
          </li>
        </ul>
    </div>
  </div>
</template>

<style scoped>
</style>