import { ref } from "vue";
import ws from "../ws";
import Socket from "../models/webSocketModel";

export const chatSockets = {} // chatRoomID is the key and the ws connection is the value for every property

export const chatComponent = ref({
  chatList: [], //list of users in the friends list
  chats: [],
  messages: [],
  isChatOpen: false,
  openCloseChatWindow(userID, recipientID) {
    this.isChatOpen = !this.isChatOpen;
    if (this.isChatOpen) {
      //if chat is being opened, then run a function
      this.openPrivateChat(userID, recipientID);
    }
    
  },
  openPrivateChat(userID, recipientID) {
    const socket = new Socket();
    chatSockets[recipientID] = socket

    socket.launchWebsocket(`openChat/private?id=${recipientID}`);
    //ws.request("openPrivateChat", userID, recipientID);
  },
  getChatList(userID) {
    //directed to ws_response_router.js
    ws.request("getChatList", userID);
  },
  renderChatList(payload) {
    //receives data from ReplyGetChatList
    this.chatList = payload.data;
  },
});
