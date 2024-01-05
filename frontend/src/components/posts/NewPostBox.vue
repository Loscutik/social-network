<script setup>
    import { useRoute } from 'vue-router';
    import { postsComponent } from '../../js_modules/reactive_elements/postComponent';
    const props = defineProps(
        {
            newPostText: String,
        }
    )
    const route = useRoute().params.id
    function handleSubmitPost(e) {
        postsComponent.value.submitNewPost(e)
        e.target.reset()
        
    }
    
</script>

<template>
    <div class="centerContent flex flex-col border border-gray-200 rounded shadow-sm justify-center bg-[#ffffff] p-16 pt-12">
        <h1 class="text-center mb-4 pb-2 pl-1 text-4xl font-medium font-merriweather">{{ newPostText }}</h1>
        <form id="submitPost" @submit.prevent="handleSubmitPost" class="flex flex-col">
            <input type="text" name="Title" placeholder="Title" class="m-2 rounded border-2 border-purple-500 p-2" required />
            <label for="postPrivacy">Select post privacy:</label>
            <select name="postPrivacy" id="postPrivacy">
                <option value="public" selected>Public</option> <!-- post is public by default -->
                <option value="private">Private</option>
                <option value="friends">Friends</option>
            </select>
            <textarea name="body" placeholder="Content" class="m-2 rounded border-2 border-purple-500 p-2" rows="4" required></textarea>
            <input type="file" name="image" placeholder="Select an Image" 
                class="w-full p-3 mb-4 border border-gray-400 rounded" accept="image/png, image/jpeg, image/jpg, image/gif">
            <input v-if="useRoute().name=='groups'" type="hidden" name="groupID" :value="route">
            <input type="submit" value="Post" :class="'flex hoverButton items-center justify-center text-center font-bold w-50 ml-40 mr-40 mt-8 gradient-animation rounded cursor-pointer h-10 text-white'" />
        </form>
    </div>
</template>
