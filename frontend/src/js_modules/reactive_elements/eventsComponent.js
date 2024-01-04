import { ref } from "vue";
import { formToObj } from "../helpers";
import ws from "../ws";

const eventsComponent = ref({
  eventsList: [],
  getGroupEvents(groupID) {
    ws.request("getGroupEvents", groupID);
  },
  renderGroupEvents(payload) {
    this.eventsList = payload.data;
  },
  createGroupEvent(e) {
    const payload = formToObj(e);
    ws.request("createGroupEvent", payload);
  },
  goingToEvent(eventID) {
    ws.request("goingToEvent", eventID);
  },
  noyGoingToEvent(eventID) {
    ws.request("notGoingToEvent", eventID);
  },
});

const eventMembers = ref({
    going: [],
    notGoing: []
})