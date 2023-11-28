<script setup>
  import Post from '../components/PostBox.vue';
  import Navbar from "../components/Navbar.vue";
  import ChatButton from "../components/ChatButton.vue";
  import Chat from "../components/Chat.vue"; 
  import { ref } from 'vue';
  import CreatePostBox from '../components/CreatePostBox.vue';
  import { getAllPosts } from '../jsModules/requests.js';
  const isChatOpen = ref(false); // Add isChatOpen ref
  
  // Method to open the chat window
  const openChatWindow = () => {
    isChatOpen.value = true;
  };
</script>

<script>
const posts = await getAllPosts()
</script>

<template>
  <Navbar></Navbar>
  <div id="mainPage" class="content-center bg-purple-200 flex flex-col">
    
    <CreatePostBox></CreatePostBox>
      
      
      
      <Suspense>
        <Post v-for="post in posts" :key="post.PostID" :title="post.Title" :body="post.Body" :userName="post.UserName">
        </Post>
        
        <template #fallback>
          Loading...
        </template>
      </Suspense>
    
    <ChatButton @open-chat="openChatWindow"/>
    <Chat v-if="isChatOpen"/>
  </div>
</template>

<style scoped>
</style>