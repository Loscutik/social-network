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
        <div class="flex-auto column bg-red-400 rounded m-20 p-5"> <!-- single postbox style -->
        <button @click="deletePost">Delete post X</button>
        <h1 class="font-bold m-5">{{ userName }}</h1>
        <h1 class="font-bold m-5">{{ title }}</h1>
        <p class="m-2">{{ body }}</p>
        
        <button>comments ({{ comments.length }}) </button>
        
        </div>
</template>

<style scoped>
h1, p {
    margin: 5px;
}
</style>