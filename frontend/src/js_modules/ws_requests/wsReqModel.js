import { payloadModel } from "../request_models/payloadModel";
import ws from "../ws";

export function wsRequest(type, payload) {
    const init = JSON.stringify(new payloadModel(type, payload)) //TODO mek it get the current user id
    ws.connection.send(init)
}