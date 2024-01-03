export class reactionModel {
    constructor(type, ID, reaction) {
        this.messageType = type,
        this.messageID = ID,
        this.reaction = reaction;
    }
    postLike(postID) {
        return new reactionModel("post", postID, true);
    }
    /* commentLike(commentID) {
        this.messageType = "comment";
        this.postID = postID;
        this.reaction = true;
        return this;
    } */
}