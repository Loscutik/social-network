import { reactive } from "vue";

export const chatComponent = reactive({
  chats: [],
  messages: [],
  isChatOpen: false,
  openChatWindow() {
    chatComponent.isChatOpen = !chatComponent.isChatOpen;
  },
});
