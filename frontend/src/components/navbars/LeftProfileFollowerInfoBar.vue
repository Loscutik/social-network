<script setup>

</script>

<template>
        <div class="sideBar groups block">
            <div v-for="i in 20">
                <router-link to={{i}} class="leftBarItem"><p>Follower {{i}}</p></router-link>
            </div>
        </div>
</template>

<style scoped>
.leftBarItem {
        margin: 5px
    }
</style>