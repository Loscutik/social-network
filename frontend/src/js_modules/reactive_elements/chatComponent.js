import { reactive } from "vue";

export const chatComponent = reactive({
  chats: [],
  isChatOpen: false,
  openChatWindow() {
    chatComponent.isChatOpen = !chatComponent.isChatOpen;
  },
});
