<script setup>
    import { postsComponent } from '../js_modules/reactiveElements';
    import { payloadModel } from '../js_modules/request_models/payloadModel';
    import ws from '../js_modules/ws';
    const props = defineProps({
        title: String,
        body: String,
        userName: String,
        postID: String,
        comments: Array,
    })
    const sendPostDeleteRequest = (postID) => { // send request to delete post with this id
        const payload = new payloadModel("deletePost", postID) 
        ws.send(JSON.stringify(payload))
    }
    const submitComment = (event) => {
        console.log(event)
    }
</script>

<template>
        <div class="flex-auto column shadow-xl bg-gradient-to-r from-cyan-500 to-purple-500 rounded m-20 text-xl"> <!-- single postbox style -->
            <div class="row m-20">
                <button @click="postsComponent.deletePost(props.postID)" class="m-8 text-center p-3 text-lg shadow-xl w-1/6 mx-auto rounded">Delete post X</button>
                <h1 class="font-bold m-5 text-2xl">{{ userName }}</h1>
                <h1 class="font-bold m-8 text-3xl">{{ title }}</h1>
                <p class="m-8">{{ body }}</p>
                
                <form @submit.prevent="submitComment">
                    <input type="textarea" name="body" placeholder="Comment" class="m-5">
                    <input type="submit" value="Comment" class="m-5 cursor-pointer">
                </form>
                <button class="m-5">comments ({{ comments.length }}) </button>
            </div>
        </div>
</template>

<style scoped>
</style>