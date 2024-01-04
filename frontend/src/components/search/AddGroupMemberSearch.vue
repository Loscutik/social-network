<script setup>
import { ref, watch } from 'vue';
import { searchComponent } from '../../js_modules/reactive_elements/searchComponent';
import InviteToGroupButton from '../buttons/InviteToGroupButton.vue';
import { currentUser } from '../../js_modules/reactive_elements/userComponent';
    searchComponent.value.searchResults=[]
    const searchQuery = ref("")
    watch(() => searchQuery.value, query => { // make ws request to fetch users on every letter
        if (query == "") {
            searchComponent.value.searchResults=[]
        } else {
            searchComponent.value.getUserSearchResults(query)
        }
    })
</script>

<template>
    <div class="centerContent flex flex-col border border-gray-200 rounded shadow-sm justify-center bg-[#ffffff] p-16 pt-12">
        <h1 class="text-center mb-4 pb-2 pl-1 text-4xl font-medium font-merriweather">Add user to group</h1>
        <input type="text" v-model="searchQuery" class="border">
        <ul>
            <li v-for="user in searchComponent.searchResults">
                <div v-if="user.entityType=='profile' && user.id != currentUser.userInfo.id">
                    {{ user.name }} <InviteToGroupButton :user-i-d="user.id" :user-name="user.name"></InviteToGroupButton>
                </div>
                
            </li>
        </ul> 
    </div>
    
</template>