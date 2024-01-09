import { ref } from "vue";
import ws from "../ws";
import Socket from "../models/webSocketModel";
import { chatMessage } from "../models/chatMessageModel";
import { sortObjArrayByParameter } from "../helpers/helpers";

export const chatSockets = {} // chatRoomID is the key and the ws connection is the value for every property

export const chatComponent = ref({
  chatList: [], //list of users in the friends list
  messages: [],
  currentOpenChat: {},
  isChatOpen: false,
  messagesLoaded: false,
  offset: 0,
  openCloseChatWindow(recipient) {
    this.isChatOpen = !this.isChatOpen;
    this.offset = 0;
    this.messages = [];
    console.log(this.currentOpenChat);
    if (this.isChatOpen) {
      if (recipient.type == 0) {
        this.openPrivateChat(recipient.id);
      } else if (recipient.type == 1) {
        this.openGroupChat(recipient.id);
      }
      this.currentOpenChat = recipient;
    } else {
      const currentSocket = chatSockets[this.currentOpenChat.id];
      currentSocket.closeWebsocket();
      delete chatSockets[this.currentOpenChat.id];

      this.currentOpenChat = {};
      this.messagesLoaded = false;
    }
  },

  openPrivateChat(recipientID) {
    const socket = new Socket();
    chatSockets[recipientID] = socket;
    socket.launchWebsocket(`openChat/private?id=${recipientID}`);

    socket.loadPageAfterWsOpen(function () {
      chatComponent.value.getChatMessages(recipientID);
    });
  },
  openGroupChat(groupID) {
    const socket = new Socket();
    chatSockets[groupID] = socket;
    socket.launchWebsocket(`openChat/group?id=${groupID}`);

    socket.loadPageAfterWsOpen(function () {
      chatComponent.value.getChatMessages(groupID);
    });
  },
  sendMessage(recipientID, message) {
    const socket = chatSockets[recipientID];
    const payload = new chatMessage(message);
    socket.request("sendMessageToPrivateChat", payload);
  },
  getChatList(userID) {
    //directed to ws_response_router.js
    ws.request("getChatList", userID);
  },
  renderChatList(payload) {
    //receives data from ReplyGetChatList
    this.chatList = payload.data;
  },
  getChatMessages(recipientid) {
    const socket = chatSockets[recipientid];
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
