<script setup>
    const props = defineProps({
        title: String,
        body: String,
        userName: String,
    })
</script>


<template>
    <div class="flex-auto column bg-red-400 rounded ">
        <h1 class="font-bold m-5">{{ userName }}</h1>
        <h1 class="font-bold m-5">{{ title }}</h1>
        <p class="m-2">{{ body }}</p>
        <button>comments (number of comments)</button>
    </div>
</template>

<style scoped>
</style>