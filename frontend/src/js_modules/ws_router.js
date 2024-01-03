import { useRoute } from "vue-router";
import { commentsComponent } from "./reactive_elements/commentsComponent"
import { followersComponent } from "./reactive_elements/followerComponent";
import { groupInfoComponent, groupListComponent, groupMembersComponent } from "./reactive_elements/groupsComponent"
import { notificationsComponent } from "./reactive_elements/notificationComponent";
import { postsComponent } from "./reactive_elements/postComponent"
import { searchComponent } from "./reactive_elements/searchComponent";
import { currentUser, userComponent } from "./reactive_elements/userComponent"
import { verifyComponent } from "./reactive_elements/verifyPageView";

// routes the response from websocket to various functions for components

export const wsResponseRouter = {
  // CURRENTLY WORKING
  searchGroupsUsers(payload) {
    searchComponent.value.renderSearchResults(payload);
  },
  getUserProfile(payload) {
    userComponent.value.renderUserInfo(payload);
  },
  //posts, comments
  newPost(payload) {
    postsComponent.value.renderNewPost(payload);
  },
  postsPortion(payload) {
    postsComponent.value.renderPostsPortion(payload);
  },
  postsPortionInGroup(payload) {
    postsComponent.value.renderPostsPortion(payload);
  },
  userPostsPortion(payload) {
    postsComponent.value.renderPostsPortion(payload);
  },
  deletePost(payload) {
    postsComponent.value.deletePost(payload);
  },
  fullPostAndComments(payload) {
    commentsComponent.value.renderAllComments(payload);
  },
  newComment(payload) {
    commentsComponent.value.renderNewComment(payload);
  },
  //likes
  likePost(payload) {
    postsComponent.value.renderPostLike(payload);
  },
  //session
  currentSession(payload) {
    currentUser.value.addCurrentSession(payload);
  },
  //groups
  groupMembers(payload) {
    groupMembersComponent.value.renderMembers(payload);
  },
  userGroups(payload) {
    groupListComponent.value.renderGroups(payload);
  },
  //followers
  userFollowers(payload) {
    followersComponent.value.renderFollowers(payload);
  },
  userFollowing(payload) {
    followersComponent.value.renderFollowing(payload);
  },
  getFollowStatus(payload) {
    followersComponent.value.renderFollowStatus(payload);
  },
  followUser(payload) {
    if (payload.data.followStatus == "following") {
      followersComponent.value.followStatus = payload.data.followStatus;
      followersComponent.value.getFollowers(payload.data.id); // to re-render follower/following list
      followersComponent.value.getFollowing(payload.data.id);
    } else {
      followersComponent.value.followStatus = payload.data
    }
  },
  unFollowUser(payload) {
    followersComponent.value.followStatus = payload.data;
    followersComponent.value.getFollowers(payload.data);
    followersComponent.value.getFollowing(payload.data);
  },
  declineFollowRequest(payload) {
    notificationsComponent.value.removeNotification(payload.data.Id);
  },
  acceptFollowRequest(payload) {
    notificationsComponent.value.removeNotification(payload.data.Id);
  },
  //misc
  setProfileType(payload) {
    userComponent.value.renderProfileType(payload);
  },
  verifyGroupView(payload) {
    if (payload.data) {
      verifyComponent.value.verifyUser();
    } else {
      verifyComponent.value.rejectUser();
    }
  },
  leaveGroup(payload) {
    groupMembersComponent.value.renderLeaveGroup();
  },
  // WIP
  getGroupProfile(payload) {
    groupInfoComponent.value.renderGroupInfo(payload);
  },
  createGroup(payload) {
    groupListComponent.value.renderNewGroup(payload);
  },
  addUserToGroup(payload) {
    // TODO: make it work with requesting/accepting
    window.location.reload();
  },
  // TODO

  chatPortion(payload) {
    "handle chat in frontend";
  },
  onlineUsers(payload) {},

  sendMessageToOpendChat(payload) {
    "sends a message from another user to current client";
  },

  inviteUserToGroup(payload) {},
  joinGroup(payload) {},
  decineGroupRequest(payload) {},
  acceptGroupRequest(payload) {},
  createGroupPost(payload) {},

  createEvent(payload) {},
  goingToEvent(payload) {},
  notGoingToEvent(payload) {},
  getGroupInfo(payload) {},
  getEventInfo(payload) {},
  getChatList(payload) {},
  getUserNotifications(payload) {
    notificationsComponent.value.renderNotifications(payload);
  },
};