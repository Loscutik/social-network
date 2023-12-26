import ws from "../ws";
import { ref } from "vue";


export const followersComponent = ref({
  followers: [],
  following: [],
  getFollowers(userID) {
    ws.request("userFollowers", userID);
  },
  getFollowing(userID) {
    ws.request("userFollowing", userID);
  },
  renderFollowers(payload) {
    this.followers = payload.data; // displays the followers
  },
  followUser(userID) {
    console.log(userID);
    //ws.request("followUser", userID)
  },
});
