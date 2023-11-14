<script setup>
  import Post from '../components/Post.vue';
  import Navbar from "../components/Navbar.vue";
  import { fetchUserPosts } from '../jsModules/requests.js';

  
</script>
  
<script>
  const posts = await fetchUserPosts()
  console.log(posts)
</script>

<template>
  <div id="mainPage">
    <Navbar></Navbar>
    <!--<Suspense>
      <h1>{{ posts }}</h1>
    </Suspense>-->
    <h1>{{ posts.PostBody }}</h1>
    <Post/>
  </div>
  
</template>

<style>
  #mainPage { /* maybe change later with tailwindCSS */
    display: flex;
    flex-direction: column;
  }
</style>