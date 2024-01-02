<script setup>
  import Navbar from "../components/navbars/Navbar.vue";
  import LeftProfileFollowerInfoBar from '../components/navbars/LeftProfileFollowerInfoBar.vue';
  import ws from '../js_modules/ws';
  import { computed, onBeforeMount, onMounted, ref } from 'vue';
  import { useRoute } from 'vue-router';
import { postsComponent } from '../js_modules/reactive_elements/postComponent';
import { followersComponent } from '../js_modules/reactive_elements/followerComponent'
import { currentUser, userComponent } from '../js_modules/reactive_elements/userComponent';
import Chatlist from '../components/chat/Chatlist.vue';
import PostList from '../components/posts/PostList.vue';
import ProfileDataBox from "../components/ProfileDataBox.vue";
import BlockedPostList from "../components/posts/BlockedPostList.vue";
  function getNewPosts() { // have this activate when at the bottom of posts
      postsComponent.value.getUserPosts(route, offset.value)
    }
  const route = useRoute().params.id
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again
  const canSeePosts = userComponent.value.verifyFollower()
  function loadPage() {
    userComponent.value.getUserInfo(route)
    followersComponent.value.getFollowers(route)
    followersComponent.value.getFollowing(route)
    
    getNewPosts()
  }
  onMounted(()  => {
    ws.loadPageAfterWsOpen(loadPage)
    
  })
  
</script>

<template>
  <div class="main bg-[#faf7f2] flex flex-col">
  <Navbar></Navbar>
  <Chatlist></Chatlist>
  <LeftProfileFollowerInfoBar></LeftProfileFollowerInfoBar>
    <div id="pageInfo" class="centerContent flex flex-col bg-[#ffffff] border border-gray-200 rounded mt-16 w-20 h-100">

      <ProfileDataBox ></ProfileDataBox>
        
    </div>
    <PostList v-if="canSeePosts"></PostList>
    <BlockedPostList v-else></BlockedPostList>
      <!-- <ChatButton @open-chat="chatComponent.openChatWindow"/>
        <Chat v-if="chatComponent.isChatOpen"/> -->
    </div>
</template>
