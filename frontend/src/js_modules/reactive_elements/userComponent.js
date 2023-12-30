import { ref } from "vue";
import ws from "../ws";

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
    profileType: "Private",
    aboutMe: "",
  },
  loaded: false,
  addCurrentSession(payload) {
    Object.assign(this.userInfo, payload.data.User);
    this.loaded = true;
  },
  changeProfileType() {
    ws.request("changeProfileType", this.userInfo.id);
  },
  renderProfileType(payload) {
    this.userInfo.profileType = payload.data
  }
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
    profileType: "",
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
});