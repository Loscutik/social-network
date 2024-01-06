import { ref } from "vue";
import { formToObj } from "../helpers";
import ws from "../ws";

export const eventsComponent = ref({
  eventsList: [],
  getGroupEvents(groupID) {
    ws.request("getGroupEventsList", groupID);
  },
  renderGroupEvents(payload) {
    this.eventsList = payload.data;
  },
  async createGroupEvent(e) {
    const payload = await formToObj(e);
    const formattedDate = new Date(payload.dateEvent);
    payload.dateEvent = formattedDate
    // turn the event date into RFC 3339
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
  getEventInfo(eventID) {
    ws.request("getGroupEvent", eventID);
  }
});

export const eventInfo = ref({
  info: {
    id: "string",
    title: "string",
    description: "string",
    dateCreate: "time.Time",
    dateEvent: "time.Time",
    groupID: "string",
    creatorID: "string",
    creatorName: "string",
    userOptions: [
      {
        userID: "string",
        userName: "string",
        option: 0,
      },
    ],
  },
  going: [],
  notGoing: [],
  renderEventInfo(payload) {
    payload.data.userOptions.forEach(user => {
      if (option==1) {
        this.going.push(user)
      } else {
        this.notGoing.push(user)
      }
    });
    Object.assign(this.info, payload.data);
  },
});