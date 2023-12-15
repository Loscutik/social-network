import getPosts from "../request_models/getPostsModel";
import ws from "../ws";

export default function getAllPosts(offset) {
    const payload = JSON.stringify(new getPosts("postsPortion", offset)) //TODO mek it get the current user id
    ws.connection.send(payload)
}