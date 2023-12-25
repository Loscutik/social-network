import { computed, ref } from "vue";
import { wsRequest } from "../ws_requests/wsReqModel";
export const commentsComponent = ref({
  comments: new Map("", []),
  getAllComments(postID) {
    wsRequest("fullPostAndComments", postID);
  },
  renderAllComments(payload) {
    if (payload.data != null && payload.result == "success") {
      this.comments.set(payload.data.id, payload.data.comments);
    }
  },
  submitComment(event) {
    wsRequest("newComment", formToObj(event));
  },
  renderNewComment(payload) {
    console.log(payload);
  },
  existsComments: (postID) =>
    computed(() => {
      const commentsAmount = commentsComponent.value.comments[postID];
      return commentsAmount > undefined ? commentsAmount.length : 0;
    }),
});
