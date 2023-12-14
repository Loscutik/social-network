<script setup>
    // have it run based on links, so the group id is in the link
    // for example when you click no a group, it is a link that goes to /groups/groupID12345
    // then it sends the request to the backend with these url parameters.
    // and in the backend it gets posts from groupID12345, it will decipher from the urlParams the groupID
    import Post from '../components/PostBox.vue';
    import Navbar from "../components/Navbar.vue";
    import ChatButton from "../components/ChatButton.vue";
    import Chat from "../components/Chat.vue"; 
    import { ref } from 'vue';
    import CreatePostBox from '../components/CreatePostBox.vue';
    import { getAllPosts } from '../jsModules/requests.js';
import LeftGroupPageInfoBar from '../components/LeftGroupPageInfoBar.vue';
  const posts = ref([])
  getAllPosts().then(result => {
    posts.value = result
    console.log(posts.value)
  })
  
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
        <CreatePostBox :posts="posts" :new-post-text="newPostText"/>

        <div class="posts items-center mr-3 text-sm text-gray-900 dark:text-white">
          <Post v-for="post in posts" :key="post.id" :title="post.title" :body="post.body" :userName="post.userName" :postID="post.id" :comments="[]" :posts="posts"/>
        </div>
      </div>
    </div>
    
    
    <ChatButton @open-chat="openChatWindow"/>
    <Chat v-if="isChatOpen"/>

  </div>
</template>