<script setup>
    function submitPost() {
        
    }
</script>


<template>
    <form id="loginForm" @submit.prevent="submitPost">
        <input type="text" name="title">
        <input type="textarea" name="body">
        <input type="submit" value="Post">
    </form>
</template>