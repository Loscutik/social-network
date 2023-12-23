import { computed, reactive, ref } from "vue";
import { wsRequest } from "./ws_requests/wsReqModel";
import { formToObj } from "./helpers";


export const postsComponent = ref({
  posts: [],
  renderPostsPortion(payload) {
    if (payload.data != null && payload.result=="success") {
      const postMap = new Map();
      this.posts.forEach((post) => {
        postMap.set(post.id, post);
      }); // this is so that it doesn't add double posts
      payload.data.forEach((post) => {
        postMap.set(post.id, post);
      });
      this.posts = Array.from(postMap.values());
      this.posts.sort((a, b) => a.content.dateCreate < b.content.dateCreate); // sort posts based on creation time
    }
  },
  renderNewPost(payload) {
    this.posts.unshift(payload.data);
  },
  deletePostReq(postID) {
    wsRequest("deletePost", postID) // Handle post deletion logic with the backend
  },
  deletePost(payload) { // If the request is successful, remove the post locally
    if (payload.result == "success") {
      let i = this.posts.map((post) => post.id).indexOf(payload.data);
      this.posts.splice(i, 1);
    } else {
      alert("Error deleting post")
    }
  },
  getMainPosts(offset) {
    if (offset == 0) {
      this.posts = [];
    }
    wsRequest("postsPortion", offset);
  },
  getUserPosts(userID, offset) {
    if (offset == 0) {
      this.posts = [];
    }
    const payload = {
      userID: userID,
      offset: offset
    }
    wsRequest("userPostsPortion", payload)
  },
  getGroupPosts(groupID, offset) {
    if (offset==0) {
      this.posts = []
    }
    const payload = {
      groupID: groupID,
      offset: offset
    }
    wsRequest("postsPortionInGroup", payload);
  }
});

export const chatComponent = reactive({
  chats: [],
  isChatOpen: false,
  openChatWindow() {
    chatComponent.isChatOpen = !chatComponent.isChatOpen;
  },
});

export const commentsComponent = ref({
  comments: new Map("", []), 
  getAllComments(postID) {
    wsRequest("fullPostAndComments", postID)
  },
  renderAllComments(payload) {
    if (payload.data != null && payload.result=="success") {
      this.comments.set(payload.data.id, payload.data.comments)
    }
  },
  submitComment(event) {
    wsRequest("newComment", formToObj(event))
  },
  renderNewComment(payload) {
    console.log(payload)
  },
  existsComments: (postID) => computed(() => {
    const commentsAmount = commentsComponent.value.comments[postID]
    return commentsAmount > undefined ? commentsAmount.length:0
  })
})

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
  addCurrentSession(payload) {
    Object.assign(this.userInfo, payload.data.User)
  },
  followUser(userID) {
    wsRequest("followUser", userID)
  }
})

export const followersComponent = ref({
  followers: [],
  getFollowers(userID) {
    wsRequest("userFollowers", userID)
  },
  getFollowing(userID) {
    wsRequest("userFollowing", userID)
  },
  renderFollowers(payload) {
    this.followers = payload.data // displays the followers
  },
  followUser(userID) {
    wsRequest("followUser", userID)
  }
})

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

export const notificationsComponent = ref({
  notifications: [],
  getNotifications(userID) {
    wsRequest("userNotifications", userID)
  },
  renderNotifications(payload) {
    this.notifications = payload.data
  },
  newNotification(payload) { // add notification visual element
    this.notifications.unshift(payload.data)
  }
})