<script setup>
  import Post from '../components/PostBox.vue';
  import Navbar from "../components/Navbar.vue";
  import ChatButton from "../components/ChatButton.vue";
  import Chat from "../components/Chat.vue"; 
  import { ref } from 'vue';
  import CreatePostBox from '../components/CreatePostBox.vue';
  import { getAllPosts } from '../jsModules/requests.js';
  import LeftInfoBar from '../components/LeftMainPageInfoBar.vue';
  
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