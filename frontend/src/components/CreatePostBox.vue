<script setup>
    import {submitPost} from '../jsModules/requests.js'
    async function handleSubmitPost(e) {
        const resp = await submitPost(e) // TODO: make working post submitting
        console.log(resp)
    }
    
</script>

<template>
    <div class="flex bg-red-300">
        <form id="submitPost" @submit.prevent="handleSubmitPost">
        <input type="text" name="title" placeholder="Title">
        <input type="textarea" name="body" placeholder="Body">
        <input type="submit" value="Post">
    </form>
    </div>
    
</template>

<style scoped>
    * {
        margin: 3px;
    }
</style>
