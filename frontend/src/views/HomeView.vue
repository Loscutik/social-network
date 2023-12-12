<script setup>
  import Post from '../components/PostBox.vue';
  import Navbar from "../components/Navbar.vue";
  import ChatButton from "../components/ChatButton.vue";
  import Chat from "../components/Chat.vue"; 
  import { ref } from 'vue';
  import CreatePostBox from '../components/CreatePostBox.vue';
  import { getAllPosts } from '../jsModules/requests.js';
  import LeftInfoBar from '../components/LeftInfoBar.vue';
  
  const posts = ref([])
  getAllPosts().then(result => {
    posts.value = result
    console.log(posts.value)
  })
  
  const isChatOpen = ref(false); // Add isChatOpen ref
  const openChatWindow = () => { // Method to open the chat window
    isChatOpen.value = true;
  };
  const newPostText="New Post"
</script>
<template>
  <div class="main flex flex-col">
    <Navbar></Navbar>

    <LeftInfoBar></LeftInfoBar>
    <div id="homePage" class="content-center bg-blue-100 flex flex-col">
    
    <CreatePostBox :posts="posts" :new-post-text="newPostText"/>

    <div class="posts items-center mr-3 text-sm text-gray-900 dark:text-white">
    <Post v-for="post in posts" :key="post.id" :title="post.title" :body="post.body" :userName="post.userName" :postID="post.id" :comments="[]" :posts="posts"/>
    </div>
    
    <ChatButton @open-chat="openChatWindow"/>
    <Chat v-if="isChatOpen"/>
    </div>
  </div>
  
</template>

<style scoped>
</style>