import { commentsComponent } from "./reactive_elements/commentsComponent"
import { postsComponent } from "./reactive_elements/postComponent"
import { currentUser } from "./reactive_elements/userComponent"

// routes the response from websocket to various functions for components

export const wsResponseRouter = {
    // currently working
    newPost(payload) { postsComponent.value.renderNewPost(payload) } , // handle post in the component
    postsPortion(payload) { postsComponent.value.renderPostsPortion(payload) } ,
    postsPortionInGroup(payload) {postsComponent.value.renderPostsPortion(payload)},
    deletePost(payload) {postsComponent.value.deletePost(payload)},
    fullPostAndComments(payload) {commentsComponent.value.renderAllComments(payload)},
    currentSession(payload) {  currentUser.value.addCurrentSession(payload) },

    // WIP
    

    // TODO
    groupMembers(payload) {console.log("groupmembers")},
    chatPortion(payload) {"handle chat in frontend"},
    onlineUsers(payload) {
    },
    
    newComment(payload) {commentsComponent.value.renderNewComment(payload)},
    sendMessageToOpendChat(payload) {"sends a message from another user to current client"}
}
