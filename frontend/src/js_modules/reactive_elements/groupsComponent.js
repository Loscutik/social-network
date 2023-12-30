
import { ref } from "vue";
import ws from "../ws";
import { formToObj } from "../helpers";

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
    this.groups.unshift(payload)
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
  addUserToGroup(groupID, userID) {
    const payload = {
        groupID: groupID,
        userID, userID
    }
    ws.request("addUserToGroup", payload);
  }
});

export const groupInfoComponent = ref({
  // for group info and page verification
  groupInfo: {
    dateCreate: "",
    id: "",
    aboutMe: "",
  },
  getUGroupInfo(userID) {
    ws.request("getGroupProfile", userID);
  },
});