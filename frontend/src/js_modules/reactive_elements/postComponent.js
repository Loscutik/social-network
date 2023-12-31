import { ref } from "vue";
import ws from "../ws";
import { formToObj } from "../helpers";
import { reactionModel } from "../models/reactionModel";

export const postsComponent = ref({
  posts: [],
  //awaitPayload: any, // perhaps have it update this in the request and if the req is sucessful, then use it in response/rendering
  renderPostsPortion(payload) {
    this.posts = payload.data;
  },
  // new post
  submitNewPost(event) {
    ws.request("newPost", formToObj(event));
  },
  submitNewGroupPost(event) {
    ws.request("newGroupPost", formToObj(event));
  },
  renderNewPost(payload) {
    if (this.posts.length == 0) {
      // to prevent errors
      this.posts.push(payload.data);
    } else {
      this.posts.unshift(payload.data);
    }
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
  // likes
  likePost(postID) {
    const init = new reactionModel().postLike(postID)
    ws.request("likePost", init);
    this.awaitPostLikeID = postID
  },
  awaitPostLikeID: "",
  dislikePost(postID) {
    ws.request("dislikePost", postID);
  },
  renderPostLike(payload) {
    let i = this.posts.map((post) => post.id).indexOf(this.awaitPostLikeID);
    this.posts[i].content.likes[1] = payload.data.likes
  }
});
