
<script setup>
import { sendLogin } from '../jsModules/requests.js';


</script>

<template>
    <a href="/">Main page button (remove when login working)</a>
    <form id="loginForm" @submit.prevent="sendLogin">
        <input type="text" name="username" placeholder="Username">
        <input type="password" name="password" placeholder="Password">
        <input type="submit" value="Login">
    </form>
    <a href="/register">Register</a>
</template>