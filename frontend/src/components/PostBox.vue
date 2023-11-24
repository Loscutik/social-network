<script setup>
    const props = defineProps({
        title: String,
        body: String
    })
</script>


<template>
    <div class="postBox">
        <h1>{{ title }}</h1>
        <p>{{ body }}</p>
        <button>comments (number of comments)</button>
    </div>
</template>

<style scoped>
    .postBox {
        background-color: bisque;
    }
</style>