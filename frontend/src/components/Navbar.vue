<script setup>
import LogoutButton from './LogoutButton.vue';
</script>

<template>
    <header class="navbar block w-full">
        <div class="navbar-items flex justify-between items-center p-4 top-0 bg-purple-800 text-white text-sm w-full">
            <router-link to="/"><img src="/favicon.ico" alt="home" class="w-20"></router-link>
            <router-link to="/profile">User Name (leads to profile)</router-link> 
            <router-link to="/groups">groups (dropdown list of current user groups)
                <li>group1</li>
                <li>group2</li>
                <li>group3</li>
            </router-link> 
            <ul>Notifications</ul>
            <LogoutButton></LogoutButton>
        </div>
        
    </header>
</template>

<style scoped>
    li {
        display: none;
    }
    ul:hover li {
        display: block;
    }
    
</style>