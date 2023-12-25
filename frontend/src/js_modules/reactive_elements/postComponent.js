import { wsRequest } from "../ws_requests/wsReqModel";
import { ref } from "vue";
export const postsComponent = ref({
  posts: [],
  renderPostsPortion(payload) {
    if (payload.data != null && payload.result == "success") {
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
    wsRequest("deletePost", postID); // Handle post deletion logic with the backend
  },
  deletePost(payload) {
    // If the request is successful, remove the post locally
    if (payload.result == "success") {
      let i = this.posts.map((post) => post.id).indexOf(payload.data);
      this.posts.splice(i, 1);
    } else {
      alert("Error deleting post");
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
      offset: offset,
    };
    wsRequest("userPostsPortion", payload);
  },
  getGroupPosts(groupID, offset) {
    if (offset == 0) {
      this.posts = [];
    }
    const payload = {
      groupID: groupID,
      offset: offset,
    };
    wsRequest("postsPortionInGroup", payload);
  },
});
