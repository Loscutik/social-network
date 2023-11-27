<script setup>
    async function handleSubmitPost(e) {
        const resp = await submitPost(e) // TODO: make working post submitting
        console.log(resp)
    }
    import {submitPost} from '../jsModules/requests.js'
</script>

<template>
    <form id="loginForm" @submit.prevent="handleSubmitPost">
        <input type="text" name="title" placeholder="Title">
        <input type="textarea" name="body" placeholder="Body">
        <input type="submit" value="Post">
    </form>
</template>
