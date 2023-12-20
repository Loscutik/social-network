<script setup>
import CreateNewGroupBox from '../CreateNewGroupBox.vue';
import LogoutButton from '../LogoutButton.vue';
</script>

<template>
  <header class="navbar flex items-center w-full sticky top-0 bg-purple-800 text-white text-m h-16">
    <div class="navbar-items flex justify-between items-center pl-4 pr-6 w-full">
      <router-link to="/">
        <img src="/favicon.ico" alt="home" class="w-16">
      </router-link>
      <router-link to="/profile">User Name(link to profile)</router-link>
      <CreateNewGroupBox />
      <ul>Notifications</ul>
      <LogoutButton />
    </div>
  </header>
</template>
