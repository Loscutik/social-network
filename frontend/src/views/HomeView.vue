<script setup>
  import { onMounted, ref } from 'vue';
  import ws from "../js_modules/ws";
import Post from '../components/posts/PostBox.vue';
import NewPostBox from '../components/posts/NewPostBox.vue';
import Navbar from "../components/navbars/Navbar.vue";
//import ChatButton from "../components/chat/ChatButton.vue";
//import Chat from "../components/chat/Chat.vue";
import Chatlist from "../components/chat/Chatlist.vue";
import LeftInfoBar from '../components/navbars/LeftMainPageInfoBar.vue';
import { useRoute } from 'vue-router';
import { postsComponent } from '../js_modules/reactive_elements/postComponent';
import PostList from '../components/posts/PostList.vue';
const route = useRoute().params.id // the current id of the route
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again
  function getNewPosts() { // have this activate when at the bottom of posts
    postsComponent.value.getMainPosts(offset.value)
  }
  
    
  onMounted(()  => {
    if (ws.connection.readyState == 1) {
      getNewPosts()
    } else {
      ws.connection.addEventListener("open", (event) => {
        console.log(ws.connection.readyState)
        getNewPosts()
      });
    }
  })
  // add check if websocket is loaded
  const newPostText="Add new post"
</script>

<template>
  <div class="page-content bg-[#faf7f2] grid grid-cols-10">
      <Navbar class="col-span-10"></Navbar>
      <LeftInfoBar class="col-span-2"></LeftInfoBar>
      <div id="postArea" class="col-span-6 content-center items-center">
        <NewPostBox :new-post-text="newPostText"/>
        <PostList></PostList>
      </div>
      <Chatlist></Chatlist>
  </div>
</template>