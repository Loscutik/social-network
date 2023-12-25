<script setup>
    import { computed, onMounted, ref } from 'vue';
import { commentsComponent } from '../../js_modules/reactive_elements/commentsComponent';
import { postsComponent } from '../../js_modules/reactive_elements/postComponent';
    const props = defineProps({
        title: String,
        body: String,
        userName: String,
        postID: String,
    })
    let commentsVisible= ref(false) // this needs to be inside this components because we don't want a single source of truth for it
    const showComments = () => {
        commentsVisible.value = !commentsVisible.value
    }
    onMounted(hook => {
        // TODO: perhaps load comments once post has loaded?
    })
</script>

<template>
        <div class="flex-auto column shadow-xl bg-gradient-to-r from-cyan-500 to-purple-500 rounded m-20 text-xl"> <!-- single postbox style -->
            <div class="row m-20">
                <button @click="postsComponent.deletePostReq(postID)" class="m-8 text-center p-3 text-lg shadow-xl w-1/6 mx-auto rounded">Delete post X</button>
                <h1 class="font-bold m-5 text-2xl">{{ userName }}</h1>
                <h1 class="font-bold m-8 text-3xl font-merriweather">{{ title }}</h1>
                <p class="m-8">{{ body }}</p>
                
                <form @submit.prevent="commentsComponent.submitComment">
                    <input type="text" name="content" placeholder="Comment" class="m-5 text-black">
                    <input type="hidden" name="postID" :value="postID">
                    <input type="submit" value="Comment" class="m-5 cursor-pointer">
                </form>
                <button class="m-5" @click="showComments">comments ({{ commentsComponent.existsComments(postID) }}) </button>
                <div v-if="commentsVisible">
                    <div v-for="comment in commentsComponent.comments[postID]"> {{ comment.content.text }}</div>
                </div>
            </div>
        </div>
</template>

<style scoped>
</style>