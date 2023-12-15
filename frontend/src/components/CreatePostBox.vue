<script setup>
    import  ws  from '../js_modules/ws';
    const props = defineProps(
        {
            posts: Array,
            newPostText: String,
        }
    )
    async function handleSubmitPost(e) {
        /* const resp = await submitPost(e) // TODO: make working post submitting
        console.log(resp) */
        // add the post to the posts array

        ws.connection.send({
            type: "test type",
            payload: "test payload"
        })
        // placeholder new post
        const postObj = {}
        const formData = new FormData(e.target) 
        formData.forEach((formEntry, key) => {
            postObj[key] = formEntry
        })
        postObj["id"]= 90909
        console.log(postObj)
        props.posts.unshift(postObj)
    }

    
</script>

<script>
    export function addPost() {

    }

</script>



<template>
    <div class="bg-gradient-to-r from-cyan-500 to-purple-500 m-20 p-5 rounded">
        <h1 class="font-bold text-4xl">{{ newPostText }}</h1>
        <form id="submitPost" @submit.prevent="handleSubmitPost" class="">
            <input type="text" name="title" placeholder="Title" class="m-5">
            <input type="textarea" name="body" placeholder="Body" class="m-5">
            <input type="submit" value="Post" class="m-5 cursor-pointer">
        </form>
    </div>
</template>

<style scoped>
</style>
