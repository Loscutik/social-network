<script setup>
</script>

<template>
    <div class="sideBar groups">
        <div v-for="i in 20" :key="i">
        <router-link to="/groups" class="cursor-pointer text-black">
            <p>Group {{ i }}</p>
        </router-link>
        </div>
    </div>
</template>