<script setup>
    import { ref } from 'vue'
    const count = ref(0)
</script>

<template>
    <button @click="count++">Count is: {{ count }}</button>
</template>
  
<style scoped>
    button {
        font-weight: bold;
        background-color: rgb(0, 183, 255);
    }
</style>