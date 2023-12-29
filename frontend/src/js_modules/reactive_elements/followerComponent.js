import ws from "../ws";
import { ref } from "vue";


export const followersComponent = ref({
  followers: [],
  following: [],
  followStatus: "Not following",
  getFollowers(userID) {
    ws.request("userFollowers", userID);
  },
  getFollowing(userID) {
    ws.request("userFollowing", userID);
  },
  renderFollowers(payload) {
    this.followers = payload.data; // displays the followers
  },
  renderFollowing(payload) {
    this.following = payload.data; // displays the followers
  },
  followUser(userID) {
    console.log(userID);
    //ws.request("followUser", userID)
  },
  unFollowUser(userID) {
    //ws.request("unFollowUser", userID)
  },
  isFollowingUser(userID) {
    console.log(userID);
    //ws.request("isFollowingUser", userID)
  },
  renderFollowStatus(payload) {},
});
