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
  <div class="main bg-[#faf7f2] flex flex-col">
  <Navbar></Navbar>
  <Chatlist></Chatlist>
  <LeftProfileFollowerInfoBar></LeftProfileFollowerInfoBar>
    <div id="pageInfo" class="centerContent flex flex-col bg-blue-100 rounded mt-16 w-20 h-100">
      <div class="flex flex-col bg-[#423955] h-30 w-50"> <!-- Avatar -->
        <img src="/favicon.ico" class="flex bg-[#ffffff] w-40 mt-10 ml-60">
      </div> 
        <p class="mt-10">First Name <span> Nickname </span> Last Name</p>
        <p>Email</p>
        <p>Password</p>
        <p>Date of Birth</p>
        <p>About Me</p>
        <button :key="route" v-if="currentUser.userInfo.id != route" @click="followUser" class="flex hoverButton items-center justify-center text-center font-bold w-50 ml-40 mr-40 mt-8 gradient-container rounded cursor-pointer h-10 text-white">Follow User</button>
    </div>
    <PostList></PostList>
      <!-- <ChatButton @open-chat="chatComponent.openChatWindow"/>
        <Chat v-if="chatComponent.isChatOpen"/> -->
    </div>
</template>