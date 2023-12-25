import { ref } from "vue";
import ws from "../ws";
import { formToObj } from "../helpers";

export const postsComponent = ref({
  posts: [],
  //awaitPayload: any, // perhaps have it update this in the request and if the req is sucessful, then use it in response/rendering
  renderPostsPortion(payload) {
    if (payload.data != null && payload.result == "success") {
      const postMap = new Map(); // checks id of posts to prevent adding double
      this.posts.forEach((post) => {
        postMap.set(post.id, post);
      });
      payload.data.forEach((post) => {
        postMap.set(post.id, post);
      });
      this.posts = Array.from(postMap.values());
      this.posts.sort((a, b) => a.content.dateCreate < b.content.dateCreate); // sort posts based on creation time
    }
  },
  // new post
  submitNewPost(event) {
    ws.request("newPost", formToObj(event));
  },
  submitNewGroupPost(event) {
    ws.request("newGroupPost", formToObj(event));
  },
  renderNewPost(payload) {
    this.posts.unshift(payload.data);
  },
  // delete post
  deletePostReq(postID) {
    ws.request("deletePost", postID); // Handle post deletion logic with the backend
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
  // request different types of posts
  getMainPosts(offset) {
    if (offset == 0) {
      this.posts = [];
    }
    ws.request("postsPortion", offset);
  },
  getUserPosts(userID, offset) {
    if (offset == 0) {
      this.posts = [];
    }
    const payload = {
      userID: userID,
      offset: offset,
    };
    ws.request("userPostsPortion", payload);
  },
  getGroupPosts(groupID, offset) {
    if (offset == 0) {
      this.posts = [];
    }
    const payload = {
      groupID: groupID,
      offset: offset,
    };
    ws.request("postsPortionInGroup", payload);
  },
});
