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
    <div class="m-20 flex flex-col min-w-[350px] rounded bg-gradient-to-r from-cyan-500 to-purple-500 p-5">
        <h1 class="mb-2 border-b-2 border-black pb-2 pl-1 text-4xl font-bold">{{ newPostText }}</h1>
        <form id="submitPost" @submit.prevent="handleSubmitPost" class="flex flex-col">
            <input type="text" name="title" placeholder="Title" class="m-2 w-1/2 rounded border-2 border-black p-2" />
            <textarea name="body" placeholder=" Content" class="m-2 rounded border border-black" rows="4"></textarea>
            <input type="submit" value="Post" class="m-2 w-1/6 cursor-pointer rounded border-2 border-black bg-white text-black" />
        </form>
    </div>
</template>