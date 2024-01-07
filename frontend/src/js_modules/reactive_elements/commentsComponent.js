import { computed, ref, toRaw } from "vue";
import ws from "../ws";
import { formToObj } from "../helpers/helpers";

export const commentsComponent = ref({
  comments: {},
  getAllComments(postID) {
    ws.request("fullPostAndComments", postID);
  },
  renderAllComments(payload) {
    if (payload.data.comments != undefined) {
      payload.data.comments.sort(function (a, b) {
        return a.content.dateCreate > b.content.dateCreate;
      });
    }
    
    this.comments[payload.data.id]= payload.data.comments;
  },
  async submitComment(event) {
    const payload = await formToObj(event);
    ws.request("newComment", payload);
  },
  renderNewComment(payload) {
    if (Object.values(this.comments).includes(payload.data.id)) { // if comments already exist for this post, add more, else create new 
      this.comments[payload.data.id].push(payload.data.comments);
    } else {
      payload.data.comments.sort(function (a, b) {
        return a.content.dateCreate > b.content.dateCreate;
      });
      this.comments[payload.data.id] = payload.data.comments;
    }
  },
  amountOfComments(postID) {
    const commentsAmount = toRaw(commentsComponent.value.comments[postID]);
    return commentsAmount == undefined ? 0 : commentsAmount.length;
  }
});
