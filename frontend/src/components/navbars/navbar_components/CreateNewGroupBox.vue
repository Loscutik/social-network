<script setup>
import { ref } from 'vue';
import { groupListComponent } from '../../../js_modules/reactive_elements/groupsComponent';
    
    
    let showNewGroupBox = ref(false)
    function openNewGroupBox() {
        showNewGroupBox.value = !showNewGroupBox.value
    }
</script>

<template>
    <button class="mr-4" title="Add new group" @click="openNewGroupBox"><i class="material-icons">group_add</i></button>
    <div v-if="showNewGroupBox" class="createGroupForm bg-purple-800">
        <form @submit.prevent="groupListComponent.createGroup">
            <p>Title</p>
        <input type="text" name="title">
        <p>Description</p>
        <textarea name="description"></textarea>
        <input type="submit" value="Create group">
    </form>
    </div>
    
</template>

<style scoped>
.createGroupForm {
    padding: 10px;
    border-radius: 10px;
    margin-top: 40px;
    margin-right: 80px;
    position: absolute;
    z-index: 0;
}

</style>