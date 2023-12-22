<script setup>
    import { formToObj } from '../../js_modules/helpers';
    import { wsRequest } from '../../js_modules/ws_requests/wsReqModel';

    const props = defineProps(
            {
                newPostText: String,
            }
        )
    async function handleSubmitPost(e) {
        wsRequest("newPost", formToObj(e))
    }
</script>

<template>
    <div class="bg-gradient-to-r from-cyan-500 to-purple-500 m-20 p-5 rounded">
        <h1 class="font-bold text-4xl">{{ newPostText }}</h1>
        <form id="submitPost" @submit.prevent="handleSubmitPost" class="">
            <input type="text" name="title" placeholder="Theme" class="m-5">
            <input type="textarea" name="body" placeholder="Content" class="m-5">
            <input type="submit" value="Post" class="m-5 cursor-pointer">
        </form>
    </div>
</template>

<style scoped>
</style>
