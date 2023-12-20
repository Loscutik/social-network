import { reactive, ref } from "vue";

export const postsComponent = ref({
  posts: [],
  renderAllPosts(data) {
    console.log(data);
    this.posts = data.data;
  },
  renderNewPost(data) {
    console.log("rendering new post: ", data);
    this.posts.unshift(data.data);
  },
  deletePost(postID) {
    console.log("Post ID: ", postID);
    // Handle post deletion logic with the backend
    // If the request is successful, remove the post locally
    let i = this.posts.map((post) => post.id).indexOf(postID);
    this.posts.splice(i, 1);
  },
});

export const chatComponent = reactive({
  chats: [],
  isChatOpen: false,
  openChatWindow() {
    chatComponent.isChatOpen = !chatComponent.isChatOpen;
  },
});

export const commentsComponent = ref({
    comments: [],
})

export const currentUser = ref({
    
})
