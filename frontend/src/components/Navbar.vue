<script setup>
import LogoutButton from './LogoutButton.vue';
</script>

<template>
    <header class="navbar">
        <div class="navbar-items flex justify-between items-center p-4 top-0 bg-purple-800 text-white text-sm ">
            <router-link to="/"><img src="../../public/favicon.ico" alt="home" class="w-20"></router-link>
            <router-link to="/profile">User Name (leads to profile)</router-link> 
            <ul class="flex flex-row">groups (dropdown list of current user groups)
                <li>group1</li>
                <li>group2</li>
                <li>group3</li>
            </ul>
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