<script setup>
import { useRoute } from 'vue-router';
import { groupMembersComponent } from '../../js_modules/reactive_elements/groupsComponent';
const groupID = useRoute().params.id

const props = defineProps({
    userID: String,
    userName: String
})
function joinGroup() {
    //groupMembersComponent.value.addUserToGroup(groupID, props.userID, props.userName)
    console.log(groupID, props.userID, props.userName)
}

</script>

<template>
    <button @click="joinGroup" class="centerContent gradient-animation text-white rounded-full">Invite To Group</button>
</template>