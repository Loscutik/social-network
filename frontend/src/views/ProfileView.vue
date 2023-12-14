<script setup>
    import Navbar from '../components/Navbar.vue';
    import Post from '../components/PostBox.vue';
    import ChatButton from "../components/ChatButton.vue";
    import Chat from "../components/Chat.vue"; 
    import { ref } from 'vue';
    import { getAllPosts } from '../jsModules/requests.js';
    import LeftProfileFollowerInfoBar from '../components/LeftProfileFollowerInfoBar.vue';
    const posts = ref([])
    getAllPosts().then(result => {
        posts.value = result
        console.log(posts.value)
    })
</script>

<template>
    <div class="main flex flex-col">
    <Navbar></Navbar>

    <div class="flex flex-row bg-blue-100">

      <LeftProfileFollowerInfoBar></LeftProfileFollowerInfoBar>

      <div id="pageInfo" class="content-center flex flex-col">

      <div class="posts items-center mr-3 text-sm text-gray-900 dark:text-white">
      <Post v-for="post in posts" :key="post.id" :title="post.title" :body="post.body" :userName="post.userName" :postID="post.id" :comments="[]" :posts="posts"/>
      </div>
    </div>

    <ChatButton @open-chat="openChatWindow"/>
      <Chat v-if="isChatOpen"/>
      </div>
  </div>
</template>