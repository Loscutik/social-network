// routes the response from websocket to various functions for components
import { renderPosts } from "../views/HomeView.vue"
renderPosts()
const wsResponseRouter = {
    postAdd(data) { addPost(data) } , // handle post in the component
    postsPortion(data) { renderPosts(data) } ,
    onlineUsers(data) {
        console.log(data)
    },
    currentSession(data) {
        console.log(data)
    },
}


export default wsResponseRouter