<script setup>
    defineProps({
        notification: Object
    })
</script>



<template>
    <p>{{ notification.body }}</p>
</template>