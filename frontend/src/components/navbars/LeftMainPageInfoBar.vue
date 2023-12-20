<script setup>
import { routerParams } from '../../js_modules/models/routeParamModel';
</script>

<template>
    <div class="sideBar groups">
        <div v-for="i in 20" :key="i">
        <router-link :to="new routerParams('groups', i)" class="cursor-pointer text-black">
            <p>Group {{ i }}</p>
        </router-link>
        </div>
    </div>
</template>