<script setup>
    // have it run based on links, so the group id is in the link
    // for example when you click no a group, it is a link that goes to /groups/groupID12345
    // then it sends the request to the backend with these url parameters.
    // and in the backend it gets posts from groupID12345, it will decipher from the urlParams the groupID
    import Post from '../components/posts/PostBox.vue';
import NewPostBox from '../components/posts/NewPostBox.vue';
import Navbar from "../components/navbars/Navbar.vue";
import ChatButton from "../components/chat/ChatButton.vue";
import Chat from "../components/chat/Chat.vue";
    import { ref } from 'vue';
    import LeftGroupPageInfoBar from '../components/navbars/LeftGroupPageInfoBar.vue';
  import { postsComponent } from '../js_modules/reactiveElements';
  
  const isChatOpen = ref(false); // Add isChatOpen ref
  const openChatWindow = () => { // Method to open the chat window
    isChatOpen.value = true;
  };
  const newPostText="Add post to group"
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
    
    
    <ChatButton @open-chat="openChatWindow"/>
    <Chat v-if="isChatOpen"/>

  </div>
</template>