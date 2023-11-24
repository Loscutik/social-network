<script setup>
  import Post from '../components/Post.vue';
  import Navbar from "../components/Navbar.vue";
  import ChatButton from "../components/ChatButton.vue";
  import Chat from "../components/Chat.vue"; 
  import { ref } from 'vue';
import CreatePostBox from '../components/CreatePostBox.vue';

  const isChatOpen = ref(false); // Add isChatOpen ref

  // Method to open the chat window
  const openChatWindow = () => {
    isChatOpen.value = true;
  };
</script>
  
<script>/*
  const posts = await fetchUserPosts()
  console.log(posts)*/
</script>

<template>
  <div id="mainPage" class="content-center bg-purple content-around">
    <Navbar></Navbar>
    <!--<Suspense>
      <h1>{{ posts.PostBody  }}</h1>
    </Suspense>-->
    <CreatePostBox></CreatePostBox>
    <Post/>
    <ChatButton @open-chat="openChatWindow"/>
    <Chat v-if="isChatOpen"/>
  </div>
</template>

<style scoped>
  #mainPage { /* maybe change later with tailwindCSS */
    display: flex;
    flex-direction: column;
  }
</style>