import { ref } from "vue";
import { formToObj } from "../helpers";
import ws from "../ws";

const eventsComponent = ref({
  eventsList: [],
  getGroupEvents(groupID) {
    ws.request("getGroupEventsList", groupID);
  },
  renderGroupEvents(payload) {
    this.eventsList = payload.data;
  },
  createGroupEvent(e) {
    /* Title       string    `json:"title"`
	Description string    `json:"description"`
	GroupID     string    `json:"groupID"` */
    const payload = formToObj(e);
    ws.request("createGroupEvent", payload);
  },
  goingToEvent(eventID) {
    const init = {eventID: eventID, option: 1}
    ws.request("setUserOptionForEvent", init);
  },
  noyGoingToEvent(eventID) {
    const init = { eventID: eventID, option: 0 };
    ws.request("setUserOptionForEvent", init);
  },
});

const eventMembers = ref({
  creator: "",
    going: [],
    notGoing: []
})