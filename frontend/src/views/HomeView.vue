<script setup>
import Post from '../components/Post.vue';
import Navbar from "../components/Navbar.vue";
</script>

<template>
  <div id="mainPage">
    <Navbar></Navbar>
    <Post/>
  </div>
  
</template>

<style>
  #mainPage { /* maybe change later with tailwindCSS */
    display: flex;
    flex-direction: column;
  }
</style>