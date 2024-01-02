<script setup>
  import { onMounted, watch } from 'vue';
import { chatComponent } from '../../js_modules/reactive_elements/chatComponent';
  import { followersComponent } from "../../js_modules/reactive_elements/followerComponent";
  import ws from '../../js_modules/ws';
  import { useRoute } from 'vue-router';
import { currentUser } from '../../js_modules/reactive_elements/userComponent';
function loadFollowing() {
    followersComponent.value.getFollowing(currentUser.value.userInfo.id);
  }
  
  watch(() => currentUser.value.userInfo.id, userID => {
    console.log("user loaded chat, ", userID)
    loadFollowing()
  })
  onMounted(() => {
      if (currentUser.value.loaded) {
          loadFollowing()
      }
  })

  
</script>

<template>
  <div class="bg-gray-100 border-gray-200 fixed right-0 mt-16 w-60">
    <div class="bg-[#ffffff]">
      <div class="flex bg-[#4a1eb3] items-center shadow-md pl-4 font-merriweather text-white h-12">
        <p class="font-medium">Friends</p>
      </div>
      <ul class="p-3 overflow-y-auto h-screen">
        <li v-for="friend in followersComponent.following" :key="friend" class="mb-2 flex items-center chatlist cursor-pointer">
          <img :src="friend.avatar" :alt="friend.userName" class="mr-2 h-8 w-8 rounded-full"/>
          <p class="text-sm font-medium">{{ friend.name }}</p>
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