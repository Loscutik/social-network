// routes the response from websocket to various functions for components
import { postsComponent } from "./reactiveElements"


export const wsResponseRouter = {
    // currently working
    newPost(data) { postsComponent.renderNewPost(data) } , // handle post in the component
    postsPortion(data) { postsComponent.renderAllPosts(data) } ,


    // TODO
    chatPortion(data) {"handle chat in frontend"},
    onlineUsers(data) {
        console.log(data)
    },
    currentSession(data) {
        console.log(data)
    },
    newComment(data) {console.log("handle comments in vue", data)},
    sendMessageToOpendChat(data) {"sends a message from another user to current client"}
}
