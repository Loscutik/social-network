<script setup>
</script>

<template>
  <div class="sideBar members block fixed left-0 top-0 h-full">
    <div v-for="i in 20" :key="i">
      <router-link :to="`/${i}`" class="m-2 text-black no-underline cursor-pointer">
        <p>Member {{ i }}</p>
      </router-link>
    </div>
  </div>
</template>