<script setup>
import { routerParams } from '../../js_modules/models/routeParamModel';
import { groupMembersComponent } from '../../js_modules/reactive_elements/groupsComponent';
import ListLinkElement from './navbar_components/ListLinkElement.vue';
import { groupInfoComponent } from '../../js_modules/reactive_elements/groupsComponent';
import AddGroupMemberSearch from '../../components/search/AddGroupMemberSearch.vue';
import LeaveGroupButton from '../../components/buttons/LeaveGroupButton.vue';
import {verifyComponent} from '../../js_modules/reactive_elements/verifyPageView'

function eventlistoc() {
  var eventList = document.getElementById("eventlist");
  if (eventList.style.display === 'block' || eventList.style.display === '') {
    eventList.style.display = 'none';
  } else {
    eventList.style.display = 'block';
  }
}
function aboutlistoc() {
  var eventList = document.getElementById("groupabout");
  if (eventList.style.display === 'block' || eventList.style.display === '') {
    eventList.style.display = 'none';
  } else {
    eventList.style.display = 'block';
  }
}

function adminlistoc() {
  var eventList = document.getElementById("adminlist");
  if (eventList.style.display === 'block' || eventList.style.display === '') {
    eventList.style.display = 'none';
  } else {
    eventList.style.display = 'block';
  }
}

function openeventform() {
  var eventList = document.getElementById("addeventform");
  if (eventList.style.display === 'block' || eventList.style.display === '') {
    eventList.style.display = 'none';
  } else {
    eventList.style.display = 'block';
  }
}
</script>

<template>
  <div class="sideBar overflow-auto members block fixed left-0 top-0 h-screen">
    <div class="bg-[#ffffff]">
        <div class="flex bg-[#4a1eb3] items-center shadow-md font-merriweather text-white h-12">
          <router-link to="/"><i class="material-icons mt-1 ml-2" title="Back">arrow_back</i></router-link><p class="font-medium pt-1 pl-3">Group Name</p>
        </div>
        <div @click="aboutlistoc()" class="flex bg-[#3b188f] cursor-pointer items-center shadow-md pl-2 font-merriweather text-white h-12">
          <i class="material-icons mr-4" title="Information">info</i>      
          <p class="font-medium">Information</p>
        </div>
        <div id="groupabout" :style="{ display: 'none' }" class="h-content bg-white p-4 text-black"> <!-- About the group-->
            <p class="font-bold mb-2">About us:</p>
            <p class="border-2 w-48 rounded border-purple-800 p-4">{{ groupInfoComponent.groupInfo.description }}</p>
          
            <div class="mt-8" v-if="verifyComponent.verified">
            <AddGroupMemberSearch></AddGroupMemberSearch>
            <p class="font-bold mt-8">Leave group:</p>
            <LeaveGroupButton :group-i-d="groupID"></LeaveGroupButton>
          </div>
        </div>
        <div @click="eventlistoc()" class="flex bg-[#2c126b] cursor-pointer items-center shadow-md pl-2 font-merriweather text-white h-12">
          <i class="material-icons mr-4" title="Event">event</i>    
          <p class="font-medium">Events</p>
        </div>
              <ul id="eventlist" :style="{ display: 'none' }" class="p-3 block"> <!-- REPLACE WITH ACTUAL GROUP EVENT LIST-->
                <button @click="openeventform()" class="hoverButton gradient-animation mt-2 w-48 mb-4 pt-2 pb-2 text-center text-white font-bold rounded">Add an event</button>
                  <li v-for="(member,index) in groupMembersComponent.members" :key="member.id" class="flex mb-2 items-center chatlist cursor-pointer">
                  <ListLinkElement :link-location="'profile'" :link-name="member.userName" :link-param="member.id"></ListLinkElement>
                  </li>
        </ul> <!-- END OF GROUP EVENT LIST-->
        <div @click="adminlistoc()" class="flex bg-[#1e0c48] cursor-pointer items-center shadow-md pl-2 font-merriweather text-white h-12">
          <i class="material-icons mr-4" title="Administration">person</i>     
          <p class="font-medium">Administrators</p>
        </div>
        <ul id="adminlist" :style="{ display: 'none' }" class="p-3 h-content">
          <li v-for="(member,index) in groupMembersComponent.members" :key="member.id" class="flex mb-2 items-center chatlist cursor-pointer">
            <ListLinkElement :link-location="'profile'" :link-name="member.userName" :link-param="member.id"></ListLinkElement>
          </li>
        </ul>
        <div class="mb-20">
          <!--A technical div to make overflow scrolling look better-->
        </div>
    </div>
  </div>
</template>

<style scoped>
</style>