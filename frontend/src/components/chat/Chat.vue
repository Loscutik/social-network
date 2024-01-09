<script setup>
  import { chatComponent } from '../../js_modules/reactive_elements/chatComponent';
  import { currentUser } from '../../js_modules/reactive_elements/userComponent';
import { onMounted,ref, watch } from 'vue';
import {atTop} from '../../js_modules/helpers/scrollListener'
  const chatBox = ref(null)
  const messageBody = ref("")
  const recipientID = ref(chatComponent.value.currentOpenChat)
  function sendMessage() {
    chatComponent.value.sendMessage(chatComponent.value.currentOpenChat, messageBody.value)
    messageBody.value = ""
    //console.log(messageBody.value)
  }
  
  watch(() => atTop.value, scrolledTop => {
    if (scrolledTop) {
      chatComponent.value.offset+=10
      chatComponent.value.getChatMessages(recipientID.value)
    }
  })
  onMounted(() =>{
    chatBox.value.scrollTop = 140
  })
  function handleScroll(e) {
    if (e.target.scrollTop<=0 && !atTop.value) {
      atTop.value=true
    } else {
      atTop.value=false
    }
  }
</script>

<template>
  <div class="fixed bottom-3 right-3 flex flex-col " style="height: 250px;, width: 72px;">
    <!-- Top Area -->
    <div class="flex items-center justify-between rounded bg-[#4a1eb3] px-4 py-2 text-white shadow-md font-merriweather h-12">
      <span class="text-lg font-medium">{{ recipientID }} </span>
      <button class="text-xl font-semibold" @click="chatComponent.openCloseChatWindow(recipientID)">X</button>
    </div>

    <!-- Center Area for messages -->
    <div class="flex-1 overflow-y-scroll p-5 bg-gray-200" id="chatBox" ref="chatBox" @scroll="handleScroll"> <!-- TODO need to add a scroll lietener here for message offset -->
      <div v-for="(message, index) in chatComponent.messages" :key="index" class="flex flex-col">
        <div v-if="message.userID == currentUser.userInfo.id" class="flex flex-row bg-purple-400">
          <strong >{{ message.userName }}:</strong> {{ message.content }}
        </div>
        <div v-else class="flex flex-row flex-end">
          <strong >{{ message.userName }}:</strong> {{ message.content }}
        </div>
      </div>
    </div>

    <!-- Input Box and Send Button -->
    <div class="bg-gray-100 flex items-center justify-between rounded p-4">
      <input v-model="messageBody" class="flex-1 rounded border p-2" placeholder="Type your message..." />
      <button class="rounded ml-2 bg-purple-800 px-4 py-2 text-white" @click="sendMessage">Send</button>
    </div>
  </div>
</template>