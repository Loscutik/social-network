<script setup>
import { ref } from 'vue';
import { chatComponent } from '../../js_modules/reactive_elements/chatComponent';
import { onlineUserTracker } from '../../js_modules/reactive_elements/userComponent';
    const props = defineProps({
        user: Object
    })
</script>

<template>
    <li class="mb-2 flex items-center chatlist cursor-pointer" @click="chatComponent.openCloseChatWindow(user)">
        <div class="flex flex-row" v-if="user.type==0"> <!-- if chat type is private -->
            <img src="/favicon.ico" :alt="user.name" class="mr-2 h-8 w-8 rounded-full"/>
            <p class="block text-sm font-base content-center">
                <span class="font-bold text-gray-600" v-if="onlineUserTracker.onlineUsers[user.id]"><i class="material-icons text-green-500">circle</i>ONLINE:</span>
                <span class="font-bold text-gray-600" v-else><i class="material-icons mt-1 text-red-500">circle</i>OFFLINE:</span>
                {{ user.name }} 
            </p>
            <span>{{ user.unreadMessages }}</span>
        </div>
        <div class="flex flex-row" v-else-if="user.type==1"> <!-- if chat type is group -->
            <img src="/favicon.ico" :alt="user.name" class="mr-2 h-8 w-8 rounded-full"/>
            <p class="block text-sm font-base content-center">
                <span class="text-gray-600"><i class="material-icons mt-1 text-gray-500">circle</i><span class="font-bold">GROUP:</span> {{ user.name }} </span>
                
            </p>
            <span v-if="user.unreadMessages>0" class="bg-red-800">{{ user.unreadMessages }}</span>
        </div>
    </li>
</template>