import ws from "../ws";
import { ref } from "vue";
import { currentUser } from "./userComponent";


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
    const users = {
      followerID : currentUser.value.userInfo.id,
      followingID: userID
    }
    ws.request("followUser", users)
  },
  unFollowUser(userID) {
    //ws.request("unFollowUser", userID)
  },
  getFollowStatus(userID) {
    const users = {
      //followerID: currentUser.value.userInfo.id,
      followingID: userID,
    };
    ws.request("getFollowStatus", users)
  },
  renderFollowStatus(payload) {
    this.followStatus = payload.data
  },
});
