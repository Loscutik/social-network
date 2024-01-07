import { ref } from "vue";
import ws from "../ws";
import { formToObj } from "../helpers";
import { reactionModel } from "../models/reactionModel";
import { submitPostImg } from "../requests";

export const postsComponent = ref({
  posts: [],
  temporaryPostImg: "",
  temporaryPostImgType: "",
  //awaitPayload: any, // perhaps have it update this in the request and if the req is sucessful, then use it in response/rendering
  renderPostsPortion(payload) {
    if (payload.data != null) {
      payload.data.forEach((post) => {
        this.posts.push(post);
      });
    }
  },
  // new post
  async submitNewPost(event) {
    const form = await formToObj(event); // TODO: image submit doesn't work with ws? change to ajax
    form["postType"] = parseInt(form["postType"]);
    const image = form["image"]
    if (image!== undefined) {
      this.temporaryPostImg = image
      this.temporaryPostImgType = form["imageType"]
      console.log(this.temporaryPostImgType);
      delete form["image"];
      delete form["imageType"];
      // handle image submission with ajax
    }
    ws.request("newPost", form);
  },
  renderNewPost(payload) {
    if (this.temporaryPostImg != "") {
      submitPostImg(this.temporaryPostImg, payload.data.id, this.temporaryPostImgType); // submit the post image with the post ID
    }
    this.temporaryPostImg=""
    this.temporaryPostImgType=""
    if (!this.posts.length) {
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
