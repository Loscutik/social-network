import { computed, ref } from "vue";
import ws from "../ws";
import { useRoute } from "vue-router";
import { followersComponent } from "./followerComponent";
import { currentUser, userComponent } from "./userComponent";

export const verifyComponent = ref({
  verified: false,
  finishedVerification: false,
  rejectUser() {
    this.finishedVerification = true;
    this.verified = false;
  },
  verifyUser() {
    this.finishedVerification = true;
    this.verified = true;
  },
  handleVerification(payload) {
    if (payload.data) {
      this.verifyUser();
    } else {
      this.rejectUser();
    }
  },
  verifyGroupView(groupID) {
    this.verified = false;
    ws.request("verifyGroupView", groupID);
  },
  verifyFollowView: () =>
    computed(function () {
      const route = useRoute().params.id;
      // to check if the user is eligible to see the posts
      if (
        followersComponent.value.followStatus == "following" ||
        route == currentUser.value.userInfo.id ||
        userComponent.value.userInfo.profileType == 0
      ) {
        return true;
      }
      return false;
    }),
});