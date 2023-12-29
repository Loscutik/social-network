<script setup>
import Navbar from "../components/navbars/Navbar.vue";
import { onMounted } from 'vue';
import ws from '../js_modules/ws';
import { useRoute } from 'vue-router';
import Chatlist from '../components/chat/Chatlist.vue';
import LeftMainPageInfoBar from '../components/navbars/LeftMainPageInfoBar.vue';
import { searchComponent } from '../js_modules/reactive_elements/searchComponent';
import SearchResultList from '../components/search/SearchResultList.vue';
  const searchQuery = useRoute().params.id // the current group id of the route

  function loadPageData() {
    searchComponent.value.getSearchResults(searchQuery)
      //console.log("query: ",searchQuery)
  }
  onMounted(()  => {
    ws.loadPageAfterWsOpen(loadPageData)
  })
  
</script>

<template>
  <div id="mainPage" class="content-center flex flex-col bg-[#faf7f2] h-screen">

    <Navbar></Navbar>
    <LeftMainPageInfoBar></LeftMainPageInfoBar>
    <SearchResultList></SearchResultList>
    <Chatlist></Chatlist>
    <!-- <ChatButton @open-chat="chatComponent.openChatWindow"/>
    <Chat v-if="chatComponent.isChatOpen"/> -->

  </div>
</template>