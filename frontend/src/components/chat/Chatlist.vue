<script setup>
  import { watch } from 'vue';
  import { chatComponent } from '../../js_modules/reactive_elements/chatComponent';
  import { currentUser, onlineUserTracker } from '../../js_modules/reactive_elements/userComponent';

  
  watch(() => currentUser.value.userInfo.id, UpdatedUserID => { //getChatList when userID changes
    chatComponent.value.getChatList(UpdatedUserID)
  })
</script>

<template>
  <div :style="{ borderLeft: '1px solid #dfdfdf'}" class="fixed right-0 mt-16 w-60">
    <div class="bg-[#ffffff]">
      <div class="flex bg-[#4a1eb3] items-center shadow-md pl-4 font-merriweather text-white h-12">
        <p class="font-medium">Chats</p>
      </div>
      <ul class="p-3 overflow-y-auto h-screen">
        <li v-for="user in chatComponent.chatList" :key="user.id" class="mb-2 flex items-center chatlist cursor-pointer" @click="chatComponent.openCloseChatWindow(user.id, currentUser.userInfo.id)">
          <img src="/favicon.ico" :alt="user.userName" class="mr-2 h-8 w-8 rounded-full"/>
          <p class="text-sm font-medium">
            <span v-if="onlineUserTracker.onlineUsers[user.id]">ONLINEE</span>
            <span v-else>OFFLINEEE</span>
             {{ user.userName }}
          </p>
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
li:last-child {
    margin-bottom: 7rem;
}
::-webkit-scrollbar {
    width: 10px;
}
 
::-webkit-scrollbar-track {
    background: #f1f1f1;
}

::-webkit-scrollbar-thumb {
    background: #888;
    border-radius: 5px;
}

::-webkit-scrollbar-thumb:hover {
    background: #555;
}
</style>