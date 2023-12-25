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
    <div class="w-45 mr-20 mt-7 flex flex-col border border-gray-200 rounded shadow-sm justify-center bg-[#ffffff] p-16 pt-12">
        <h1 class="text-center mb-4 pb-2 pl-1 text-4xl font-medium font-merriweather">{{ newPostText }}</h1>
        <form id="submitPost" @submit.prevent="handleSubmitPost" class="flex flex-col">
            <input type="text" name="Title" placeholder="Title" class="m-2 rounded border border-gray-300 p-2" />
            <textarea name="body" placeholder="Content" class="m-2 rounded border border-gray-300 p-2" rows="4"></textarea>
            <input type="submit" value="Post" :class="'flex items-center justify-center font-merriweather text-center font-bold w-50 ml-40 mr-40 mt-8 gradient-container rounded cursor-pointer h-10 text-white'" />
        </form>
    </div>
</template>