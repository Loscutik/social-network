<script setup>
import { routerParams } from '../../js_modules/models/routeParamModel';
import { groupListComponent } from '../../js_modules/reactive_elements/groupsComponent';
const fakeGroups = {
    data:
        [
            { id: "1122334", groupName: "group1" },
            { id: "1122yrety", groupName: "group2" },
            { id: "112erty", groupName: "group3" },
            { id: "112wert", groupName: "group4" },
        ]
};

groupListComponent.value.renderGroups(fakeGroups)
</script>

<template>
    <div class="sideBar groups">
        <div v-for="group in groupListComponent.groups" :key="group.id">
        <router-link :to="new routerParams('groups', group.id)" class="cursor-pointer text-black">
            <p>{{ group.groupName }}</p>
        </router-link>
        </div>
    </div>
</template>