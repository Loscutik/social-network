
import { ref } from "vue";
import ws from "../ws";

export const notificationsComponent = ref({
  notifications: [],
  getNotifications(userID) {
    ws.request("getUserNotifications", userID);
  },
  renderNotifications(payload) {
    if (payload.data!= null) {
      this.notifications = payload.data;
    } else {
      this.notifications = []
    }
    
  },
  newNotification(payload) {
    // add notification visual element
    this.notifications.unshift(payload.data);
  },
  removeNotification(notificationID) {
    let i = this.notifications
      .map((notification) => notification.id)
      .indexOf(notificationID);
    this.notifications.splice(i, 1);
  }
});