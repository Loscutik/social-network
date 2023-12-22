<script setup>
import NotificationBox from './navbar_components/NotificationBox.vue';
import CreateNewGroupBox from './navbar_components/CreateNewGroupBox.vue';
import LogoutButton from './navbar_components/LogoutButton.vue';
import { routerParams } from '../../js_modules/models/routeParamModel';
import { currentUser } from '../../js_modules/reactiveElements';


</script>

<template>
  <header class="navbar flex items-center w-full sticky top-0 bg-purple-800 text-white text-m h-16">
    <div class="navbar-items flex justify-between items-center pl-4 pr-6 w-full">
      <router-link to="/">
        <img src="/favicon.ico" alt="home" class="w-16">
      </router-link>
      <!-- the v-if is so that the router doesn't crash when there is an empty string -->
      <router-link v-if="currentUser.userInfo.id!=''" :to="new routerParams('profile', currentUser.userInfo.id)">
        Logged in as: {{ currentUser.userInfo.userName }}</router-link>
      <CreateNewGroupBox />
      <NotificationBox/>
      <LogoutButton />
    </div>
  </header>
</template>
