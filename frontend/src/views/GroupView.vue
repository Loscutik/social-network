<script setup>
import NewPostBox from '../components/posts/NewPostBox.vue';
import Navbar from "../components/navbars/Navbar.vue";
import { onMounted, ref } from 'vue';
import LeftGroupPageInfoBar from '../components/navbars/LeftGroupPageInfoBar.vue';
import ws from '../js_modules/ws';
import { useRoute } from 'vue-router';
import { postsComponent } from '../js_modules/reactive_elements/postComponent';
import { groupMembersComponent } from '../js_modules/reactive_elements/groupsComponent';
import Chatlist from '../components/chat/Chatlist.vue';
import PostList from '../components/posts/PostList.vue';

  const newPostText="Add post to group"

  const groupID = useRoute().params.id // the current group id of the route
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again
  function getNewPosts() { // have this activate when at the bottom of posts
    postsComponent.value.getGroupPosts(groupID, offset.value)
  }
  function loadPageData() {
      getNewPosts()
      groupMembersComponent.value.getMembers(groupID)
  }
  onMounted(()  => {
    if (ws.connection.readyState == 1) {
      loadPageData()
    } else {
      ws.connection.addEventListener("open", (event) => {
        loadPageData()
      });
    }
  })
  
</script>

<template>
  <div id="mainPage" class="content-center flex flex-col bg-[#faf7f2] h-screen">

    <Navbar></Navbar>

    <div class="flex flex-row bg-[#faf7f2]">

      <LeftGroupPageInfoBar></LeftGroupPageInfoBar>

      <div id="allPostData" class="content-center flex flex-col">
        <NewPostBox :new-post-text="newPostText"/>

        <PostList></PostList>
      </div>
    </div>
    
    <Chatlist></Chatlist>
    <!-- <ChatButton @open-chat="chatComponent.openChatWindow"/>
    <Chat v-if="chatComponent.isChatOpen"/> -->

  </div>
</template>