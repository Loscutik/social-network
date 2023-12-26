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
    <div v-for="member in groupMembersComponent.members" :key="member.id">
      <router-link :to="new routerParams('profile', member.id)" class="m-2 text-black no-underline cursor-pointer">
        <p>{{ member.userName }}</p>
      </router-link>
    </div>
  </div>
</template>