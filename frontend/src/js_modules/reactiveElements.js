import { reactive } from "vue"

export const postsComponent = reactive({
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