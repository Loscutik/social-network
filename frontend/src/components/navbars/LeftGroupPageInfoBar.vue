<script setup>

</script>

<template>
        <div class="sideBar members block">
            <div v-for="i in 20">
                <router-link to="{{i}}" class="leftBarItem"><p>Member {{i}}</p></router-link>
            </div>
        </div>
</template>

<style scoped>
    .leftBarItem {
        margin: 5px
    }
</style>