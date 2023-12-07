<script setup>
    // have it run based on links, so the group id is in the link
    // for example when you click no a group, it is a link that goes to /groups/groupID12345
    // then it sends the request to the backend with these url parameters.
    // and in the backend it gets posts from groupID12345, it will decipher from the urlParams the groupID



</script>

<template>
    <div id="groupName">Group Name</div>
    <div>members</div>
    <div>posts by group</div>
</template>