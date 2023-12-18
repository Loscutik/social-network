<script setup>
  import Post from '../components/PostBox.vue';
  import Navbar from "../components/Navbar.vue";
  import ChatButton from "../components/ChatButton.vue";
  import Chat from "../components/Chat.vue"; 
  import { ref } from 'vue';
  import NewPostBox from '../components/NewPostBox.vue';
  import LeftInfoBar from '../components/LeftMainPageInfoBar.vue';
  import { wsRequest } from '../js_modules/ws_requests/wsReqModel';
  import ws from "../js_modules/ws";
  import { postsComponent } from '../js_modules/reactiveElements';
  
  function getNewPosts() { // have this activate when at the bottom of posts
    wsRequest("postsPortion", offset.value) // send ws message to get all posts
  }
  const isChatOpen = ref(false); // Add isChatOpen ref
  const openChatWindow = () => { // Method to open the chat window
    isChatOpen.value = true;
  };
  const newPostText="New Post"


  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again

  // add check if websocket is loaded
  ws.connection.addEventListener("open", (event) => {
    getNewPosts()
  });
</script>

<template>
  <div class="main flex flex-col">
    <Navbar></Navbar>

    <div class="flex flex-row bg-blue-100">
      <LeftInfoBar></LeftInfoBar>

      <div id="pageInfo" class="content-center flex flex-col">
    
        <NewPostBox :new-post-text="newPostText"/>

        <div class="posts items-center mr-3 text-sm text-gray-900 dark:text-white">
        <Post v-for="post in postsComponent.posts" :key="post.id" :title="post.theme" :body="post.content.text" :userName="post.content.userName" :postID="post.id" :comments="[]"/>
        </div>
      
      </div>
    </div>

    <ChatButton @open-chat="openChatWindow"/>
    <Chat v-if="isChatOpen"/>
    
  </div>
</template>

<style scoped>
</style>