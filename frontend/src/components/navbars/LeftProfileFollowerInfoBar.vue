<script setup>
import { onMounted, ref } from 'vue';
import { routerParams } from '../../js_modules/models/routeParamModel';
import { followersComponent } from '../../js_modules/reactive_elements/followerComponent'
import { useRoute } from 'vue-router';

onMounted(() => {
})
const fakeFollowers = {
    data: 
        [
            { id: "1122334", userName: "aiiii" },
            { id: "1122yrety", userName: "aooooo" },
            { id: "112erty", userName: "auuuu" },
            { id: "112wert", userName: "aeeeee" },
]} ;
//followersComponent.value.renderFollowers(fakeFollowers)
</script>

<template>
        <div class="sideBar groups block">
            <p>Followers: <!-- {{ followerCount }} --></p>
            <div v-for="follower in followersComponent.followers">
                <router-link :to="new routerParams('profile', follower.id)" class="leftBarItem"><p>{{ follower.userName }}</p></router-link>
            </div>
        </div>
</template>

<style scoped>
.leftBarItem {
        margin: 5px
    }
</style> 