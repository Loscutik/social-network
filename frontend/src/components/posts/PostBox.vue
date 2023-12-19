<script setup>
    import { postsComponent } from '../../js_modules/reactiveElements';
    import { formToObj } from '../../js_modules/helpers';
    import { wsRequest } from '../../js_modules/ws_requests/wsReqModel';
import { ref } from 'vue';
    const props = defineProps({
        title: String,
        body: String,
        userName: String,
        postID: String,
        comments: Array,
    })
    const sendPostDeleteRequest = (postID) => { // send request to delete post with this id
        wsRequest("deletePost", postID)
    }
    const submitComment = (event) => {
        wsRequest("newComment", formToObj(event))
    }
    
    let commentsVisible= ref(false) // this needs to be inside this components because we don't want a single source of truth for it
    const showComments = () => {
        commentsVisible.value = !commentsVisible.value
    }
</script>

<template>
        <div class="flex-auto column shadow-xl bg-gradient-to-r from-cyan-500 to-purple-500 rounded m-20 text-xl"> <!-- single postbox style -->
            <div class="row m-20">
                <button @click="postsComponent.deletePost(postID)" class="m-8 text-center p-3 text-lg shadow-xl w-1/6 mx-auto rounded">Delete post X</button>
                <h1 class="font-bold m-5 text-2xl">{{ userName }}</h1>
                <h1 class="font-bold m-8 text-3xl">{{ title }}</h1>
                <p class="m-8">{{ body }}</p>
                
                <form @submit.prevent="submitComment">
                    <input type="text" name="content" placeholder="Comment" class="m-5 text-black">
                    <input type="hidden" name="postID" :value="postID">
                    <input type="submit" value="Comment" class="m-5 cursor-pointer">
                </form>
                <button class="m-5" @click="showComments">comments ({{ comments.length }}) </button>
                <div v-if="commentsVisible">
                    <div v-for="comment in props.comments"> {{ comment.content }}</div>
                </div>
            </div>
        </div>
</template>

<style scoped>
</style>