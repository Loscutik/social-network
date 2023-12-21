<script setup>
  import { onMounted, ref } from 'vue';
  import { wsRequest } from '../js_modules/ws_requests/wsReqModel';
  import ws from "../js_modules/ws";
  import { postsComponent, chatComponent } from '../js_modules/reactiveElements';
import Post from '../components/posts/PostBox.vue';
import NewPostBox from '../components/posts/NewPostBox.vue';
import Navbar from "../components/navbars/Navbar.vue";
//import ChatButton from "../components/chat/ChatButton.vue";
//import Chat from "../components/chat/Chat.vue";
import Chatlist from "../components/chat/Chatlist.vue";
import LeftInfoBar from '../components/navbars/LeftMainPageInfoBar.vue';
import { useRoute } from 'vue-router';

const route = useRoute().params.id // the current id of the route
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again
  function getNewPosts() { // have this activate when at the bottom of posts
    wsRequest("postsPortion", offset.value) // send ws message to get all posts
  }
  const newPostText="New Post"

  ws.connection.addEventListener("open", (event) => {
      getNewPosts()
    });
    
  onMounted(hook  => {
    if (ws.connection.readyState == 1) {
      getNewPosts()
    }
    
  })
  // add check if websocket is loaded
  
</script>

<template>
  <Navbar></Navbar>
  <div class="main">
    <div class="page-content bg-blue-200 flex flex-row">

      <LeftInfoBar class="w-1/6"></LeftInfoBar>

      <div id="pageInfo" class="content-center items-center w-4/6">
    
        <NewPostBox :new-post-text="newPostText"/>

        <div class="posts items-center text-sm text-gray-900 dark:text-white">
          <Post v-for="post in postsComponent.posts" :key="post.id" :title="post.theme" :body="post.content.text" :userName="post.content.userName" :postID="post.id" :comments="[]"/>
        </div>
      
      </div>

      <Chatlist class="w-1/6"/>
    </div>

    <!--<Chatlist/> -->
    <!-- <ChatButton @open-chat="chatComponent.openChatWindow"/> -->
    <!-- <Chat v-if="chatComponent.isChatOpen"/> -->
  
  </div>
</template>