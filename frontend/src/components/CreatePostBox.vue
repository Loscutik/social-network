<script setup>
    import {submitPost} from '../jsModules/requests.js'
    const props = defineProps(
        {
            posts: Array
        }
    )
    async function handleSubmitPost(e) {
        /* const resp = await submitPost(e) // TODO: make working post submitting
        console.log(resp) */
        // add the post to the posts array
        const postObj = {}
        const formData = new FormData(e.target) // placeholder new post
        formData.forEach((formEntry, key) => {
            postObj[key] = formEntry
        })
        console.log(postObj)
        props.posts.unshift({
            id:2,
            title: postObj.title,
            body: postObj.body
        })
    }
    
</script>

<template>
    <div class="flex-auto column bg-red-400 rounded m-20 p-5">
        <form id="submitPost" @submit.prevent="handleSubmitPost">
        <input type="text" name="title" placeholder="Title">
        <input type="textarea" name="body" placeholder="Body">
        <input type="submit" value="Post">
    </form>
    </div>
</template>

<style scoped>
</style>
