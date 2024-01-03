
import { ref } from "vue";
import ws from "../ws";
import { formToObj } from "../helpers";
import { currentUser } from "./userComponent";
import { RouterLink } from "vue-router";

export const groupListComponent = ref({
  groups: [],
  getGroups(userID) {
    ws.request("userGroups", userID);
  },
  renderGroups(payload) {
    this.groups = payload.data; // displays the groups
  },
  createGroup(formEvent) {
    ws.request("createGroup", formToObj(formEvent));
  },
  renderNewGroup(payload) {
    this.groups.push(payload.data)
  }
});

export const groupMembersComponent = ref({
  members: [],
  getMembers(groupID) {
    ws.request("groupMembers", groupID);
  },
  renderMembers(payload) {
    this.members = payload.data; // displays the followers
  },
  addUserToGroup(groupID) {
    const payload = {
      groupID: groupID,
      userID: currentUser.value.userInfo.id,
      userName: currentUser.value.userInfo.userName,
    };
    ws.request("addUserToGroup", payload);
  },
  /* joinGroup(groupID) {
    ws.request("joinGroup", groupID)
  }, */
  renderJoinGroup(payload) {
    window.location.reload()
  },
  leaveGroup(groupID) {
    ws.request("leaveGroup", groupID)
  },
  renderLeaveGroup(groupID) {
    window.location.reload()
  }
});

export const groupInfoComponent = ref({
  // for group info and page verification
  groupInfo: {
    name: "",
    dateCreate: "",
    id: "",
    description: "",
  },
  getGroupInfo(groupID) {
    ws.request("getGroupProfile", groupID);
  },
  renderGroupInfo(payload) {
    Object.assign(this.groupInfo, payload.data)
  }
});