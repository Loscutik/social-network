<script setup>
import { groupMembersComponent } from '../../js_modules/reactive_elements/groupsComponent';
const props = defineProps({
    groupID: String
})
function joinGroup() {
    const userID = currentUser.value.userInfo.id
    const userName = currentUser.value.userInfo.userName
    groupMembersComponent.value.addUserToGroup(props.groupID, userID, userName)
}

</script>

<template>
    <button @click="joinGroup" class="centerContent gradient-animation text-white ml-60 h-12 pl-12 pr-12 rounded-full">Join Group</button>
</template>