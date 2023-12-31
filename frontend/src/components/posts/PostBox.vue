<script setup>
import { postsComponent } from '../../js_modules/reactive_elements/postComponent';
import PostComments from '../comments/PostComments.vue';
import PostLikes from '../reactions/PostLikes.vue';
    const props = defineProps({
        title: String,
        body: String,
        userName: String,
        postID: String,
    })
    
</script>

<template>
        <div class="centerContent border border-gray-200 column bg-[white] rounded text-xl"> <!-- single postbox style -->
            <button @click="postsComponent.deletePostReq(postID)" :style="{ right: '25%' }" class="flex absolute text-center p-3 mt-2 text-lg rounded cursor-pointer text-gray-300 hover:text-gray-500">Delete post <i class="material-icons">delete_forever</i></button>
            <div class="flex flex-col ml-8 mt-6 mr-8 mb-8">
                <div class="flex flex-row mb-8"> <!-- User info -->
                    <img src="/favicon.ico" class="h-14 w-14 m-1 rounded-full border border-purple-500"/>
                    <div class="flex flex-col ml-1 mt-1">
                        <span class="font-bold text-l">{{ userName }}</span>
                        <span class="text-sm">13.12.2023 14:49</span>
                    </div>
                </div>
            <div class=""> <!-- Post content -->
                <h2 class="font-bold mb-8 text-3xl font-merriweather">{{ title }}</h2>
                <p class="">{{ body }}</p>
            </div>
            </div>
            <PostLikes></PostLikes>
            <PostComments :post-i-d="postID"></PostComments>
        </div>
</template>

<style scoped>
</style>