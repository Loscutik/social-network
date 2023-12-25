import { wsRequest } from "../ws_requests/wsReqModel";
import { ref } from "vue";


export const followersComponent = ref({
  followers: [],
  getFollowers(userID) {
    wsRequest("userFollowers", userID);
  },
  getFollowing(userID) {
    wsRequest("userFollowing", userID);
  },
  renderFollowers(payload) {
    this.followers = payload.data; // displays the followers
  },
  followUser(userID) {
    console.log(userID);
    //wsRequest("followUser", userID)
  },
});
