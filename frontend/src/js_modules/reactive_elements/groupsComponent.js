import { wsRequest } from "../ws_requests/wsReqModel";
import { ref } from "vue";

export const groupListComponent = ref({
  groups: [],
  getGroups() {
    wsRequest("userGroups", userID);
  },
  renderGroups(payload) {
    this.groups = payload.data; // displays the groups
  },
  createGroup(formEvent) {
    wsRequest("createGroup", formToObj(formEvent));
  },
});

export const groupMembersComponent = ref({
  members: [],
  getMembers(groupID) {
    wsRequest("groupMembers", groupID);
  },
  renderMembers(payload) {
    this.members = payload.data; // displays the followers
  },
});