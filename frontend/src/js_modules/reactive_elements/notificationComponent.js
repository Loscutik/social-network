
import { ref } from "vue";
import ws from "../ws";

export const notificationsComponent = ref({
  notifications: [],
  getNotifications(userID) {
    ws.request("userNotifications", userID);
  },
  renderNotifications(payload) {
    this.notifications = payload.data;
  },
  newNotification(payload) {
    // add notification visual element
    this.notifications.unshift(payload.data);
  },
});