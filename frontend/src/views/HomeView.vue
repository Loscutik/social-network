<script setup>
  import { ref } from 'vue';
  import { wsRequest } from '../js_modules/ws_requests/wsReqModel';
  import ws from "../js_modules/ws";
  import { postsComponent, chatComponent } from '../js_modules/reactiveElements';
import Post from '../components/posts/PostBox.vue';
import NewPostBox from '../components/posts/NewPostBox.vue';
import Navbar from "../components/navbars/Navbar.vue";
import ChatButton from "../components/chat/ChatButton.vue";
import Chat from "../components/chat/Chat.vue";
import LeftInfoBar from '../components/navbars/LeftMainPageInfoBar.vue';
import { useRoute } from 'vue-router';

const route = useRoute().params.id // the current id of the route
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again
  function getNewPosts() { // have this activate when at the bottom of posts
    wsRequest("postsPortion", offset.value) // send ws message to get all posts
  }
  const newPostText="New Post"


  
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

    <ChatButton @open-chat="chatComponent.openChatWindow"/>
    <Chat v-if="chatComponent.isChatOpen"/>
    
  </div>
</template>

<style scoped>
</style>