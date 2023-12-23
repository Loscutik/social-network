<script setup>
  import Post from '../components/posts/PostBox.vue';
  import Navbar from "../components/navbars/Navbar.vue";
  import ChatButton from "../components/chat/ChatButton.vue";
  import Chat from "../components/chat/Chat.vue";
  import LeftProfileFollowerInfoBar from '../components/navbars/LeftProfileFollowerInfoBar.vue';
  import { chatComponent, postsComponent } from '../js_modules/reactiveElements';
  import ws from '../js_modules/ws';
  import { onMounted, ref } from 'vue';
  import { useRoute } from 'vue-router';
import { currentUser } from '../js_modules/reactiveElements';
  const route = ref(useRoute().params.id)
  //const route =  // the current id of the route
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again
  function getNewPosts() { // have this activate when at the bottom of posts
    console.log(route.value)
    //TODO: get posts only by current user
    postsComponent.value.getUserPosts(route.value, offset.value)
  }

  ws.connection.addEventListener("open", (event) => {
      getNewPosts()
    });
  onMounted(hook  => {
    if (ws.connection.readyState == 1) {
      getNewPosts()
    }
  })
  function followUser() {
    currentUser.value.followUser(route.value)
  }
</script>

<template>
    <div class="main flex flex-col">
    <Navbar></Navbar>

    <div class="flex flex-row bg-blue-100">

      <LeftProfileFollowerInfoBar></LeftProfileFollowerInfoBar>

      <div id="pageInfo" class="content-center flex flex-col">
        
        <button :key="route" v-if="currentUser.userInfo.id != route" @click="followUser">Follow User</button>
        <div class="posts items-center mr-3 text-sm text-gray-900 dark:text-white">
        <Post v-for="post in postsComponent.posts" :key="post.id" :title="post.theme" :body="post.content.text" :userName="post.userName" :postID="post.id" :comments="[]" :posts="postsComponent.posts"/>
        </div>
    </div>

    <ChatButton @open-chat="chatComponent.openChatWindow"/>
      <Chat v-if="chatComponent.isChatOpen"/>
      </div>
  </div>
</template>