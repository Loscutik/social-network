import { ref } from "vue";
import ws from "../ws";
import Socket from "../models/webSocketModel";
import { chatMessage } from "../models/chatMessageModel";
import { sortObjArrayByParameter } from "../helpers/helpers";

export const chatSockets = {} // chatRoomID is the key and the ws connection is the value for every property

export const chatComponent = ref({
  chatList: [], //list of users in the friends list
  messages: [],
  currentOpenChat: "",
  isChatOpen: false,
  messagesLoaded: false,
  offset: 0,
  openCloseChatWindow(recipientID, userID) {
    this.offset = 0;
    this.messages = [];
    this.isChatOpen = !this.isChatOpen;
    if (this.isChatOpen) {
      this.openPrivateChat(userID, recipientID);
      this.currentOpenChat = recipientID;
    } else {
      const currentSocket = chatSockets[recipientID];
      currentSocket.closeWebsocket();
      delete chatSockets[recipientID];
      this.currentOpenChat = "";
      this.messagesLoaded = false
    }
  },
  sendMessage(recipientID, message) {
    const socket = chatSockets[recipientID];
    const payload = new chatMessage(message);
    socket.request("sendMessageToPrivateChat", payload);
  },
  openPrivateChat(userID, recipientID) {
    const socket = new Socket();
    chatSockets[recipientID] = socket;
    socket.launchWebsocket(`openChat/private?id=${recipientID}`);

    socket.loadPageAfterWsOpen(function () {
      chatComponent.value.getChatMessages(recipientID)
    });
  },
  getChatList(userID) {
    //directed to ws_response_router.js
    ws.request("getChatList", userID);
  },
  renderChatList(payload) {
    //receives data from ReplyGetChatList
    this.chatList = payload.data;
  },
  getChatMessages(recipientID) {
    const socket = chatSockets[recipientID];
    socket.request("chatPortion", chatComponent.value.offset);
  },
  renderChatMessages(payload) {
    if (payload.data.messages) {
      this.messages = this.messages.concat(payload.data.messages);
      sortObjArrayByParameter(this.messages, "dateCreate");
      this.messagesLoaded = true;
    }
  },
});
