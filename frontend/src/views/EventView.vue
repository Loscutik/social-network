<script setup>

import { watch } from 'vue';
import Navbar from '../components/navbars/Navbar.vue';
import ws from '../js_modules/ws';
import { verifyComponent } from '../js_modules/reactive_elements/verifyPageView';
import Chatlist from '../components/chat/Chatlist.vue';
import LeftEventPageInfoBar from '../components/navbars/LeftEventPageInfoBar.vue';
import { eventInfo } from '../js_modules/reactive_elements/eventsComponent';
import { eventsRender } from '../js_modules/reactive_elements/external_view_refs/viewRender';
import { eventsComponent } from '../js_modules/reactive_elements/eventsComponent';
import { useRoute } from 'vue-router';
import { buttonStyle } from '../js_modules/consts';


const eventID = useRoute().params.id
function loadPageData() {
    eventsComponent.value.getEventInfo(eventID)
}


/*function initialVerify() { // verify the user is in the group
    verifyComponent.value.verifyGroupView(groupID) // get group id from the event
  }
   watch(()=> verifyComponent.value.finishedVerification, verify => {
    if (verifyComponent.value.verified) {
      ws.loadPageAfterWsOpen(loadPageData)
    }
  }) */

  ws.loadPageAfterWsOpen(loadPageData)
</script>

<template>
    <div id="mainPage" class="content-center flex flex-col bg-[#faf7f2] h-screen">

    <Navbar></Navbar>
    <LeftEventPageInfoBar/>
    <div class="bg-[#faf7f2] mt-16">
    
      
      <div id="allPostData" class="flex flex-col centerContent p-16 border border-gray-200 rounded bg-[#ffffff]">
        <span class="">Event title: {{ eventInfo.info.title }}</span>
        <span class="">Event description: {{ eventInfo.info.description }}</span>

        <span class="">Event date: {{ eventInfo.info.dateEvent }}</span>
        <div class="flex flex-row">
          <button class="hoverButton border shadow-md border-gray-500 m-4 w-52 pl-12 pr-12 pt-2 pb-2 text-gray-500 font-bold rounded" @click="eventsRender.displayEventGoing">Going: ({{ eventInfo.going.length }})</button>
          <button class="hoverButton border shadow-md border-gray-500 m-4 w-52 pl-12 pr-12 pt-2 pb-2 text-gray-500 font-bold rounded" @click="eventsRender.displayEventNotGoing">Not going: ({{ eventInfo.notGoing.length }})</button>
        </div>
        <div class="flex flex-row">
          <button @click="eventsComponent.goingToEvent(eventID)" :class="'hoverButton gradient-animation m-4 w-52 pl-12 pr-12 pt-2 pb-2 text-white font-bold rounded'">I'm going</button>
          <button @click="eventsComponent.noyGoingToEvent(eventID)" :class="'hoverButton gradient-animation m-4 w-52 pl-12 pr-12 pt-2 pb-2 text-white font-bold rounded'">I'm not going</button>
        </div>
      </div>
    </div>
    <Chatlist></Chatlist>
    <!-- <ChatButton @open-chat="chatComponent.openChatWindow"/>
    <Chat v-if="chatComponent.isChatOpen"/> -->

  </div>
    
    
</template>