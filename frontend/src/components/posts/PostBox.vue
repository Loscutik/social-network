<script setup>
    import { computed, onMounted, ref } from 'vue';
import { commentsComponent } from '../../js_modules/reactive_elements/commentsComponent';
import { postsComponent } from '../../js_modules/reactive_elements/postComponent';
import PostComments from '../comments/PostComments.vue';
    const props = defineProps({
        title: String,
        body: String,
        userName: String,
        postID: String,
    })
    
    onMounted(hook => {
        // TODO: perhaps load comments once post has loaded?
    })
</script>

<template>
        <div class="centerContent flex-auto column shadow-xl bg-gradient-to-r from-cyan-500 to-purple-500 rounded text-xl"> <!-- single postbox style -->
            <div class="row m-20">
                <button @click="postsComponent.deletePostReq(postID)" class="m-8 text-center p-3 text-lg shadow-xl w-1/6 mx-auto rounded">Delete post X</button>
                <h1 class="font-bold m-5 text-2xl">{{ userName }}</h1>
                <h1 class="font-bold m-8 text-3xl font-merriweather">{{ title }}</h1>
                <p class="m-8">{{ body }}</p>
            </div>
            <PostComments :post-i-d="postID"></PostComments>
        </div>
</template>

<style scoped>
</style>