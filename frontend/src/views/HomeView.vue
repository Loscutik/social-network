<script setup>
  import { onMounted, ref, watch } from 'vue';
  import ws from "../js_modules/ws";
  import NewPostBox from '../components/posts/NewPostBox.vue';
  import Navbar from "../components/navbars/Navbar.vue";
  //import ChatButton from "../components/chat/ChatButton.vue";
  import Chat from "../components/chat/Chat.vue";
  import Chatlist from "../components/chat/Chatlist.vue";
  import LeftInfoBar from '../components/navbars/LeftMainPageInfoBar.vue';
  import { useRoute } from 'vue-router';
  import { postsComponent } from '../js_modules/reactive_elements/postComponent';
  import { chatComponent } from '../js_modules/reactive_elements/chatComponent';
  import PostList from '../components/posts/PostList.vue';
  import { atBottom, scrollAtBottomListener } from '../js_modules/helpers/scrollListener';
  const route = useRoute().params.id // the current id of the route
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again
  function getNewPosts() { // have this activate when at the bottom of posts
    postsComponent.value.getMainPosts(offset.value)
  }
  function loadPageInfo() {
    getNewPosts()
    scrollAtBottomListener()
  }
  
  watch(() => atBottom.value, scrolledBottom => {
    if (scrolledBottom) {
      offset.value+=10
      getNewPosts()
    }
  })
  
  onMounted(() => {
    ws.loadPageAfterWsOpen(loadPageInfo)
  })
  

  function onScroll ({ target: { scrollTop, clientHeight, scrollHeight }}) {
    console.log(target)
      if (scrollTop + clientHeight >= scrollHeight) {
        console.log("jeees")
      }
    }
  const newPostText="Add new post"

  const openChatWindow = (userID, recipientID) => {
      chatComponent.value.openChatWindow(userID, recipientID);
    };
  
</script>

<template>
  <div class="page-content bg-[#faf7f2] grid grid-cols-10" @scroll="onScroll">
      <Navbar class="col-span-10"></Navbar>
      <LeftInfoBar class="col-span-2"></LeftInfoBar>
      <div id="postArea" class="col-span-6 content-center items-center mt-16" >
        <NewPostBox :new-post-text="newPostText"/>
        <PostList></PostList>
      </div>
      <Chatlist @open-chat-window="openChatWindow"></Chatlist>
      <Chat v-if="chatComponent.isChatOpen"></Chat>
  </div>
</template>