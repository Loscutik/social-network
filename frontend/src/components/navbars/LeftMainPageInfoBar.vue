<script setup>
import { routerParams } from '../../js_modules/models/routeParamModel';
</script>

<template>
        <div class="sideBar groups block">
            <div v-for="i in 20">
                <router-link :to="new routerParams('groups', i)" class="leftBarItem"><p>Group {{i}}</p></router-link>
            </div>
        </div>
</template>

<style scoped>
.leftBarItem {
        margin: 5px
    }
</style>