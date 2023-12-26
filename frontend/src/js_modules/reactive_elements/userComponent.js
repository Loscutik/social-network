import { ref } from "vue";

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
  },
  loaded: false,
  addCurrentSession(payload) {
    Object.assign(this.userInfo, payload.data.User);
    this.loaded = true
  },
});
