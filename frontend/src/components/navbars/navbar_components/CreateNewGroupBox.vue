<script setup>
import { ref } from 'vue';
import { formToObj } from '../../../js_modules/helpers';
import { wsRequest } from '../../../js_modules/ws_requests/wsReqModel';
import { groupListComponent } from '../../../js_modules/reactiveElements';
    
    
    let showNewGroupBox = ref(false)
    function openNewGroupBox() {
        showNewGroupBox.value = !showNewGroupBox.value
    }
</script>

<template>
    <button class="mr-4" @click="openNewGroupBox"><i class="material-icons">group_add</i></button>
    <div v-if="showNewGroupBox" class="createGroupForm">
        <form @submit.prevent="groupListComponent.createGroup">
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