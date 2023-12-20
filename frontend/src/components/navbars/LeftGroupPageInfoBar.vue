<script setup>
import { routerParams } from '../../js_modules/models/routeParamModel';

</script>

<template>
  <div class="sideBar members block fixed left-0 top-0 h-full">
    <div v-for="i in 20" :key="i">
      <router-link :to="new routerParams('profile', i)" class="m-2 text-black no-underline cursor-pointer">
        <p>Member {{ i }}</p>
      </router-link>
    </div>
  </div>
</template>