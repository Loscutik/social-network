<script setup>
  import Navbar from "../components/navbars/Navbar.vue";
  import LeftProfileFollowerInfoBar from '../components/navbars/LeftProfileFollowerInfoBar.vue';
  import ws from '../js_modules/ws';
  import { onMounted, ref } from 'vue';
  import { useRoute } from 'vue-router';
import { postsComponent } from '../js_modules/reactive_elements/postComponent';
import { followersComponent } from '../js_modules/reactive_elements/followerComponent'
import { currentUser } from '../js_modules/reactive_elements/userComponent';
import Chatlist from '../components/chat/Chatlist.vue';
import PostList from '../components/posts/PostList.vue';

  const route = useRoute().params.id
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again
  function getNewPosts() { // have this activate when at the bottom of posts
    //TODO: get posts only by current user
    postsComponent.value.getUserPosts(route, offset.value)
  }
  ws.connection.addEventListener("open", (event) => {
      getNewPosts()
    });
  onMounted(()  => {
    if (ws.connection.readyState == 1) {
      getNewPosts()
    }
  })
  function followUser() {
    followersComponent.value.followUser(route)
  }
</script>

<template>
    <div class="main flex flex-col">
    <Navbar></Navbar>

    <div class="flex flex-row bg-blue-100">

      <LeftProfileFollowerInfoBar></LeftProfileFollowerInfoBar>

      <div id="pageInfo" class="content-center flex flex-col">
        
        <button :key="route" v-if="currentUser.userInfo.id != route" @click="followUser">Follow User</button>
        <PostList></PostList>
    </div>
      <Chatlist class="col-span-2"></Chatlist>
      <!-- <ChatButton @open-chat="chatComponent.openChatWindow"/>
        <Chat v-if="chatComponent.isChatOpen"/> -->
    </div>
  </div>
</template>