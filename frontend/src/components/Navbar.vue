<template>
    <header>
        <div class="navbar">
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
        background-color: aqua;
        display: flex;
        flex-direction: row;
    }
    .navbar :hover{
        background-color: rgb(230, 84, 16);
    }
</style>