<script setup>
import { routerParams } from '../../js_modules/models/routeParamModel';
import { searchComponent } from '../../js_modules/reactive_elements/searchComponent';
</script>

<template>
    <li v-for="result in searchComponent.searchResults" :key="result.id">
        <router-link :to="new routerParams(type, result.id)"></router-link>
    </li>
</template>