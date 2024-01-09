<script setup>
import { chatComponent } from '../../js_modules/reactive_elements/chatComponent';
import { onlineUserTracker } from '../../js_modules/reactive_elements/userComponent';
    const props = defineProps({
        user: Object
    })
</script>

<template>
    <li class="mb-2 flex items-center chatlist cursor-pointer" @click="chatComponent.openCloseChatWindow(user)">
        <div v-if="user.type==0"> <!-- if chat type is private -->
            <img src="/favicon.ico" :alt="user.name" class="mr-2 h-8 w-8 rounded-full"/>
            <p class="text-sm font-medium">
                <span v-if="onlineUserTracker.onlineUsers[user.id]">ONLINEE</span>
                <span v-else>OFFLINEEE</span>
                {{ user.name }}
            </p>
        </div>
        <div v-else-if="user.type==1"> <!-- if chat type is group -->
            <img src="/favicon.ico" :alt="user.name" class="mr-2 h-8 w-8 rounded-full"/>
            <p class="text-sm font-medium">
                Group: {{ user.name }}
            </p>
        </div>
    </li>
</template>