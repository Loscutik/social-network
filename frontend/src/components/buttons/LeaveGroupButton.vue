<script setup>
import { groupMembersComponent } from '../../js_modules/reactive_elements/groupsComponent';
const props = defineProps({
    groupID: String
})
function leaveGroup() {
    groupMembersComponent.value.leaveGroup(props.groupID)
}

</script>

<template>
    <button @click="leaveGroup" class="centerContent gradient-animation text-white ml-60 h-12 pl-12 pr-12 rounded-full">Leave Group</button>
</template>