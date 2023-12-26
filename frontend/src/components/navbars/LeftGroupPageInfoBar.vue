<script setup>
import { routerParams } from '../../js_modules/models/routeParamModel';
import { groupMembersComponent } from '../../js_modules/reactive_elements/groupsComponent';
const fakeGroupMembers = {
  data:
    [
      { id: "1122334", userName: "aiiii" },
      { id: "1122yrety", userName: "aooooo" },
      { id: "112erty", userName: "auuuu" },
      { id: "112wert", userName: "aeeeee" },
    ]
};
groupMembersComponent.value.renderMembers(fakeGroupMembers)
</script>

<template>
  <div class="sideBar members block fixed left-0 top-0 h-full">
    <div class="bg-[#ffffff]">
        <div class="flex bg-[#4a1eb3] items-center shadow-md font-merriweather text-white h-12">
          <router-link to="/"><i class="material-icons mt-1 ml-2" title="Back">arrow_back</i></router-link><p class="font-medium pt-1 pl-3">Group Name</p>
        </div>
        <div class="flex bg-[#423955] items-center shadow-md pl-4 font-merriweather text-white h-12">
              <p class="font-medium">Administrators</p>
        </div>
          <ul class="p-3 overflow-y-auto h-screen">
    <li v-for="member in groupMembersComponent.members" :key="member.id" class="flex mb-2 items-center chatlist cursor-pointer">
      <router-link :to="new routerParams('profile', member.id)" class="flex cursor-pointer text-black">
        <img src="/favicon.ico" class="mr-2 h-8 w-8 rounded-full"/>
        <p class="text-sm font-medium pt-1.5">{{ member.userName }}</p>
      </router-link>
    </li>
    </ul>
    </div>
  </div>
</template>