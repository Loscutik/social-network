import { reactive, ref } from "vue"

export const postsComponent = ref({
    posts: [],
    renderAllPosts(data) { 
        console.log(data)
        this.posts = data.data
    },
    renderNewPost(data) {
        console.log("rendering new post: ", data)
        this.posts.unshift(data.data)
    },
    deletePost(postID) { // TODO: have it work with backend
        console.log("Post ID: ",postID)
        // from the backend, the ws response from deletePost will come here
        
        
        // if request is sucessful, then remove it here:
        let i = this.posts.map(post => post.id).indexOf(postID) // change post.id to post.postID once backend is working
        this.posts.splice(i, 1)
    },
})

export const chatComponent = reactive({
    chats: [],
    isChatOpen: false,
    openChatWindow() { // Method to open the chat window
        chatComponent.isChatOpen = !chatComponent.isChatOpen
    },
})

export const commentsComponent = ref({
    comments: [],
})

export const currentUser = ref({
    
})