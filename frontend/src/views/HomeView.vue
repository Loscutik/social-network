<script setup>
  import Post from '../components/PostBox.vue';
  import Navbar from "../components/Navbar.vue";
  import ChatButton from "../components/ChatButton.vue";
  import Chat from "../components/Chat.vue"; 
  import { ref } from 'vue';
  import CreatePostBox from '../components/CreatePostBox.vue';
  import LeftInfoBar from '../components/LeftMainPageInfoBar.vue';
  import getAllPosts from '../js_modules/ws_requests/getAllPosts';
  import ws from "../js_modules/ws";
  
  function getNewPosts() { // have this activate when at the bottom of posts
    getAllPosts(offset.value) // send ws message to get all posts
  }
  const isChatOpen = ref(false); // Add isChatOpen ref
  const openChatWindow = () => { // Method to open the chat window
    isChatOpen.value = true;
  };
  const newPostText="New Post"


  const posts = ref([])
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again

  // add check if websocket is loaded
  ws.connection.addEventListener("open", (event) => {
    getNewPosts()
  });

  
  
  // then have the handler function add all posts into posts.value

</script>

<script>
  export function renderPosts(data) { // doesn't work with reactive stuff, need to rework it into script setup
      console.log("post data in homeview", data)
    }
</script>

<template>
  <div class="main flex flex-col">
    <Navbar></Navbar>

    <div class="flex flex-row bg-blue-100">
      <LeftInfoBar></LeftInfoBar>

      <div id="pageInfo" class="content-center flex flex-col">
    
        <CreatePostBox :posts="posts" :new-post-text="newPostText"/>

        <div class="posts items-center mr-3 text-sm text-gray-900 dark:text-white">
        <Post v-for="post in posts" :key="post.id" :title="post.title" :body="post.body" :userName="post.userName" :postID="post.id" :comments="[]" :posts="posts"/>
        </div>
      
      </div>
    </div>

    <ChatButton @open-chat="openChatWindow"/>
    <Chat v-if="isChatOpen"/>
    
  </div>
</template>

<style scoped>
</style>