<script setup>
import { ref } from 'vue';
import { formToObj } from '../js_modules/helpers';
import { wsRequest } from '../js_modules/ws_requests/wsReqModel';
    function createGroup(ev) { 
        console.log(formToObj(ev))
        wsRequest("createGroup", formToObj(ev))
    }
    
    let showNewGroupBox = ref(false)
    function openNewGroupBox() {
        showNewGroupBox.value = !showNewGroupBox.value
    }
</script>

<template>
    <button @click="openNewGroupBox">Create New Group</button>
    <div v-if="showNewGroupBox" class="createGroupForm">
        <form @submit.prevent="createGroup">
            <p>Title</p>
        <input type="text" name="title">
        <p>Description</p>
        <input type="text" name="description">
        <input type="submit" value="Create group">
    </form>
    </div>
    
</template>

<style scoped>
.createGroupForm {
    color: black;
    display: block;
    position: absolute;
}

</style>