<script setup>


    const props = defineProps({
        title: String,
        body: String,
        userName: String,
        postID: Number,
        comments: Array,
        posts: Array,
    })
    
    function deletePost() {
            console.log("Post ID: ",props.postID)
            // send request to delete post with this id
            // if request is sucessful, then remove it here:
            let i = props.posts.map(post => post.id).indexOf(props.postID) // change post.id to post.postID once backend is working
            props.posts.splice(i, 1)
        }
</script>

<template>
        <div class="flex-auto column shadow-xl bg-gradient-to-r from-cyan-500 to-purple-500 rounded m-20 text-xl"> <!-- single postbox style -->
            <div class="row m-20">
                <button @click="deletePost" class="m-8 text-center p-3 text-lg shadow-xl w-1/6 mx-auto rounded">Delete post X</button>
                <h1 class="font-bold m-5">{{ userName }}</h1>
                <h1 class="font-bold m-8">{{ title }}</h1>
                <p class="m-8">{{ body }}</p>
                
                <button class="m-5">comments ({{ comments.length }}) </button>
            </div>
        </div>
</template>

<style scoped>
</style>