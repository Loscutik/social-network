<script setup>
  import { onMounted, watch } from 'vue';
  import { ref } from 'vue';
  import { chatComponent } from '../../js_modules/reactive_elements/chatComponent';
  import ws from '../../js_modules/ws';
  import { useRoute } from 'vue-router';
  import { currentUser } from '../../js_modules/reactive_elements/userComponent';

  const userID = ref(null); //ref for changing currentUser ID value in template
  
  watch(() => currentUser.value.userInfo.id, UpdatedUserID => { //getChatList when userID changes
    userID.value = UpdatedUserID;
    chatComponent.value.getChatList(UpdatedUserID)
  })
</script>

<template>
  <div class="bg-gray-100 border-gray-200 fixed right-0 mt-16 w-60">
    <div class="bg-[#ffffff]">
      <div class="flex bg-[#4a1eb3] items-center shadow-md pl-4 font-merriweather text-white h-12">
        <p class="font-medium">Friends</p>
      </div>
      <ul class="p-3 overflow-y-auto h-screen">
        <li v-for="user in chatComponent.chatList" :key="user.id" class="mb-2 flex items-center chatlist cursor-pointer" @click="$emit('openChatWindow', userID, user.id)">
          <img src="/favicon.ico" :alt="user.userName" class="mr-2 h-8 w-8 rounded-full"/>
          <p class="text-sm font-medium">{{ user.userName }}</p>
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