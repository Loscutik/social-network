import { ref } from "vue";
import ws from "../ws";

export const searchComponent = ref({
    searchResults: [],
    getSearchResults(query) {
        ws.request("search", query)
    },
    renderSearchResults(payload) {
        this.searchResults = payload.data
    }
})