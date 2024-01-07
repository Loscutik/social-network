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
    <div class="flex flex-row bg-[#faf7f2] mt-16">
    
      
      <div id="allPostData" class="content-center flex flex-col">
        <span class="centerContent">Event title: {{ eventInfo.info.title }}</span>
        <span class="centerContent">Event description: {{ eventInfo.info.description }}</span>

        <span class="centerContent">Event date: {{ eventInfo.info.dateEvent }}</span>
        <button @click="eventsRender.displayEventGoing">Going: ({{ eventInfo.going.length }})</button>
        <button @click="eventsRender.displayEventNotGoing">Not going: ({{ eventInfo.notGoing.length }})</button>
        <button @click="eventsComponent.goingToEvent(eventID)" :class="buttonStyle">I'm going to the event</button>
        <button @click="eventsComponent.noyGoingToEvent(eventID)" :class="buttonStyle">I'm not going to the event</button>
      </div>
    </div>
    <Chatlist></Chatlist>
    <!-- <ChatButton @open-chat="chatComponent.openChatWindow"/>
    <Chat v-if="chatComponent.isChatOpen"/> -->

  </div>
    
    
</template>