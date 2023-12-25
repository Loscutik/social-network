import { wsRequest } from "../ws_requests/wsReqModel";
import { ref } from "vue";

export const notificationsComponent = ref({
  notifications: [],
  getNotifications(userID) {
    wsRequest("userNotifications", userID);
  },
  renderNotifications(payload) {
    this.notifications = payload.data;
  },
  newNotification(payload) {
    // add notification visual element
    this.notifications.unshift(payload.data);
  },
});