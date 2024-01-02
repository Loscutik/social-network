<script setup>
    import { onMounted, ref, toRefs } from 'vue';
    import { commentsComponent } from '../../js_modules/reactive_elements/commentsComponent';
    const props = defineProps({
        postID: String
    })
    let commentsVisible= ref(false) // this needs to be inside this components because we don't want a single source of truth for it
    onMounted(() => {
        commentsComponent.value.getAllComments(props.postID)
    })

    const showComments = () => {
        commentsVisible.value = !commentsVisible.value
    }
    function submitComment(ev) {
        
        commentsComponent.value.submitComment(ev)
        ev.target.reset()
    }
</script>

<template>
    <button class="ml-8 mt-10 hover:text-purple-800" @click="showComments">Comments ({{ commentsComponent.amountOfComments(postID) }}) </button>
    <div v-if="commentsVisible">
        <div v-for="comment in commentsComponent.comments[postID]" class="m-8"> {{ comment.content.text }}</div>
    </div>
    <div class="flex flex-row m-8 border-2 border-purple-500 rounded">
    <form @submit.prevent="submitComment">
        <textarea name="content" placeholder="Write a comment..." :style="{ width: '27.8vw' }" class="m-5 text-black outline-none focus:outline-none" required></textarea>
        <!-- <input type="text" name="content" placeholder="Write a comment..." 
        :style="{ width: '27.8vw' }" class="m-5 text-black outline-none focus:outline-none" required> -->
        <input type="hidden" name="postID" :value="postID">
        <input type="submit" value="Comment" class="hoverButton items-center font-bold w-40 gradient-animation rounded cursor-pointer h-10 text-white">
    </form>
    </div>
</template>