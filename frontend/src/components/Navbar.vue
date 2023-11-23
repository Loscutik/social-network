<template>
    <header class="navbar">
        <div class="navbar-items flex flex-wrap justify-between items-center mx-auto max-w-screen-xl p-4 top-0 fixed animate rounded-xl bg-purple-800 text-white text-sm">
            <h2>Navbar</h2>
            <a href="/profile">LINK TO CURRENT PROFILE, User Name (leads to profile)</a> 
            <h2>user settings</h2>
            <h2>groups (dropdown list of current user groups)</h2>
            <h2>Notifications</h2>
        </div>
        
    </header>
</template>

<style scoped>
    .navbar {
        display: flex;
        flex-direction: row;
    }
    .navbar-items :hover{
        background-color: rgb(230, 84, 16);
    }
</style>