import { computed, ref } from "vue";
import ws from "../ws";
export const commentsComponent = ref({
  comments: new Map("", []),
  getAllComments(postID) {
    ws.request("fullPostAndComments", postID);
  },
  renderAllComments(payload) {
    if (payload.data != null && payload.result == "success") {
      this.comments.set(payload.data.id, payload.data.comments);
    }
  },
  submitComment(event) {
    ws.request("newComment", formToObj(event));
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
