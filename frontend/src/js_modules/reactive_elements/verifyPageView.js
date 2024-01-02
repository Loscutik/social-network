import { computed, ref } from "vue";
import ws from "../ws";

export const verifyComponent = ref({
  verified: false,
  finishedVerification: false,
  rejectUser() {
    this.finishedVerification = true;
    this.verified = false;
  },
  verifyUser() {
    this.finishedVerification = true
    this.verified = true
  },
  verifyGroupView(groupID) {
    this.verified = false
    ws.request("verifyGroupView", groupID);
  },

});