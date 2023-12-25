<script setup>
import Post from '../components/posts/PostBox.vue';
import NewPostBox from '../components/posts/NewPostBox.vue';
import Navbar from "../components/navbars/Navbar.vue";
import ChatButton from "../components/chat/ChatButton.vue";
import Chat from "../components/chat/Chat.vue";
import { onMounted, ref } from 'vue';
import LeftGroupPageInfoBar from '../components/navbars/LeftGroupPageInfoBar.vue';
import ws from '../js_modules/ws';
import { useRoute } from 'vue-router';
import { chatComponent } from '../js_modules/reactive_elements/chatComponent';
import { postsComponent } from '../js_modules/reactive_elements/postComponent';
import { groupMembersComponent } from '../js_modules/reactive_elements/groupsComponent';
import { followersComponent } from '../js_modules/reactive_elements/followerComponent'


  const newPostText="Add post to group"

  const groupID = useRoute().params.id // the current group id of the route
  const offset = ref(0) // when scrolling down to post limit, it will add 10 to offset and launch getAllPosts again
  function getNewPosts() { // have this activate when at the bottom of posts
    console.log(groupID)
    postsComponent.value.getGroupPosts(groupID, offset.value)
  }
  ws.connection.addEventListener("open", (event) => {
      getNewPosts()
    });
  onMounted(hook  => {
    if (ws.connection.readyState == 1) {
      getNewPosts()
      groupMembersComponent.value.getMembers(groupID)
    }
  })
  


</script>

<template>
  <div id="mainPage" class="content-center flex flex-col">

    <Navbar></Navbar>

    <div class="flex flex-row bg-blue-100">

      <LeftGroupPageInfoBar></LeftGroupPageInfoBar>

      <div id="allPostData" class="content-center flex flex-col">
        <NewPostBox :new-post-text="newPostText"/>

        <div class="posts items-center mr-3 text-sm text-gray-900 dark:text-white">
        <Post v-for="post in postsComponent.posts" :key="post.id" :title="post.theme" :body="post.content.text" :userName="post.content.userName" :postID="post.id" :comments="[]"/>
        </div>
      </div>
    </div>
    
    
    <ChatButton @open-chat="chatComponent.openChatWindow"/>
    <Chat v-if="chatComponent.isChatOpen"/>

  </div>
</template>