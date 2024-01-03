import { ref } from "vue";
import ws from "../ws";

export const searchComponent = ref({
    searchResults: [],
    getSearchResults(query) {
        ws.request("searchGroupsUsers", query)
    },
    renderSearchResults(payload) {
        this.searchResults = payload.data
    },
    getUserSearchResults(query) {
        ws.request("searchGroupsUsers", query);
    },
    renderUserSearchResults(payload) {
        this.searchResults = payload.data;
    }
})