<script setup>
import CreateNewGroupBox from '../CreateNewGroupBox.vue';
import LogoutButton from '../LogoutButton.vue';
import { routerParams } from '../../js_modules/models/routeParamModel';


</script>

<template>
  <header class="navbar flex items-center w-full sticky top-0 bg-purple-800 text-white text-m h-16">
    <div class="navbar-items flex justify-between items-center pl-4 pr-6 w-full">
      <router-link to="/">
        <img src="/favicon.ico" alt="home" class="w-16">
      </router-link>
      <router-link :to="new routerParams('profile', 'currentUserID')">User Name(link to profile)</router-link>
      <CreateNewGroupBox />
      <ul>Notifications</ul>
      <LogoutButton />
    </div>
  </header>
</template>
