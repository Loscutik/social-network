<script setup>
    import { onMounted, ref } from 'vue';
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
</script>

<template>
    <form @submit.prevent="commentsComponent.submitComment">
        <input type="text" name="content" placeholder="Comment" class="m-5 text-black">
        <input type="hidden" name="postID" :value="postID">
        <input type="submit" value="Comment" class="m-5 cursor-pointer">
    </form>
    <button class="m-5" @click="showComments">comments ({{ commentsComponent.amountOfComments(postID) }}) </button>
    <div v-if="commentsVisible">
        <div v-for="comment in commentsComponent.comments[postID]" > {{ comment.content.text }}</div>
    </div>
</template>