<script setup>
import Post from '../components/posts/PostBox.vue';
import Navbar from "../components/navbars/Navbar.vue";
import ChatButton from "../components/chat/ChatButton.vue";
import Chat from "../components/chat/Chat.vue";
    import LeftProfileFollowerInfoBar from '../components/navbars/LeftProfileFollowerInfoBar.vue';
    import { postsComponent } from '../js_modules/reactiveElements';
</script>

<template>
    <div class="main flex flex-col">
    <Navbar></Navbar>

    <div class="flex flex-row bg-blue-100">

      <LeftProfileFollowerInfoBar></LeftProfileFollowerInfoBar>

      <div id="pageInfo" class="content-center flex flex-col">

        <div class="posts items-center mr-3 text-sm text-gray-900 dark:text-white">
        <Post v-for="post in postsComponent.posts" :key="post.id" :title="post.theme" :body="post.content.text" :userName="post.userName" :postID="post.id" :comments="[]" :posts="postsComponent.posts"/>
        </div>
    </div>

    <ChatButton @open-chat="openChatWindow"/>
      <Chat v-if="isChatOpen"/>
      </div>
  </div>
</template>