import { computed, ref } from "vue";
import ws from "../ws";
import { followersComponent } from "./followerComponent";
import { useRoute } from "vue-router";


export const currentUser = ref({
  userInfo: {
    dateCreate: "",
    dateOfBirth: "",
    email: "",
    expirySession: "",
    firstName: "",
    id: "",
    lastName: "",
    sessionUuid: "",
    userName: "",
    profileType: "0",
    aboutMe: "",
  },
  loaded: false,
  addCurrentSession(payload) {
    Object.assign(this.userInfo, payload.data.User);
    this.loaded = true;
  },
  changeProfileType(profileType) {
    ws.request("setProfileType", profileType);
  },
  
});

export const userComponent = ref({
  userInfo: {
    dateCreate: "",
    dateOfBirth: "",
    email: "",
    expirySession: "",
    firstName: "",
    id: "",
    lastName: "",
    sessionUuid: "",
    userName: "",
    profileType: 1,
    aboutMe: "",
  },
  checkUserExists(userID) {
    ws.request("checkUserExist", userID);
  },
  renderUserExist(payload) {
    if (!payload.data.exists) {
      window.location.href = "/pageNotFound";
    }
  },
  getUserInfo(userID) {
    ws.request("getUserProfile", userID);
  },
  renderUserInfo(payload) {
    Object.assign(this.userInfo, payload.data);
    this.loaded = true;
  },
  renderProfileType(payload) {
    this.userInfo.profileType = payload.data;
  },
  verifyFollower: () => computed(function () {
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
    })
});